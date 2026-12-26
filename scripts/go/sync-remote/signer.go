package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha1" //nolint:gosec // git's object ids, not a check of anything
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// keyMode is the private key's permissions, which ssh-keygen requires.
	keyMode = 0o600
	// stampFormat is how the API spells a commit's date.
	stampFormat = "2006-01-02T15:04:05Z"
	// keyVariable holds the signing key, nameVariable and emailVariable the
	// identity it signs as.
	keyVariable   = "SYNC_SIGNING_KEY"
	nameVariable  = "SYNC_COMMITTER_NAME"
	emailVariable = "SYNC_COMMITTER_EMAIL"
	// newline ends a line.
	newline = "\n"
)

var (
	errUnset    = errors.New("is not set; the sync commits are signed")
	errKey      = errors.New("SYNC_SIGNING_KEY is not an unencrypted OpenSSH private key")
	errSigning  = errors.New("ssh-keygen did not sign the commit")
	errNoOutput = errors.New("it printed no signature")
	errMismatch = errors.New("the commit came back as")
)

// signer signs the sync's commits with its key, kept in a file of its own.
type signer struct {
	dir     string
	keyFile string
	name    string
	email   string
}

// newSigner checks the signing key and identity are set and the key is an
// unencrypted OpenSSH private key, and keeps the key in a file alone: it
// leaves the environment, so gh never sees it.
func newSigner() (*signer, error) {
	for _, variable := range []string{keyVariable, nameVariable, emailVariable} {
		if os.Getenv(variable) == "" {
			return nil, fmt.Errorf("%s %w", variable, errUnset)
		}
	}

	dir, err := os.MkdirTemp("", "sync-key.")
	if err != nil {
		return nil, fmt.Errorf("the signing key: %w", err)
	}

	signing := &signer{
		dir: dir, keyFile: filepath.Join(dir, "key"),
		name: os.Getenv(nameVariable), email: os.Getenv(emailVariable),
	}

	//nolint:gosec // the key's own file, in the folder made for it
	written := os.WriteFile(signing.keyFile, []byte(os.Getenv(keyVariable)+newline), keyMode)
	unset := os.Unsetenv(keyVariable)

	//nolint:gosec // ssh-keygen's own arguments: no shell reads them
	checked := exec.CommandContext(context.Background(), "ssh-keygen", "-y", "-P", "",
		"-f", signing.keyFile).Run()

	err = errors.Join(written, unset, checked)
	if err != nil {
		return signing, fmt.Errorf("%w: %w", errKey, err)
	}

	return signing, nil
}

// close removes the key's file, when there is one.
func (s *signer) close() {
	if s != nil {
		_ = os.RemoveAll(s.dir) //nolint:errcheck // a leftover temporary folder fails nothing
	}
}

// objectID is git's id of an object of that kind.
func objectID(kind string, data []byte) string {
	header := fmt.Sprintf("%s %d\x00", kind, len(data))
	sum := sha1.Sum(append([]byte(header), data...)) //nolint:gosec // git's object id

	return hex.EncodeToString(sum[:])
}

// signed is a commit as the API takes it, its signature made over the
// object as it is without one, and the id GitHub must store it under.
type signed struct {
	body map[string]any
	want string
}

// sign signs a commit of the tree on the parent with the message.
func (s *signer) sign(tree, parent, message string, now time.Time) (signed, error) {
	ident := fmt.Sprintf("%s <%s> %d +0000", s.name, s.email, now.Unix())
	headers := "tree " + tree + "\nparent " + parent + "\nauthor " + ident + "\ncommitter " +
		ident + newline

	var out bytes.Buffer

	// git signs the commit object without its gpgsig header
	//nolint:gosec // ssh-keygen's own arguments: no shell reads them
	cmd := exec.CommandContext(context.Background(), "ssh-keygen", "-q", "-Y", "sign", "-f",
		s.keyFile, "-n", "git")
	cmd.Stdin = strings.NewReader(headers + newline + message)
	cmd.Stdout = &out

	err := cmd.Run()
	signature := strings.TrimRight(out.String(), newline)

	if err != nil || signature == "" {
		return signed{body: nil, want: ""},
			fmt.Errorf("%w: %w", errSigning, cmp.Or(err, errNoOutput))
	}

	// the stored object: the signature as a header, continuation lines indented
	object := headers + "gpgsig " + strings.ReplaceAll(signature, newline, "\n ") + "\n\n" +
		message
	who := map[string]any{"name": s.name, "email": s.email, "date": now.UTC().Format(stampFormat)}

	return signed{
		body: map[string]any{
			"message": message, "tree": tree, "parents": []string{parent}, "author": who,
			"committer": who, "signature": signature,
		},
		want: objectID("commit", []byte(object)),
	}, nil
}
