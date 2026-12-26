package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"ci-shared/scripts/go/internal/gh"
	"ci-shared/scripts/go/internal/protect"
	"ci-shared/scripts/go/internal/render"
	"ci-shared/scripts/go/internal/repos"
)

const (
	// title is every sync pull request's, and its commit's subject.
	title = "[CI-SYNC] Update shared files"
	// syncBranch is the branch the sync pull requests come from.
	syncBranch = "ci-sync"
	// the modes git gives a file.
	plainMode      = "100644"
	executableMode = "100755"
	executable     = 0o111
	// heading starts a target's section of the job summary.
	heading = "### "
	// toDraft is the mutation that turns a pull request back into a draft.
	toDraft = `mutation($id: ID!) { convertPullRequestToDraft(input: {pullRequestId: $id}) ` +
		`{ clientMutationId } }`
)

var (
	errUnprotected = errors.New("branch protection failed the check; nothing was written")
	errTruncated   = errors.New("is truncated")
	errBlob        = errors.New("came back as")
	errUnverified  = errors.New("GitHub did not verify the commit's signature")
)

// targetRun is one target's sync: the run, the target, and the client with
// its token.
type targetRun struct {
	*run

	target *repos.Target
	client gh.Client
}

// entry is a path of a tree: its mode and blob.
type entry struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
}

// object is what a ref, commit or tree the API answers with names.
type object struct {
	SHA string `json:"sha"`
}

type ref struct {
	Object object `json:"object"`
}

type commit struct {
	Tree object `json:"tree"`
}

type verification struct {
	Verified bool   `json:"verified"`
	Reason   string `json:"reason"`
}

// stored is a commit as GitHub stored it.
type stored struct {
	SHA          string       `json:"sha"`
	Verification verification `json:"verification"`
}

// pull is the open sync pull request.
type pull struct {
	Number  int    `json:"number"`
	NodeID  string `json:"node_id"`
	Draft   bool   `json:"draft"`
	HTMLURL string `json:"html_url"`
}

// change is what the target's tree lacks: the new tree's entries, and the
// summary's list of their paths.
type change struct {
	entries []entry
	listed  string
}

func newTargetRun(call *run, target *repos.Target, token string) *targetRun {
	return &targetRun{run: call, target: target, client: gh.Client{Token: token}}
}

// text is a field gh sends as a string, and flag one it sends as true.
func text(key, value string) gh.Field { return gh.Field{Key: key, Value: value, Typed: false} }

func flag(key string) gh.Field { return gh.Field{Key: key, Value: "true", Typed: true} }

// endpoint is the path under the target's repository.
func (at *targetRun) endpoint(path string) string {
	return "repos/" + at.target.Repository + "/" + path
}

// send makes a request of the path under the target's repository.
func (at *targetRun) send(path, method string, fields []gh.Field, body, into any) error {
	return at.client.Send(at.endpoint(path),
		&gh.Request{Method: method, Fields: fields, Body: body}, into)
}

// protected is whether the target's branches pass internal/protect.
func (at *targetRun) protected() bool {
	covered := repos.Covered{Entry: at.target.Entry, Self: false}

	return protect.Check(&covered, at.client.Token, at.stdout)
}

// sync compares the target's base branch with what it receives, and writes
// a commit and a pull request where they differ, or reports it.
func (at *targetRun) sync(receipts []render.Receipt) error {
	base := at.target.SyncBranch

	var (
		head ref
		tip  commit
	)

	err := at.client.Get(at.endpoint("git/ref/heads/"+base), &head)
	if err == nil {
		err = at.client.Get(at.endpoint("git/commits/"+head.Object.SHA), &tip)
	}

	if err != nil {
		return err
	}

	changed, err := at.compare(base, tip.Tree.SHA, receipts)
	if err != nil || changed.listed == "" {
		return err
	}

	if at.dry {
		return at.report(base, changed)
	}

	return at.write(base, head.Object.SHA, tip.Tree.SHA, changed)
}

// compare is what the target's tree lacks of what it receives, each blob
// uploaded unless the run writes nothing.
func (at *targetRun) compare(base, tree string, receipts []render.Receipt) (change, error) {
	var listing struct {
		Truncated bool    `json:"truncated"`
		Tree      []entry `json:"tree"`
	}

	changed := change{entries: nil, listed: ""}

	err := at.client.Get(at.endpoint("git/trees/"+tree+"?recursive=1"), &listing)
	if err != nil {
		return changed, err
	}

	if listing.Truncated {
		return changed, fmt.Errorf("%s: the tree listing of %s %w", at.target.Name, base,
			errTruncated)
	}

	held := map[string]string{}
	for _, each := range listing.Tree {
		held[each.Path] = each.SHA + " " + each.Mode
	}

	for i := range receipts {
		err = at.receive(&receipts[i], held, &changed)
		if err != nil {
			return changed, err
		}
	}

	if changed.listed == "" {
		at.stdout.Print(at.target.Name + ": in line with files/")
		at.say(heading+at.target.Name, "", "In line with `files/`.", "")
	}

	return changed, nil
}

// receive adds the path to the change when the target's copy differs.
func (at *targetRun) receive(
	receipt *render.Receipt, held map[string]string, changed *change,
) error {
	data, err := render.File(at.root, at.target, receipt)
	if err != nil {
		return err
	}

	// executable as git counts it; a file it cannot look at is not
	mode := plainMode

	//nolint:gosec // a path of the tree's files/, only looked at
	info, statErr := os.Stat(render.Shared(at.root, receipt.Path))
	if statErr == nil && info.Mode().Perm()&executable != none {
		mode = executableMode
	}

	sha := objectID("blob", data)
	if held[receipt.Path] == sha+" "+mode {
		return nil
	}

	at.stdout.Print(at.target.Name + ": " + receipt.Path + " differs")
	changed.listed += "- `" + receipt.Path + "`\n"
	changed.entries = append(changed.entries,
		entry{Path: receipt.Path, Mode: mode, Type: "blob", SHA: sha})

	if at.dry {
		return nil
	}

	return at.upload(receipt.Path, sha, data)
}

// upload stores the blob and checks GitHub stored the bytes git hashes.
func (at *targetRun) upload(path, sha string, data []byte) error {
	var made object

	body := map[string]string{
		"encoding": "base64",
		"content":  base64.StdEncoding.EncodeToString(data),
	}

	err := at.send("git/blobs", "", nil, body, &made)
	if err == nil && made.SHA != sha {
		err = fmt.Errorf("blob for %s %w %s", path, errBlob, made.SHA)
	}

	return err
}

// openPull is the open sync pull request into the base, or nil.
func (at *targetRun) openPull(base string) (*pull, error) {
	owner, _, _ := strings.Cut(at.target.Repository, "/")

	var open []pull

	err := at.client.Get(at.endpoint(fmt.Sprintf("pulls?head=%s:%s&base=%s&state=open",
		owner, syncBranch, base)), &open)
	if err != nil || len(open) == none {
		return nil, err
	}

	return &open[first], nil
}

// report says how a dry run found the target: on a drift check, a target
// differing with no sync pull request open has drifted.
func (at *targetRun) report(base string, changed change) error {
	name := at.target.Name
	if !at.drift {
		at.say(heading+name, "", "Differs on `"+base+"`; nothing written:", "", changed.listed)

		return nil
	}

	open, err := at.openPull(base)

	switch {
	case err != nil:
		return err
	case open == nil:
		at.stdout.Print(name + ": differs from files/ with no sync pull request open")
		at.drifted = append(at.drifted, name)
		at.say(heading+name, "", "Drifted on `"+base+"`, with no sync pull request open:", "",
			changed.listed)
	default:
		at.stdout.Print(fmt.Sprintf("%s: differs; sync pull request #%d is open", name,
			open.Number))
		at.say(heading+name, "", fmt.Sprintf("Differs on %#q; pull request [#%d](%s) is open:",
			base, open.Number, open.HTMLURL), "", changed.listed)
	}

	return nil
}

// write commits the change on the head, moves the sync branch to it, and
// opens or updates the pull request.
func (at *targetRun) write(base, head, tree string, changed change) error {
	var made object

	err := at.send("git/trees", "", nil,
		map[string]any{"base_tree": tree, "tree": changed.entries}, &made)
	if err != nil {
		return err
	}

	signed, err := at.commit(made.SHA, head)
	if err != nil {
		return err
	}

	// an open pull request marked ready goes back to draft before the branch
	// moves, so the push starts no CI until it is marked ready again
	open, err := at.openPull(base)
	if err == nil && open != nil && !open.Draft {
		err = at.client.Send("graphql", &gh.Request{Method: "", Fields: []gh.Field{
			text("id", open.NodeID), text("query", toDraft),
		}, Body: nil}, nil)
	}

	if err == nil {
		err = at.moveBranch(signed)
	}

	if err != nil {
		return err
	}

	return at.publish(base, open, changed)
}

// commit creates the signed commit, and is its id once GitHub stored the
// bytes that were signed and verified the signature.
func (at *targetRun) commit(tree, parent string) (string, error) {
	signing, err := at.signer.sign(tree, parent, title+"\n\nSource: "+at.sourceSHA, time.Now())
	if err != nil {
		return "", err
	}

	var made stored

	err = at.send("git/commits", "", nil, signing.body, &made)

	switch {
	case err != nil:
		return "", err
	case made.SHA != signing.want:
		return "", fmt.Errorf("%w %s, not the %s that was signed", errMismatch, made.SHA,
			signing.want)
	case !made.Verification.Verified:
		return "", fmt.Errorf("%w: %s", errUnverified, made.Verification.Reason)
	default:
		return signing.want, nil
	}
}

// moveBranch points the sync branch at the commit, force-moved, or makes it.
func (at *targetRun) moveBranch(signed string) error {
	var found map[string]any

	if at.client.Get(at.endpoint("git/ref/heads/"+syncBranch), &found) == nil {
		return at.send("git/refs/heads/"+syncBranch, "PATCH",
			[]gh.Field{text("sha", signed), flag("force")}, nil, nil)
	}

	return at.send("git/refs", "",
		[]gh.Field{text("ref", "refs/heads/"+syncBranch), text("sha", signed)}, nil, nil)
}

// publish updates the open pull request's body, or opens one as a draft, so
// the target's CI waits until it is marked ready.
func (at *targetRun) publish(base string, open *pull, changed change) error {
	body := "Brings the shared CI files in line with source commit `" + at.sourceSHA +
		"`. Change the source copy, not this branch: the next sync overwrites it.\n\n" +
		changed.listed

	verb := "updated"

	var err error

	if open != nil {
		err = at.send(fmt.Sprintf("pulls/%d", open.Number), "PATCH",
			[]gh.Field{text("body", body)}, nil, nil)
	} else {
		verb, open = "opened", &pull{Number: none, NodeID: "", Draft: true, HTMLURL: ""}
		err = at.send("pulls", "", []gh.Field{
			text("title", title), text("head", syncBranch), text("base", base), text("body", body),
			flag("draft"),
		}, nil, open)
	}

	if err != nil {
		return err
	}

	at.stdout.Print(fmt.Sprintf("%s: %s pull request #%d", at.target.Name, verb, open.Number))
	at.say(heading+at.target.Name, "", fmt.Sprintf("Pull request [#%d](%s) into %#q %s:",
		open.Number, open.HTMLURL, base, verb), "", changed.listed)

	return nil
}
