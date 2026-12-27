# ci-shared

The one source for the CI files several repositories carry byte-identical:
composite actions, helper scripts, lint configs, the Markdown tool lockfile and
a few workflows. Each repository keeps its own copy, so local runs, editors,
Scorecard and zizmor see ordinary files; nothing in a target refers back here.
[USAGE.md](USAGE.md) lists which repositories receive each file.

## Using an action from another repository

A repository outside the sync can call a composite action here directly,
pinned to a commit like any other action. Use the `files/` path: the
`.github/actions/` entries of this repository are symlinks, which the runner
does not preserve on every platform.

```yaml
- uses: ivylikethevine/ci-shared/files/.github/actions/upsert-tracking-issue@<40-char sha> # <tag>
  with:
    label: tool-versions
    label-color: 0E8A16
    label-description: A pin is behind its upstream release
    title: Pinned tools and dependencies are behind upstream
    resolved: ${{ steps.check.outputs.problems == '0' }}
    close-comment: Every pin is current again.
    resolved-when: every pin is current
    body-file: ${{ runner.temp }}/issue.md
```

`advisory-note`, `fetch-latest-artifact`, `mark-tree` and
`upsert-tracking-issue` need nothing else: each uses `github.token`, and the
ones that read `.github/scripts/lib.sh` find it beside the action in the
downloaded repository. `setup-tools` reads the caller's own checkout:
`.config/mise/conf.d/ci-tools.toml` and `.config/mise/mise.lock`, which a
caller that is no target writes for itself. The scripts under
`.github/scripts/` and `actions/apt/lib.sh` cannot be called this way; copy
them, or make the repository a target.

## Layout

| Path                           | Holds                                                                                                                                 |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------- |
| `files/`                       | the master copies, at the path they have in a target                                                                                  |
| `repos/<name>.toml`            | one target: its repository, sync branch, files, template and ruleset values                                                           |
| `repos/_<group>.toml`          | a group of files; a target takes `_base` with `base = true`, or a list with `base = ["_base", "_images"]`, less its `skip`            |
| `USAGE.md`                     | each file against the repositories receiving it, written from `repos/`                                                                |
| `scripts/check.sh`             | the shipped checks, run over this repository and `files/`                                                                             |
| `scripts/go.sh`                | builds and runs one of the Go programs in `scripts/go/`, the module `scripts/go.mod`                                                  |
| `scripts/go/config/`           | validates `repos/` and prints it as JSON, for the scripts to read                                                                     |
| `scripts/go/template/`         | lists the paths each target receives, renders a file as a target receives it, and carries the mise lock's markers                     |
| `scripts/go/job-durations/`    | measures how long each job takes when it passes, to size `timeout-minutes`                                                            |
| `scripts/go/retried-timeouts/` | logs each job that timed out and passed when rerun, under `local/`                                                                    |
| `scripts/go/near-census/`      | scores how alike the checkouts' copies of each shared path are, to find files for `files/`                                            |
| `scripts/go/internal/repos/`   | reads and validates `repos/` and `rulesets/self.toml` for the programs                                                                |
| `scripts/go/internal/gh/`      | calls GitHub's API through `gh api`: reads a page at a time, trying a 5xx again, and writes once                                      |
| `scripts/go/internal/render/`  | renders a file of `files/` as a target receives it, and says which paths a target receives as templates                               |
| `scripts/go/internal/protect/` | checks a repository's `main` and `dev` are protected from its token                                                                   |
| `scripts/go/internal/cli/`     | the flags and the line-at-a-time output the programs that run long share                                                              |
| `scripts/usage.sh`             | writes `USAGE.md`; `--check` fails when it is stale                                                                                   |
| `scripts/census.sh`            | groups the CI and tooling files local checkouts share by content, to find drift                                                       |
| `scripts/sync_local.sh`        | copies `files/` into the checkouts beside this one                                                                                    |
| `scripts/canary.sh`            | runs each target's `canary` command on a clone of its sync branch with `files/` written in                                            |
| `scripts/mise_lock.sh`         | writes or bumps the shared mise lock, or checks it and each target's rendering against mise's own                                     |
| `scripts/go/sync-remote/`      | opens or updates a pull request per target through the GitHub API                                                                     |
| `scripts/go/protection/`       | fails unless each target's `main` and `dev` are protected from its token                                                              |
| `scripts/go/rulesets/`         | renders `rulesets/` for a target, or diffs it against the live rulesets                                                               |
| `scripts/sync_prs.sh`          | reports each target's open sync pull request: its age and its checks                                                                  |
| `scripts/own_files.sh`         | writes this repository's own copies of the shared files it uses                                                                       |
| `scripts/apply_bumps.sh`       | edits the pins the version check reports behind, sha256s and locks included                                                           |
| `scripts/bump_pr.sh`           | opens or updates the pull request holding those edits                                                                                 |
| `scripts/stale_pins.sh`        | lists the `uses:` pins in the targets' own workflows that differ from `files/`'s                                                      |
| `scripts/bump_pins.sh`         | moves a target's own `uses:` pins to `files/`'s, or to pins given                                                                     |
| `docs/SECURITY.md`             | what is in scope here and how to report a vulnerability privately                                                                     |
| `rulesets/`                    | the rulesets every target shares, in GitHub's import format                                                                           |
| `rulesets/self.toml`           | this repository's own values in the shared `main` ruleset                                                                             |
| `tests/`                       | a suite per script, run side by side against fixtures and a fake `gh`                                                                 |
| `requirements-dev.in`          | the Python dev tools (constricter, pip-audit, reuse, and coverage.py from `requirements-coverage.in`); each `.txt` is its hashed lock |
| `pyproject.toml`               | those tools' settings                                                                                                                 |
| `.golangci.yml`                | golangci-lint's settings for the Go in `scripts/`, this repository's copy of the shared file                                          |
| `.github/workflows/`           | `sync.yml`, `checks.yml`, `bump-tools.yml` and copies of four shared ones                                                             |

A file belongs here once two targets hold it byte-identical, or when it is a
kind of file any repository may carry, such as a common config or an agent rule
under `.claude/rules/`, with nothing in it that could only ever apply to one
repository; such a file may start with a single target. Per-repository
files stay in their repository: `check_tool_versions.local.sh`, the
bug-report and feature-request forms, and every workflow that differs. The mise
list `.config/mise/conf.d/ci-tools.toml`, its lock and `dependabot.yml` are the
exceptions: a target's own tools and entries live here too, in its
`shared:if repo=<name>` blocks, so any change to them is an edit here.

## Changing a shared file

1. Edit it under `files/`. To share a new file, copy it in, add its path to
   `repos/_base.toml` (and the `skip` of each target that should not receive
   it) or to the `files` list of each `repos/<name>.toml` that should, and run
   `scripts/usage.sh`. After a change to a file this repository keeps its own
   copy of (`OWN` in `scripts/own_files.sh`), run `scripts/own_files.sh`.
2. Run `scripts/check.sh`, and `scripts/canary.sh` when a target's tests read
   the file.
3. `scripts/sync_local.sh --check` lists the checkouts that differ. The
   checkouts themselves are left alone: the sync pull requests of step 4 carry
   the change.
4. The weekly `sync.yml` run opens one draft pull request per target on
   branch `ci-sync`, holding what `main` gained that week, or updates the one
   still open; a manual run does the same sooner, for every target or the
   ones it names. No push starts a sync, so a week's changes cost each target
   one pull request. The target's CI skips drafts, so it runs once the pull
   request is marked ready. The run's job summary lists each target's pull
   request and the files it changes.

`scripts/census.sh --drift` lists every CI or tooling path whose copies
disagree across the local checkouts, shared here or not; `--gaps` lists, per shared
file, the targets holding a copy their `repos/<name>.toml` does not list (which
the sync never refreshes) and the targets holding none. On GitHub, the weekly
`sync.yml` run's `scripts/go.sh sync-remote --drift` follows its sync and fails
for each target whose shared files still differ from `files/` with no sync
pull request open: one the sync could not write to. A target edited by hand,
or whose pull request was closed unmerged, gets a pull request from that sync.
The same run's
`scripts/go.sh rulesets diff` fails for each target whose rulesets differ from
`rulesets/`, and `scripts/sync_prs.sh` for each sync pull request with a failed
check, no checks, or open over two weeks, so a shared file that breaks a target
shows up here. The last is off until the repository variable `SYNC_PR_REPORT`
(_Settings → Secrets and variables → Actions → Variables_) is `true`, which
waits on the sync App's Checks and Commit statuses read. These and the token
and protection checks keep one `sync-health` issue open until a weekly run
passes.

Sync pull requests go into each target's `dev`, where its other work lands,
and reach `main` with the target's next pull request from `dev`, so `main`
holds no change `dev` lacks and nothing is merged back. Each target's CI and
CodeQL run on a pull request into `dev`. What reads `main` alone (the
scheduled workflows, the runs on a push to `main`, Scorecard) sees the new
files once that pull request merges.

## Roadmap

[docs/ROADMAP.md](docs/ROADMAP.md): fixes, candidate integrations and
replacements, files that could join `files/`, and known issues, each with what
to verify first.
[docs/CHANGELOG.md](docs/CHANGELOG.md) holds the items that are done, newest
first.

## Templates

A file that differs between targets only by a few values or lines is a
template. Its copy in `files/` spells a value `__key__` and marks lines kept
only when a key is set (`shared:if key`), unset (`shared:unless key`) or has
one of a few values (`shared:if key=a,b`), up to `shared:endif`; a
`shared:else` between them keeps the other lines instead. Blocks nest, and a
marker is a `#` comment line, or `<!-- shared:if key -->` in Markdown. The target's
`[templates."<path>"]` table sets the values: words separated by single spaces,
holding no `%`, `&` or `\`. Its `[values]` table sets values every template it
receives takes, such as its language; a path's table may not repeat one. The
key `repo` is always set, to the target's name, so a file may spell `__repo__`
or `shared:if repo=<name>` with no table.

```toml
[values]
language = "rust"

[templates.".github/workflows/advisories.yml"]
tool = "cargo-deny"
```

Every script renders before comparing or copying, so a target never sees a
marker, and `scripts/check.sh` lints each template as every target receives it,
and fails when a rendering still holds a `__key__` some target sets. Its comments
say which raw lints skip a template. actionlint and zizmor read every workflow
raw, so a key whose value differs between targets is one line spelling
`__key__`, not two `shared:if` branches, which they reject as a duplicate.

## Checking this repository

This repository runs the checks it ships, on itself and on `files/`. The lint
configs at the root, `.github/zizmor.yml`, `.github/package.json` and its lock,
and the helpers under `.github/actions/` and `.github/scripts/` are symlinks
into `files/`, so there is one copy of each. `.config/mise/conf.d` and
`.config/mise/mise.lock` are too, the unrendered list and lock with every
target's tools, and the root `mise.toml` locks this root's tools
(`[tool_config] locked`), so a `mise install` here installs the lock's
versions; a global config's tools keep their own policy.
One file is this repository's own:
`.github/scripts/check_tool_versions.local.sh` points the version check at the
Markdown tools' and Python tools' manifests and the action pins under `files/`.

It runs four of the workflows it ships, as its targets do: `codeql.yml` (the
`actions` language, and `go` for the module in `scripts/`), `scorecard.yml`,
`link-check.yml` and `tool-versions.yml`, the last three following
`checks.yml`, which is named `CI` for them. Its `tool-versions.yml`,
`dependabot.yml`, `.gitignore`, `.gitleaks.toml`, `REUSE.toml` and
`.golangci.yml` are the templates rendered for `repo=ci-shared`. A workflow or
a `.gitignore` cannot be a symlink, and a template's markers must not reach a
copy, so `scripts/own_files.sh` writes each as a copy, the other workflows
rendered with no values, and `scripts/check.sh` fails when one is stale.

Every script, Go program and Python file here has a test suite with 100%
coverage, the Python passes constricter at `suffocate`, and the Go passes every
golangci-lint linter `.golangci.yml` leaves on. A script that is not worth a suite is
run from a temporary directory and not kept.

- `scripts/check.sh` runs every linter and audit these repositories share, and
  checks that this repository's generated files are current; its `run` lines are
  the list. `checks.yml` runs it on every push and pull request. Locally it needs the
  lock's tools on `PATH` (`mise install`, then `mise activate` or
  `mise bin-paths`), `npm ci --prefix .github` once, and
  `requirements-dev.txt` in a virtual environment whose `bin/` is on `PATH`:
  `python3 -m venv local/venv && local/venv/bin/pip install --require-hashes --no-deps -r requirements-dev.txt`.
  `scripts/check.sh --fast` runs the linters and formatters alone, each over
  the files it reads among those changed since the last push, in seconds: it
  takes the tools on `PATH` at whatever version, with `local/venv/bin` ahead
  of them, and leaves the pins, the audits, gitleaks, REUSE and the generated
  files' and templates' checks to the full run.
- `scripts/canary.sh` runs the tests of each target that reads shared files
  against this tree's `files/`: a `repos/<name>.toml` with
  `canary = ["<command>", "<argument>", ...]` is cloned at its sync branch
  from GitHub, `files/` is written in as `scripts/sync_local.sh` writes it, and
  the command runs from the clone's root. `checks.yml`'s canary job runs it on
  every push and pull request, so a change that breaks a target's test fails
  here before it reaches that target's sync pull request. A target's own file
  that copies a value from a shared one cannot change in the same sync pull
  request, so such a value belongs in a shared file instead, as the CI tools'
  versions are in `.config/mise/mise.lock`.
- `.config/mise/conf.d/ci-tools.toml` lists the CI tools, each at `"latest"`,
  a target's own in `shared:if repo=<name>` blocks, and
  `.config/mise/mise.lock` holds their versions, checksums and download URLs.
  `scripts/mise_lock.sh` writes the lock from the unrendered list, each tool's
  entry inside the markers its line has, so each target renders the lock of its
  own tools; `--bump` moves every tool to its newest release at least 7 days
  old. `scripts/check.sh` runs `--check`, which has mise, offline, confirm the
  lock and each target's rendering byte for byte. A target's own lock cannot be
  one shared file: a `mise install` there rewrites `.config/mise/mise.lock`
  down to that target's tools.
- `.github/scripts/check_tool_versions.sh` reports every pin behind the newest
  release past the cooldown; `tool-versions.yml` runs it weekly and keeps a
  `tool-versions` issue open while one is behind. `bump-tools.yml` follows it
  weekly: `scripts/apply_bumps.sh` makes the edits with no secret in reach, and
  `scripts/bump_pr.sh` writes them to one draft pull request from `tool-bumps`
  into `dev`, with a commit GitHub signs for the sync App. A bump it cannot make is listed in
  that pull request's body and fails the run.
- `tests/run.sh [SUITE...]` runs the suites (`T_ONLY=<regex>` picks tests
  within one); each builds its own fixture tree and points the scripts at it
  through `CI_SHARED_DIR`. They need Go at `scripts/go.mod`'s version or
  newer; CI takes the runner image's. `tests/coverage.sh` runs them under
  bashcov, coverage.py and `go build -cover`, and fails unless every statement
  of `scripts/*.sh` and of the Go ran and every line and branch of the Python
  did;
  `checks.yml`'s coverage job runs it. It needs bashcov (`checks.yml`'s
  `BASHCOV_VERSION`, and ruby), the `shfmt` and `yq` pins and the virtual
  environment above; `tests/coverage.py` explains how bashcov's line counts
  are mapped to statements.

## The sync App

The sync writes through a GitHub App the repository owner creates and
installs (_Settings → Developer settings → GitHub Apps → New GitHub App_), no
webhook, installable only on this account, and installed on every target and,
for `bump-tools.yml`'s pull request, on this repository.
Each `sync.yml` run mints one installation token per target with
`actions/create-github-app-token`, scoped to that repository alone, valid
for an hour at most and revoked when the job ends. Nothing expires to renew.

- **Permissions:** Contents read and write (a pull request needs its branch
  pushed), Pull requests read and write, Workflows read and write (the synced
  files include `.github/workflows/`), Checks read and Commit statuses read
  (`scripts/sync_prs.sh` reads the checks on the sync pull request, once
  `SYNC_PR_REPORT` turns it on); Metadata read is added automatically. No
  Administration permission: without it, GitHub hides a ruleset's
  `bypass_actors`, which `scripts/go.sh rulesets diff` then compares without, and
  `scripts/go.sh protection` reads the bypass that matters, the App's own.
  Each mint step requests exactly these, so a permission granted to the App
  later reaches the tokens only once the steps request it too, and one the App
  lacks fails the mint.
- **Credentials:** the `sync` environment holds the App's client ID as the
  variable `SYNC_APP_CLIENT_ID` and one of its private keys, the whole PEM
  file, as the secret `SYNC_APP_PRIVATE_KEY`. The environment's _Deployment
  branches and tags_ are limited to `main`, so a run from any other ref cannot
  read them.

The scripts read target `<name>`'s token as `SYNC_TOKEN_<NAME>`, the name in
capitals with `-` as `_` (`SYNC_TOKEN_SAY_HI`). In `sync.yml`, the `tokens` step
exports each `app-<name>` mint step's token under that name. A new target needs
the App installed on it and its mint step: an `id: app-<name>`, `TARGET: <name>`
and `with: *mint`; until then the sync skips it. The job's `env` passes its own token as
`SYNC_TOKEN_CI_SHARED`, for this repository's protection and rulesets checks;
it is no secret, and no sync writes with it.

Contents write lets a token push any branch of its target, not just
`ci-sync`. The rulesets on each target's `main` and `dev` keep it to pull
requests, provided the App can bypass them only through a pull request; it is
no bypass actor, so it cannot. `scripts/go.sh protection` checks this and
fails closed on any error; `scripts/go.sh sync-remote` runs it on each target
before writing to it, and a target that fails gets nothing while the others
still sync.

For a local run, `GH_TOKEN` stands in for any target whose `SYNC_TOKEN_<NAME>`
is unset.

## The signing key

Both rulesets require signed commits, and GitHub blocks every merge method
while a pull request holds an unsigned one, so `sync-remote` signs each
sync commit. The key is an SSH key used for nothing else:

- **Private half:** the `sync` environment's secret `SYNC_SIGNING_KEY`, the
  whole OpenSSH key file, without a passphrase.
- **Public half:** a signing key (_Settings → SSH and GPG keys → New SSH key →
  Key type: Signing Key_) of the account whose verified email `sync.yml` sets
  as `SYNC_COMMITTER_EMAIL`. It stays out of `.github/allowed_signers`, which
  gates release tags.

The script recomputes the commit object it signed and fails a target, before
moving its branch, when GitHub's copy hashes differently or GitHub does not
verify it. A local run sets `SYNC_SIGNING_KEY`, `SYNC_COMMITTER_NAME` and
`SYNC_COMMITTER_EMAIL` itself; `--dry-run` needs none of them.

## The rulesets

`rulesets/main.json`, `rulesets/dev.json` and `rulesets/stable.json` are the
rulesets every target shares; the `[rulesets.main]` table of
`repos/<name>.toml` holds what is a target's own on `main`, its required status
checks each `{ context = "<name>" }`, with an `integration_id` only when an app
other than GitHub Actions reports it.

No review approval is required, so the repository owner merges their own pull
requests; Scorecard's Branch-Protection check scores that 3/10, and a required
approval would lift it to 8/10.

`scripts/go.sh rulesets render <name> main|dev|stable` prints a ruleset to import
(_Settings → Rules → Rulesets → New ruleset → Import a ruleset_);
`scripts/go.sh rulesets diff [NAME...]` shows where the live ones differ, and
the weekly `sync.yml` run fails on any.

This repository's own `main` is held to the same `main` ruleset, with the
values in `rulesets/self.toml` (`render ci-shared main`), since what it holds
reaches every target as a pull request; its `dev` and tags are not. The weekly
run reads it, and `scripts/go.sh protection` checks its `main`, with the
job's own read-only token, passed as `SYNC_TOKEN_CI_SHARED`.

Two repository settings sit beside the rulesets, set by hand in each
repository with an admin token:

- **Actions pinned to a full-length commit SHA**, in every repository
  (_Settings → Actions → General_):
  `gh api -X PUT repos/OWNER/REPO/actions/permissions -F enabled=true -f allowed_actions=ALLOWED -F sha_pinning_required=true`,
  ALLOWED being the `allowed_actions` a GET of the same path returns, so the
  PUT changes nothing else. GitHub then refuses an unpinned `uses:` at run time, on every branch; a
  reusable workflow stays exempt. `lint_workflows.sh` rule 5 checks the same
  in-tree.
- **Immutable releases**, where `repos/<name>.toml` sets
  `immutable_releases = true` (_Settings → General → Releases_):
  `gh api -X PUT repos/OWNER/REPO/immutable-releases`. A published release's
  tag and assets are then locked, so a release workflow must attach every
  asset while the release is a draft and publish it last; `gh release create`
  with its assets does.

`scripts/go.sh rulesets diff` compares both, but GitHub shows them only to a
token with Administration read, which the sync App lacks: the weekly run
names them as hidden, and a local run with an admin token compares them.
