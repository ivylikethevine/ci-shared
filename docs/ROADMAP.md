# Roadmap

What this repository and the files it ships could take next, from a reading of
the whole tree, a run of its own checks and drift report, a census of the
checkouts beside it, and the upstream state of each tool and GitHub feature in
play. Each item says what, why, how, and what to verify first. Items marked
_batch_ are shared CI items: they go to every repository as one hand-run batch
([README](../README.md), "Checking this repository"), never to one alone. A
finished item moves to [CHANGELOG.md](CHANGELOG.md).

## Where it stands

As of 2026-12-15, branch `dev`, one commit ahead of `main`, which is at pull
request 55's merge, with the shellcheck fix below uncommitted on it. Run dates
are UTC.

- Everything through pull request 55 (2026-12-13: the DNS-experiment
  workaround and `rerun-timeouts.yml` removed) is on `main`. Its push's `CI`
  and `Sync` runs passed (49157808214, 49157808190), and so did the weekly
  `Sync` of 2026-12-15 (49531803035). No target has a sync pull request open,
  and none's `main` holds `rerun-timeouts.yml` or a workflow with a
  `dns-experiment` step, read from GitHub and from each checkout's last fetch
  on 2026-12-15.
- On `dev` since 2026-12-15 ([CHANGELOG](CHANGELOG.md)): every target's
  `sync_branch` is `dev`, and the tool-bump pull request goes into this
  repository's `dev`, `bump-tools.yml` reading and writing `dev`'s tree. That
  day no target's `dev` lacked a commit of its `main` (each checkout's last
  fetch). Passed that day on that tree: `tests/run.sh bump_pr` (7 tests),
  `scripts/usage.sh --check` and `scripts/check.sh --fast`. Not run: the
  other suites, `tests/coverage.sh`, the full `scripts/check.sh` here, a
  sync into `dev`, and a `Bump tools` run.
- Issue 50 is open, and pull request 56 holds its bumps since 2026-12-15:
  fourteen pins, harden-runner v2.24.0 and shellcheck 0.12.0 among them, and
  `checkbashisms` 2.26.18 left for a hand. The `Bump tools` run that opened it
  (49460358996) failed, as a run does when a bump is left for a hand; its log
  was not read. It goes into `dev` since its base was changed, with `dev`
  merged into its branch.
- On that pull request `Checks` failed (run 49627480120) at shellcheck alone,
  every other check of `scripts/check.sh` and `Canary`, `Coverage`, `CodeQL`
  and `Scorecard` passing: shellcheck 0.12.0 reports SC2337 at
  `tests/check_test.sh`, a pipe into `grep -q` under pipefail. The line reads
  its input from a process substitution in the tree, uncommitted, and
  `tests/run.sh check` (22 tests) and `scripts/check.sh --fast` passed on it
  that day. Not shown
  against 0.12.0 here, where shellcheck is 0.11.0; the pull request's next run
  is the proof.
- shellcheck 0.12.0 over the targets, on 2026-12-15, by running it and
  0.11.0 the same way (`-x -S style`) over every tracked shell script of
  each checkout: say-hi 138 new findings (135 of SC2337, in 31 files under
  `tests/`, and 3 of SC2336, `cp -r`), instadroid 6 and sharerr-rs 2, all
  SC2337, and none here, in homebrew-tap or in python-constricter. No other
  new check fires, and each is a warning, so each of the three fails its
  lint on it. Decided by the owner that day: the bump goes through, and
  each of the three fixes its own before its sync pull request is marked
  ready, as an item in its own roadmap. `compare.sh`, since deleted, ran
  the two versions.
- Of 2026-12-09's two `Sync` runs, 48392243853 failed at say-hi with
  `invalid character 'u' looking for beginning of value`, after its drift line
  and before any pull request; 48392578929, a minute later, passed. The cause
  was not read.
- Issue 48 closed on 2026-12-08, when a scheduled `Sync` run (47981618513)
  passed, its ruleset comparison included. `scripts/rulesets.sh diff` was not
  rerun since.
- Not done: the targets' own workflows still pin harden-runner v2.22.4 beside
  the shared v2.23.0, in 30 files (say-hi 11, sharerr-rs 6, instadroid 6,
  python-constricter 5, homebrew-tap 2; the local checkouts, 2026-12-13). It
  is what the 2026-11-29 bump left ([CHANGELOG](CHANGELOG.md)).
- Item 10 is closed, without the proof 10a asked for: no runner on
  the experiment appeared in 16 `Sync` runs and 215 `CodeQL (actions)` jobs
  since 2026-11-12, so the `dns-experiment` step and its lint exemption are
  gone and the five `audit` jobs are back on `block`
  ([CHANGELOG](CHANGELOG.md)). Of the restored allow lists, `checks.yml`'s
  two ran green on pull request 55's push (49157808214);
  `release-note.yml`'s, `bump-tools.yml`'s and `pages.yml`'s were not read.
- Item 11 is answered: a skipped `CodeQL (rust)` holds the merge. sharerr-rs
  pull request 188, the test, is closed unmerged and its branch gone.
- Verified on 2026-12-13, on the tree that became pull request 55:
  `tests/run.sh` (21 suites
  pass); `tests/coverage.sh` at 100% of every script and of the Python (634
  statements, 234 branches); `scripts/canary.sh`, where say-hi's seven suites
  pass (288 cases) on its `main` with `files/` written in, the one target
  with a canary; and `scripts/check.sh`, every check but `pins`, which fails
  on this machine's yq 4.54.1, typos 1.53.0 and unversioned gitleaks build.
  Not run: the targets' own checks.
- Open questions: items 15 and 22 bind outside contributors' agents, which is
  the owner's call, as is item 11's choice between keeping the run and
  finding another way.

## Order of work

Ranked by value for size. Items are numbered through the file; a letter marks
one step of an item. S, M and L are sizes.

- The changes of 2026-12-15 to `main`, in this order, so that one round of
  sync pull requests carries them and the bumps into each target's `dev`:
  this change onto `dev`, pull request 56 into `dev` once its base is changed
  there, then `dev` into `main` (S, the owner's).
- Item 2, `block` for the remaining Linux `audit` jobs (M), once the restored
  allow lists have run green.
- Item 11, the owner's choice (S).

On hold: items 4 and 6 (an actionlint release), 7 (jactionlint's release
history), 12 (shfmt's `ignore` on a single file), and 15 and 22 (the owner's
decision). Later: items 8 and 13.

## Now

### Fixes in this repository

#### 2. `block` for the remaining Linux `audit` jobs (_batch_, M)

- **What:** the macOS and Windows jobs moved to `block` on 2026-11-16
  ([CHANGELOG](CHANGELOG.md)). Most `audit` jobs left are Linux jobs that
  never had an allow list: in the targets' own workflows, sharerr-rs 16
  (`ci.yml` 9, `integration.yml` 3, `docker.yml` 2, `prepare.yml`,
  `coverage.yml`), instadroid 13 (`ci.yml` 7, `publish.yml` 3, `coverage.yml`
  2, `new-builds.yml`), homebrew-tap 3 (`ci.yml` 2, `drift.yml`) and say-hi's
  `ci.yml` 1; in `files/`, `advisories.yml` and `image-scan.yml`'s published-image
  job. Counted 2026-11-16.
- **No longer blocked:** the DNS experiment's workaround is gone
  ([CHANGELOG](CHANGELOG.md), 2026-12-13), and the five jobs it had moved to
  `audit` are back on `block`.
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

### Known issues

#### 11. Sync pull requests still run sharerr-rs's `CodeQL (rust)` (S)

- **What:** 135 of its 682 runner minutes in the week measured, and 34% of its
  minutes were `ci-sync`'s. Its other Rust jobs and both Docker builds now skip
  a pull request that touches only shared CI files. This one is the shared
  `codeql.yml`, and code scanning is in that repository's ruleset.
- **Still runs:** 7m40s on sync pull request 153 (2026-11-02) and 5m34s on 180
  (2026-11-29), where every other Rust and Docker job skipped.
- **Answered (2026-12-13):** a skipped `CodeQL (rust)` holds the merge. With
  the job skipped and every required check green, sharerr-rs pull request 188
  stayed blocked on code scanning, its `/language:rust` configuration "not
  found" ([CHANGELOG](CHANGELOG.md)). So an `if:` on the job is no fix.
- **Left:** the owner's call between keeping the run, about six minutes a sync
  pull request, and finding a way to give code scanning a `/language:rust`
  result without the analysis, which is not evaluated.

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
  2026-04-19, so a fix may not come; 1.7.12 was still the newest and #711
  open on 2026-12-13. jactionlint accepts it but is not taken for now (item 7). Not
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
  within three weeks with a major bump four days in, has kept shipping minors
  since (v2.6.0 on 2026-11-12, v2.7.0 on 2026-11-28, v2.7.1 on 2026-12-05),
  and has one maintainer. Revisit once it has a settled release history, or
  drop it if actionlint accepts `$/` first.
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
  - A `tools.txt` row: its archives follow actionlint's naming
    (`jactionlint_%v_linux_amd64.tar.gz`) with a checksums file and a
    Sigstore bundle.
  - sharerr-rs's required check `workflow lint (zizmor + actionlint)` is
    renamed in its ruleset by hand if the job name changes.
- **Not evaluated:** it claims a rule for every zizmor 1.30.1 audit (zizmor is
  pinned at 1.31.1 since), which could later replace zizmor as well.

### Known issues, on hold

#### 12. shfmt and `brew style` disagree on homebrew-tap's shell layout (S)

- **What:** homebrew-tap's `brew style` runs Homebrew's shfmt wrapper over
  every `*.sh` in the tap, which wants `then` and `do` on their own line and
  `case` items indented. Plain shfmt with the shared `.editorconfig` (an
  editor's format-on-save, a format-on-write hook) rewrites both back, so
  `docs/tapes/fixtures.sh` fails `brew style` after any such save. No
  EditorConfig key gives Homebrew's `do` placement.
- **Done:** a `shared:if repo=homebrew-tap` block in `files/.editorconfig`,
  merged in homebrew-tap, sets `ignore = true` for `[docs/tapes/*.sh]`, so
  `shfmt -l` over its tree skips `fixtures.sh` and `brew style` alone owns that
  layout.
- **Left:** shfmt 3.14.1, the pin, honors `ignore` only when it walks a
  directory (`shfmt -d <file>` still reformats it), so whatever formats one
  file on save must also skip a file `shfmt -f <dir>` leaves out. Until it
  does, apply `brew style --fix`'s diff by hand and do not reformat
  afterwards. 3.15.0 (2026-12-01) is not pinned yet, and was not tried on a
  single file.

### Safeguards to share, on hold

Files and ruleset changes that keep an agent's or a contributor's work safe,
written for these repositories rather than found by the census. Each is a kind
of file any repository may carry, so it may start with a single target
([README](../README.md), "Layout"). Every target is public, so none of these
files names a person, a machine, a path outside the repository or another
repository. Items 14 and 16 to 21 are in the [CHANGELOG](CHANGELOG.md).

Both wait on the owner's decision: committed agent settings and conduct bind
every contributor's agent, not only the owner's.

#### 15. A shared `.claude/settings.json` (_batch_, M)

- **What:** say-hi, sharerr-rs, instadroid and python-constricter track one,
  with no `attribution`, `plansDirectory`, deny list or hooks; homebrew-tap has
  none. A shared baseline would set `plansDirectory` to `docs/plans`, turn
  `attribution` off (no co-author trailer or session link in commits and pull
  requests), add item 14's hook, and deny the publishing commands: `git push`,
  `git commit`, `gh pr`, `gh issue` and `gh release` writes, `gh secret`,
  `gh variable` and `gh workflow run`.
- **Decide first:** committed settings bind every contributor's agent, not
  only the owner's. Attribution off and the publishing denies would apply to
  an outside contributor's Claude Code session in these repositories.
- **How:** a template, with each target's own allows in its
  `shared:if repo=<name>` block. The "leave: project settings" row in the
  table under Later changes with it.

#### 22. `AGENTS.md`, a conduct file for coding agents (_batch_, M)

- **What:** Codex, Copilot and Cursor read a root `AGENTS.md` natively, and
  Claude Code reads it through `@AGENTS.md` as the first line of `CLAUDE.md`. A
  short shared one would hold the conduct every target shares: no AI
  attribution; no secret, identifier or personal data in a file or reply; a
  step not run is reported as not run; push, tag, release or comment only on
  the developer's word; stop the services a step started. Each target's
  `CLAUDE.md` then drops what the file repeats.
- **Decide first:** this is the most visible file here. It states the owner's
  agent policy to every visitor and binds outside contributors' agents, as
  item 15 does.

## Later

### Integrations and replacements, later

#### 8. A shared push ruleset

Rulesets of type `push` apply to every branch and can refuse paths
(`*.key`, `*.pem`, `.env`, `secrets/`) and files over a size. One
`rulesets/push.json` rendered and diffed like the other three would make the
`.gitignore` secret patterns a server-side rule. Low value for one
maintainer whose `gitleaks` check runs on every push; worth it only if a
target gains contributors.

### More files into `files/`

From `scripts/near_census.py --normalize` over the sibling checkouts. The
template engine's `shared:if repo=<name>` blocks already carry per-target
rows in `dependabot.yml` and `tools.txt`, so a file that is mostly common
with a per-repository tail is a template, not a per-repository file.

| Path                    | Held by                     | Alike                         | Call                                   |
| ----------------------- | --------------------------- | ----------------------------- | -------------------------------------- |
| `.prettierignore`       | 4 repos, 6 to 8 lines       | differ by build dirs          | leave                                  |
| `.typos.toml`           | 4 repos, 14 to 50 lines     | a common head, per-repo words | leave                                  |
| `.hadolint.yaml`        | say-hi, sharerr-rs (34, 29) | instadroid's is 3 lines       | leave                                  |
| `.tool-versions`        | 3 repos, 2 to 4 lines       | different tools               | leave                                  |
| `docs/GOVERNANCE.md`    | 3 repos, 51 to 82 lines     | ratio 0.24 to 0.27            | leave, or template its policy sections |
| `.claude/settings.json` | 4 repos                     | differ                        | leave: project settings                |

### To consider

Evaluated, not decided: nothing here is on the order of work until it is taken up.

#### 13. `mise.toml` in place of `tools.txt` (_batch_, L)

- **What:** make `mise.toml` and `mise.lock` the one list of pinned CI tools, in
  place of `.github/actions/setup-tool/tools.txt`, its installer, and the
  `setup-tools` action. say-hi's mise pins are a second copy of `tools.txt`
  today, the shared `.config/mise/conf.d/ci-tools.toml`, held to it by
  `scripts/mise_pins.sh`; a single list removes the copy.
- **What mise covers (2026.10.19):** `mise.lock` records versions, checksums and
  download URLs per platform, and `--locked` stops an install calling the GitHub
  or aqua registry APIs for a URL. `mise lock --bump --dry-run --json` lists
  updates without writing, and `minimum_release_age` is the cooldown.
- **What blocks a full swap:** `mandoc` and `checkbashisms` are not in
  mise's registry, and `mandoc` builds from source. Each takes apt, at
  a floating version, or a small kept installer; apt unless the exact version
  matters.
- **Verify first:** `cargo-mutants` and `cargo-semver-checks` are not in the
  registry either and need another backend. `minimum_release_age` skips exact
  versions, so how it combines with `--bump` on exact pins is untested, as is
  `mise lock` on a target.
- **Cost:** every job that needs a tool installs mise, through one more pinned
  action or a download, and each harden-runner allow list gains mise's hosts.
  `check_tool_versions.sh`, `scripts/apply_bumps.sh` and say-hi's `tools_test.sh`
  and `drift_test.sh` are rewritten. Every target using `setup-tools` needs a
  `mise.toml`.
- **How, if taken up:** try say-hi's `quick lint` job first, the cheapest way to
  measure what mise adds to a job's time and find the hosts it needs, then move
  every target as one batch.

## Decisions

- 2026-11-17: a file joins `files/` with a single target when it is a kind of
  file any repository may carry, such as a common config or an agent rule, and
  holds nothing that could only ever apply to one repository.
- Item 2: the jobs listed under its "Stay `audit` by decision" stay `audit`.
- Item 7: jactionlint is not taken for now; revisit once it has a settled
  release history.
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
