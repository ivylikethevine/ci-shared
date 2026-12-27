# Roadmap

What this repository and the files it ships could take next, from a reading of
the whole tree, a run of its own checks and drift report, a census of the
checkouts beside it, and the upstream state of each tool and GitHub feature in
play. Each item says what, why, how, and what to verify first. Items marked
_batch_ are shared CI items: they go to every repository as one hand-run batch
([README](../README.md), "Checking this repository"), never to one alone. A
finished item moves to [CHANGELOG.md](CHANGELOG.md).

## Where it stands

- **Verified:** in CI, `Checks`, `Coverage` and `Canary` pass on the tree
  with the Go programs, each building them under `block`; a `Sync` run passed
  `scripts/go.sh sync-remote` with a write, one target's sync pull request
  updated and the other four in line with `files/`; and `setup-tools`
  installs through mise here and in say-hi.
- **Not run or not done:** a `Bump tools` run that moves the lock (item 13);
  a say-hi image scan that takes trivy's `ghcr.io` fallback under `block`;
  the targets' own checks; and a weekly `Sync` run as `sync.yml` now has it:
  its `scripts/go.sh protection`, `scripts/go.sh rulesets diff` and
  `scripts/go.sh sync-remote --drift` steps and its health job have not run
  in CI since they became Go programs (item 35); nor has the `CodeQL (go)`
  job, or `Canary` with the shared `.golangci.yml`.
- **Open questions:** item 35's, which of the scripts left stay bash.

## Order of work

Ranked by value for size. Items are numbered through the file; a letter marks
one step of an item. S, M and L are sizes.

- Item 27, a type check for say-hi's prettier plugin (S): `tsc` passes, and
  left is say-hi's lint group run with it.
- Item 13, which waits on a `Bump tools` run that moves the mise lock (S).
- Item 35, Go for the tooling here (L): the ports and steps a and b are
  written, and left are their first runs in CI, its open question and a
  weekly `Sync` run.
- Item 22, the shared `AGENTS.md` (M).
- Item 15, the shared `.claude/settings.json` (M).
- Item 2, `block` for the remaining Linux `audit` jobs (M).

On hold: items 4 and 6 (an actionlint release) and 7 (jactionlint's release
history). Later: item 8, and the candidates 29 to 34 and 36 to 38.

## Now

### Fixes in this repository

#### 2. `block` for the remaining Linux `audit` jobs (_batch_, M)

- **What:** the macOS and Windows jobs are on `block`
  ([CHANGELOG](CHANGELOG.md)). Most `audit` jobs left are Linux jobs that
  never had an allow list: in the targets' own workflows, sharerr-rs 16
  (`ci.yml` 9, `integration.yml` 3, `docker.yml` 2, `prepare.yml`,
  `coverage.yml`), instadroid 13 (`ci.yml` 7, `publish.yml` 3, `coverage.yml`
  2, `new-builds.yml`), homebrew-tap 3 (`ci.yml` 2, `drift.yml`) and say-hi's
  `ci.yml` 1; in `files/`, `advisories.yml` and `image-scan.yml`'s published-image
  job. Counted at the macOS and Windows round, not since.
- **No longer blocked:** the DNS experiment's workaround is gone
  ([CHANGELOG](CHANGELOG.md)), and the five jobs it had moved to `audit` are
  back on `block`, each restored allow list run under it: `checks.yml`'s two
  and `release-note.yml` (in say-hi, sharerr-rs, instadroid and
  python-constricter) and `pages.yml`'s build (sharerr-rs and instadroid)
  green. `bump-tools.yml`'s `Apply the bumps` was since refused one host
  (item 13).
- **How:** `scripts/egress_baseline.sh <owner/repo> <workflow> 10 ubuntu` per
  workflow, as for the macOS and Windows round, one session per repository,
  say-hi first. It reads StepSecurity's public run API, so it answers for
  public repositories only.
- **Stay `audit` by decision:** `link-check.yml` (any host a doc links), the
  shared `codeql.yml`'s language jobs (extraction may resolve dependencies from
  the package index), instadroid's `cflite.yml` (OSS-Fuzz's images), sharerr-rs's
  `docker-image.yml` (a self-hosted runner label has no agent), say-hi's WSL job
  (hangs under `block`), `release.yml`'s `brew` (runs only on a tag), and
  here `checks.yml`'s `Canary` (a target's suites reach hosts it does not
  list).

### Replacements

#### 13. mise in place of `tools.txt`: the bump under `block` (S)

- **What:** the switch is in every target ([CHANGELOG](CHANGELOG.md)). Left is
  `bump-tools.yml`'s `scripts/mise_lock.sh --bump`, which has not moved the
  lock in CI: under `block`, mise could not fetch sigstore's trust root to
  verify nfpm's cosign-signed release, and the pull request went out without
  the lock.
- **Done:** `tuf-repo-cdn.sigstore.dev` is in the `Apply the bumps` job's
  allow list.
- **Read (mise 2026.12.9's `crates/mise-sigstore`):** a cosign or SLSA check
  loads sigstore's public trust root over TUF and verifies the bundle's Rekor
  entry against it; `cosign.rs`, `slsa.rs`, `bundle.rs`, `github.rs` and
  `client.rs` hold no call to Rekor or Fulcio. A GitHub attestation comes
  from `api.github.com`; one signed by GitHub's own instance is checked
  against a root embedded in mise, and `tuf-repo.github.com` is fetched only
  after that check fails. The crate's own message names
  `tuf-repo-cdn.sigstore.dev` and `tuf-repo.github.com` as the two TUF hosts.
  So the list lacked one host for the usual path, and `tuf-repo.github.com`,
  a fallback, is not on it. Not read: the `sigstore-verify` crate it builds
  on.
- **Left:** a `Bump tools` run whose pull request carries the lock. Three
  tools are signed with cosign and five carry GitHub attestations; only
  nfpm's check has run under `block`.

#### 35. Go in place of bash and Python for this repository's tooling (L)

- **What:** move the tooling here to Go where it fits, for types the compiler
  checks and static analysis (`go vet`, golangci-lint) over it, in place of
  bash held by shellcheck and bashcov and Python held by constricter. First
  in scope: `scripts/` and its suites under `tests/`.
- **Done:** `scripts/go/config` in place of `config.py`, and what every later
  program uses: the module `scripts/go.mod`, `scripts/go.sh`, `.golangci.yml`,
  `golangci-lint` in the mise list and lock, and the Go step of
  `tests/coverage.sh`; then `scripts/go/template` in place of the awk and jq
  in `lib.sh`'s `ci_rows`, `ci_is_template` and `ci_render` and
  `mise_lock.sh`'s marker pass, on `scripts/go/internal/repos`, the reader
  both programs share; then `scripts/go/job-durations` and
  `scripts/go/retried-timeouts` in place of the Python that read the API, on
  the client `scripts/go/internal/gh`; then `scripts/go/near-census` in place
  of `near_census.py`, the last Python in `scripts/`; then
  `scripts/go/rulesets` in place of `rulesets.sh`, with `internal/gh`'s
  `Client` carrying a target's token; then `scripts/go/protection` in place
  of `check_protection.sh`; then `scripts/go/sync-remote` in place of
  `sync_remote.sh`, on `internal/render` and `internal/protect`, which the
  template and protection programs now share with it
  ([CHANGELOG](CHANGELOG.md)).
- **Where it fits less:** the shared scripts in `files/.github/scripts/` (7,
  1,478 lines) run in every target's CI from a checkout, where a Go program
  needs a toolchain or a built binary on the runner; `files/.claude/plan-scan`
  (453 lines) is kept byte for byte with copies elsewhere; and a script that
  only strings `gh`, `mise` or the linters together gains little.
- **Run in CI:** the three jobs that build Go under `block` (`checks.yml`'s
  `Checks` and `Coverage`, and `sync.yml`'s `Sync`) pass with
  `proxy.golang.org` in their allow lists, and so does `Canary`. A `Sync`
  run's `scripts/go.sh sync-remote` checked every target's protection,
  updated one target's sync pull request with a signed commit and found the
  other four in line with `files/`.
- **Not run in CI yet:** as `sync.yml`'s own steps, which the weekly run
  takes, `scripts/go.sh protection`, `scripts/go.sh rulesets diff` and
  `scripts/go.sh sync-remote --drift`; and `sync-remote --dry-run`. The
  `ubuntu-26.04` image's software list has Go 1.25, 1.26 and 1.27; which one
  is on `PATH` was not read, and `go.mod` asks for 1.25.
- **Open:** which of the scripts left are wrappers that stay bash
  (`apply_bumps.sh`, `bump_pins.sh`, `bump_pr.sh`, `canary.sh`, `census.sh`,
  `check.sh`, `egress_*.sh`, `mise_lock.sh`, `own_files.sh`, `stale_pins.sh`,
  `sync_local.sh`, `sync_prs.sh`, `usage.sh`).
- **35a. CodeQL over the Go here (S):** written
  ([CHANGELOG](CHANGELOG.md)), for say-hi's `tests/go` too. Left: the
  `CodeQL (go)` job's first run in each,
  which shows whether CodeQL's autobuild finds the module in `scripts/` and
  not at the root, and with which Go; then the live ruleset imported with
  the check required, which `scripts/go.sh rulesets diff` reports as a
  difference until it is.
- **35b. The Go lint setup, shared (M):** written
  ([CHANGELOG](CHANGELOG.md)), and so are say-hi's check that runs
  golangci-lint over its module, in its lint group's drift suite, and its
  `docs/FILES.md` row. The config as say-hi receives it reports 693
  findings on that module (golangci-lint 2.16.0, 11 files held until now to
  `gofmt`, `go vet` and their own tests): revive 236 (`add-constant` 119,
  `line-length-limit` 70, `cognitive-complexity` 32), `wsl_v5` 211,
  `nlreturn` 101, `exhaustruct_v5` 42, `varnamelen` 31, and 72 across
  seventeen more linters. Left: those findings fixed in say-hi, or its
  check held back until they are, since the check fails its lint group as
  it stands; `Canary` with `.golangci.yml` written into say-hi; and the
  check's first run, which needs the config and the mise entry synced into
  say-hi first.

### Checks to add

#### 27. Type-check say-hi's `prettier-plugin-docs.mjs` (S)

- **What:** JSDoc types on `.github/prettier-plugin-docs.mjs` (190 lines)
  and `tsc --checkJs --noEmit` over it in the lint gate. The file is say-hi's
  own, the prettier plugin its gate loads to write each doc's `## Contents`
  list; say-hi's tree names no `typescript`, `checkJs` or `@ts-check`, so a
  wrong node shape there shows only when prettier runs.
- **How:** `typescript` and node's types pinned in a package file of say-hi's
  own, `.github/typecheck/package.json` with its lock and a `tsconfig.json`
  naming the plugin, installed by a second `npm ci`; the JSDoc in the plugin;
  and `tsc -p .github/typecheck` as a check of its lint group's tools suite.
  Here, the npm entry of `files/.github/dependabot.yml` names
  `/.github/typecheck` beside `/.github` in say-hi's block.
- **Done:** the Dependabot row here; in say-hi, the package file and its
  lock (typescript 7.1.2, `@types/node` 24.19.5), and one run of
  `tsc -p .github/typecheck` over the typed plugin with no finding, then
  `prettier --check` with the plugin over its Markdown, unchanged.
- **Left:** in say-hi, its lint group run with the new check, and a control:
  `tsc` was not shown to fail on a wrong type there.
- **Read (prettier 3.10.1's declarations):** `index.d.ts` exports
  `Plugin<T>`, `Parser<T>` and `Printer<T>`, with `Plugin.parsers` a map of
  `Parser<T>`, and `prettier/plugins/markdown` ships a `markdown.d.ts`
  declaring `parsers` and `printers`. The plugin exports `parsers.markdown`
  alone, the built-in parser with its own `preprocess`, so the JSDoc can name
  prettier's types with nothing added.
- **Why not a block in the shared package file:** a marker is a `#` comment
  line, which JSON has none of; this repository's own `.github/package.json`
  is a link to the unrendered file, which `npm ci` here reads; and npm
  rewrites the lock at each bump, markers and all.

### Safeguards to share

Files and ruleset changes that keep an agent's or a contributor's work safe,
written for these repositories rather than found by the census. Each is a kind
of file any repository may carry, so it may start with a single target
([README](../README.md), "Layout"). Every target is public, so none of these
files names a person, a machine, a path outside the repository or another
repository. Items 14 and 16 to 21 are in the [CHANGELOG](CHANGELOG.md).

Both are decided: a contributor's agent in these repositories is bound by the
committed rules. A contributor may edit the committed settings file on their
own machine to suit an agent of their own; a pull request that carries the
edited file with no explanation is closed.

#### 15. A shared `.claude/settings.json` (_batch_, M)

- **What:** say-hi, sharerr-rs, instadroid and python-constricter track one,
  with no `attribution`, `plansDirectory`, deny list or hooks; homebrew-tap has
  none. A shared baseline would set `plansDirectory` to `docs/plans`, turn
  `attribution` off (no co-author trailer or session link in commits and pull
  requests), add item 14's hook, and deny the publishing commands: `git push`,
  `git commit`, `gh pr`, `gh issue` and `gh release` writes, `gh secret`,
  `gh variable` and `gh workflow run`.
- **How:** a template, with each target's own allows in its
  `shared:if repo=<name>` block. The "leave: project settings" row in the
  table under Later changes with it.
- **Read (Claude Code's docs, "Configure permissions" and "Settings files
  and precedence"):** a personal file cannot lift a committed deny. Rules
  from every settings file combine and are evaluated deny, then ask, then
  allow: "If a tool is denied at any level, no other level can allow it",
  and "if user settings allow a permission and project settings deny it,
  the deny rule blocks it". An `ask` rule holds against a personal allow
  too. A committed deny or ask applies at once, where a committed allow
  waits for each contributor to trust the folder. A single-value key goes
  the other way: `.claude/settings.local.json` sits above the committed
  file, so a contributor's own `attribution` or `plansDirectory` wins
  there, though one in `~/.claude/settings.json` does not. Hooks:
  `disableAllHooks` may be set in any file; whether a personal one turns
  off a committed hook, and whether hooks from several files all run, was
  not on the pages read. A `PreToolUse` hook's `allow` does not get past a
  deny rule either.
- **Decided on that read:** the deny list stays a deny list. A contributor
  working with an agent of their own edits the committed settings file on
  their machine as they like; a pull request that carries an edited
  settings file with no explanation is closed. The shared pull request
  template asks for that explanation, in a line under its AI disclosure.
- **Another shape for How:** a baseline file and a merge in `sync-remote`, in
  place of `shared:if repo=<name>` blocks: the target keeps its own entries
  and gains the baseline's, a deny of its own that a baseline pattern ending
  in `*` covers is dropped, and a check names any key the settings schema
  does not hold. A target's allows then stay in the target.

#### 22. `AGENTS.md`, a conduct file for coding agents (_batch_, M)

- **What:** Codex, Copilot and Cursor read a root `AGENTS.md` natively, and
  Claude Code reads it through `@AGENTS.md` as the first line of `CLAUDE.md`. A
  short shared one would hold the conduct every target shares: no AI
  attribution; no secret, identifier or personal data in a file or reply; a
  step not run is reported as not run; push, tag, release or comment only on
  the developer's word; stop the services a step started. Each target's
  `CLAUDE.md` then drops what the file repeats.
- **Note:** this is the most visible file here. It states the owner's agent
  policy to every visitor.

## On hold

### Fixes in this repository, on hold

#### 4. The `$/` rewrite and zizmor `self-repository` (_batch_, M)

- **What:** Scorecard v5.6.0, which `ossf/scorecard-action` v2.5.0 ships,
  reads `uses: $/...` as a local action, so the rewrite of every
  `uses: ./.github/...` to `$/.github/...` and `self-repository` back on in
  `.github/zizmor.yml` could follow. Blocked: actionlint 1.7.12, the newest,
  rejects `$/` ("ref is missing"). Every repository's lint gate runs actionlint.
  [rhysd/actionlint#711](https://github.com/rhysd/actionlint/issues/711) and pull
  request 732 are open, but its last release is 2026-03-30 and its last commit
  2026-04-19, so a fix may not come; 1.7.12 is still the newest and #711
  open. jactionlint accepts it but is not taken for now (item 7). Not
  evaluated: the fork `kjanat/actionlint`, which says it is a drop-in CLI with
  `$/` and `ubuntu-26.04`, and a `paths` ignore in `.github/actionlint.yaml`
  for the two `$/` messages, as #711 suggests.
- **How, once actionlint accepts it:** rewrite the shared workflows and each
  target's own, extend `lint_workflows.sh` rule 7 to `$/` (it checks the
  sparse-checkout list for `./` refs only), re-enable the rule, and update
  each target's disabled-rules note.

#### 6. Drop the `ubuntu-26.04` label from `.github/actionlint.yaml` (S)

- **What:** every workflow names `ubuntu-26.04` ([CHANGELOG](CHANGELOG.md),
  2026-10-21), and `.github/actionlint.yaml`, shared with every target, tells
  actionlint 1.7.12 the label. It goes once an actionlint release knows 26.04.

### Integrations and replacements

#### 7. jactionlint in place of actionlint (_batch_, decided against for now)

- **What:** [jdx/jactionlint](https://github.com/jdx/jactionlint), an
  MIT-licensed fork of actionlint that accepts `uses: $/...`, which would
  unblock item 4. Not taken: the first release was 2026-10-05, it reached v2.3.0
  within three weeks with a major bump four days in, kept shipping minors
  (v2.6.0 on 2026-11-12, v2.7.0 on 2026-11-28, v2.7.2 on 2026-12-13), took
  another major bump (v3.0.0 on 2026-12-17, whose release title gives it
  a new name and says it is rewritten in Rust; v3.1.0 the day after, v3.2.0 on
  2026-12-26), and has one maintainer. mise 2026.12.9's registry marks
  `actionlint` deprecated in its favour. Revisit once it has a settled
  release history, or drop it if actionlint accepts `$/` first. The trial
  and the swap's list below are from v2.3.0, before the rewrite and the new
  name, and none of it was tried on v3.
- **Tried (v2.3.0, on a copy of the tree with every local `uses:` rewritten
  to `$/`):** `--profile=correctness` is clean where actionlint 1.7.12 fails
  every `$/` line; it reads a `$/` action's `action.yml`, so an unknown or
  missing input fails as it does for `./`. Its `self-repository` rule, with a
  `--fix=unsafe` rewrite, matches zizmor's. The default profile finds nothing
  new on this repository's workflows; `pedantic` adds 34 (`require-shell`
  17, `require-expression-wrapping` 10).
- **What the swap would take:**
  - Long options only: `-config-file` and `-oneline` are refused, so
    `scripts/check.sh` and `tests/check_test.sh` change. It runs only inside
    a git repository.
  - It reads `.github/actionlint.yaml` but applies its larger `default`
    profile unless the file sets `profile: correctness`; pin that to keep
    today's checks across its fast releases.
  - Linting `files/` here: a `$/` action and a `workflow_run` workflow name
    resolve against this repository's root, so `advisory-note`,
    `fetch-latest-artifact` and pages.yml's `Coverage` trigger are reported
    missing. Lint the renderings in a scratch git tree shaped like a target,
    or ignore `invalid-local-action` and `workflow-run-names` there.
  - An entry in the mise list and its lock in place of actionlint's: its
    archives follow actionlint's naming (`jactionlint_%v_linux_amd64.tar.gz`)
    with a checksums file and a Sigstore bundle.
  - sharerr-rs's required check `workflow lint (zizmor + actionlint)` is
    renamed in its ruleset by hand if the job name changes.
- **Not evaluated:** it claims a rule for every zizmor 1.30.1 audit (zizmor is
  pinned at 1.33.1 since), which could later replace zizmor as well.

## Later

### Integrations and replacements, later

#### 8. A shared push ruleset

Rulesets of type `push` apply to every branch and can refuse paths
(`*.key`, `*.pem`, `.env`, `secrets/`) and files over a size. One
`rulesets/push.json` rendered and diffed like the other three would make the
`.gitignore` secret patterns a server-side rule. Low value for one
maintainer whose `gitleaks` check runs on every push; worth it only if a
target gains contributors.

### Candidates from say-hi's CI pass

Raised by a pass over say-hi's own workflows that dropped its tag-time checks,
narrowed its weekly run and cached a fixture image. None is weighed yet;
item 28, in the [CHANGELOG](CHANGELOG.md), came from the same pass.

#### 29. `lint_workflows.sh`: no suite at tag time (M)

Rule 9 fails a tag workflow that checks a changelog. say-hi's `release.yml`
held two more checks only a further commit could satisfy: a walk of the
upgrade from the previous tag, and a rerun of the lint group on a commit the
gate had already required green CI for. A rule that flags a tag-triggered
workflow running a test or lint suite over files the job did not itself
generate would catch the class. First, one read of the other targets' release
workflows for the same shape.

#### 30. Scheduled runs scoped to their purpose (M)

say-hi's weekly `ci.yml` run started 13 jobs where its comment named one
purpose. A convention, or a lint rule, that a workflow with `schedule` beside
other triggers says which jobs the schedule is for and gates the rest on
`github.event_name`.

#### 31. Advisory jobs on demand (S)

An advisory job that exists to explain another job's failure (say-hi's
profiler, for a tripped benchmark) can wait on that job's outcome through a
job output, instead of taking a runner on every pull request. A convention to
write down, and one read of the shared workflows' advisory jobs for the shape.

#### 32. A shared composite that caches a built fixture image (M)

say-hi's `.github/actions/sshd-image/action.yml`: `actions/cache/restore`
then `docker load` before the suites, `docker save` then `actions/cache/save`
after them, keyed on the files the image is built from; its harness skips a
build when the image carries a label naming its recipe. A candidate for
`files/` once a second target builds fixture images.

#### 33. A note on cache scope (S)

A cache saved by a `pull_request` run is readable by that pull request alone,
and a push to `main` that reuses its pull request's results saves none, so a
cache meant for every pull request has to be saved by a run on the base
branch. A scheduled job added to seed it is not the answer: no weekly job is
added for this. Where the note lives: `files/.claude/rules/` is where the
shared conventions sit, each loaded by its `paths:` when a matching file is
read, and none there covers workflows yet. A rule scoped to
`.github/workflows/` and `.github/actions/` would hold this note, and items
30 and 31's conventions with it. Proposed, not chosen.

#### 34. Build timing before caching (S)

say-hi's harness prints each image build's seconds, so a layer cache can be
weighed from one run's log. The same one-line measurement in the other
targets' docker builds would say whether any merits a cache.

### Candidates from a read of the settings, ignore and editor files

#### 36. `rulesets apply`, and the workflow token's default (M)

- **What:** `scripts/go.sh rulesets` renders and diffs. The rulesets are
  imported in the browser, and SHA pinning and immutable releases are set by a
  `gh api -X PUT` typed from the [README](../README.md) ("The rulesets"). The
  default permission of a workflow's token (`default_workflow_permissions`,
  `can_approve_pull_request_reviews`) is neither set nor compared:
  `lint_workflows.sh` rule 3 holds each workflow's own `permissions`, not the
  repository's default.
- **How:** a `tokenDefault()` beside `pinning()` and `immutable()` in
  `scripts/go/rulesets/target.go`, compared by `diff`; and
  `rulesets apply NAME`, which prints each call and sends them only with
  `--apply`, the pinning call sending the repository's current
  `allowed_actions` back with it. Run from a machine under an admin token,
  never from `sync.yml`, whose App holds no Administration permission.
- **Verify first:** that a ruleset's `PUT` replaces it whole, and what the
  App's tokens read of the two keys.

#### 37. A shared hook under `/.claude/hooks` would be ignored (S)

The shared `.gitignore` ignores the paths a sandboxed session mounts
placeholders over. For `/.vscode` it adds `!/.vscode/`, so the placeholder, a
file, stays ignored and a real folder is never hidden. `/.claude/hooks` and
the other entries that are folders where they are real have no such line, so
the first file of a shared hook (item 15) would need `git add -f`, with no
warning. One `!/<path>/` line for each. Verify first: that git reads the pair
as written over a sandbox mount.

#### 38. `.editorconfig`: tabs for a Makefile (S)

The shared `.editorconfig` sets tabs for Go alone, so a `Makefile` or a `*.mk`
in a target would get space-indented recipes from an editor that reads it. No
target holds one, by a walk three levels down, so it costs nothing until one
does: a `[{Makefile,*.mk}]` section with `indent_style = tab`.

### More files into `files/`

From `scripts/go.sh near-census --normalize` over the sibling checkouts. The
template engine's `shared:if repo=<name>` blocks already carry per-target
rows in `dependabot.yml` and the mise list, so a file that is mostly common
with a per-repository tail is a template, not a per-repository file.

| Path                    | Held by                     | Alike                         | Call                                   |
| ----------------------- | --------------------------- | ----------------------------- | -------------------------------------- |
| `.prettierignore`       | 4 repos, 6 to 8 lines       | differ by build dirs          | leave                                  |
| `.typos.toml`           | 4 repos, 14 to 50 lines     | a common head, per-repo words | leave                                  |
| `.hadolint.yaml`        | say-hi, sharerr-rs (34, 29) | instadroid's is 3 lines       | leave                                  |
| `.tool-versions`        | 3 repos, 2 to 4 lines       | different tools               | leave                                  |
| `docs/GOVERNANCE.md`    | 3 repos, 51 to 82 lines     | ratio 0.24 to 0.27            | leave, or template its policy sections |
| `.claude/settings.json` | 4 repos                     | differ                        | leave: project settings                |

## Decisions

- A file joins `files/` with a single target when it is a kind of
  file any repository may carry, such as a common config or an agent rule, and
  holds nothing that could only ever apply to one repository.
- Item 2: the jobs listed under its "Stay `audit` by decision" stay `audit`.
- Item 7: jactionlint is not taken for now; revisit once it has a settled
  release history.
- Item 11: sync pull requests keep running sharerr-rs's `CodeQL (rust)`,
  about six minutes each, as an accepted cost: a skipped job holds the merge
  while the ruleset requires code scanning results
  ([CHANGELOG](CHANGELOG.md)).
- Item 13: mise replaces `tools.txt` and its scripts; a standard system is
  preferred over custom code. ci-shared generates each target's `mise.lock`
  for now; other ways to generate it are open.
- Items 15 and 22: committed agent settings and conduct bind every
  contributor's agent in these repositories, not only the owner's. A
  contributor is free to edit the committed settings file on their own
  machine for an agent of their own, since no personal settings file lifts a
  committed deny; a pull request with an edited settings file and no
  explanation is grounds to close it at once.
- Item 27: `typescript` is pinned in a package file of say-hi's own, not in
  the shared package file, which cannot take a block, and not in what every
  target installs.
- Item 35: CodeQL scans `go` in this repository beside `actions`.
- Item 35: this repository's Go lint setup is shared through `files/` with
  any target that holds Go.
- Item 35: say-hi's CodeQL scans `go` too, for the module in its `tests/go`;
  no check of that name joins its required ones, which hold code scanning
  results as a whole.
- Item 35: `scripts/go.sh protection` does not check each repository's name
  and branch again after `internal/repos` has read and checked them.
- Item 8: a shared push ruleset is not worth it while one maintainer works the
  targets and `gitleaks` runs on every push.
- Item 14: `plan-scan` gets no default `plan-scan.paths` over `CLAUDE.md`,
  `README.md` and `docs/*.md`, which fails every target on deliberate content
  ([CHANGELOG](CHANGELOG.md), 2026-11-20, has the counts). A target may list
  its own globs once those are clean.
- `bug_report.yml` and `feature_request.yml` stay per-repository, and so do
  `.prettierignore`, `.typos.toml` and `.hadolint.yaml`: they share a line or
  two, and a template would be mostly per-repository blocks.
- The shared rulesets require no approving review, so the owner merges their
  own pull requests; Scorecard's Branch-Protection scores that 3/10
  ([README](../README.md), "The rulesets").
- The sync keeps the Git data API and its SSH signing key. GitHub's
  `createCommitOnBranch` mutation would sign the sync commit itself, but its
  file additions carry no mode: every file lands as 100644 and an existing
  file's bit cannot change, while the synced scripts that workflows run by path
  are 100755. The mutation suits a single non-executable file only.

## Done

Finished items, newest first, are in [CHANGELOG.md](CHANGELOG.md).
