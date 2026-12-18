# Roadmap

What this repository and the files it ships could take next, from a reading of
the whole tree, a run of its own checks and drift report, a census of the
checkouts beside it, and the upstream state of each tool and GitHub feature in
play. Each item says what, why, how, and what to verify first. Items marked
_batch_ are shared CI items: they go to every repository as one hand-run batch
([README](../README.md), "Checking this repository"), never to one alone. A
finished item moves to [CHANGELOG.md](CHANGELOG.md).

## Where it stands

- **Verified**, on the tree with item 13's steps 1 to 3: `tests/run.sh` (21
  suites pass, the bash 3.2 case skipped without podman or docker), and
  `scripts/check.sh`, every check, `pins` included, with the lock's tools
  installed by `mise install` and first on `PATH`; that install left
  `files/.config/mise/mise.lock` unchanged. `tests/coverage.sh` at 100% of
  every script and of the Python (634 statements, 234 branches), one run
  before the last fix to `check.sh`'s `pins`.
- **Not run or not done:** `scripts/canary.sh` on the current tree, and the
  new `setup-tools` and `bump-tools.yml` in CI; the
  targets' own checks; `scripts/rulesets.sh diff` since the scheduled `Sync`
  run's ruleset comparison last passed. One `Sync` run failed at say-hi
  with `invalid character 'u' looking for beginning of value`, after its
  drift line and before any pull request, and passed on the rerun; the cause
  was not read.
- **Open questions:** items 15 and 22 bind outside contributors' agents, which
  is the owner's call, as is item 11's choice between keeping the run and
  finding another way.

## Order of work

Ranked by value for size. Items are numbered through the file; a letter marks
one step of an item. S, M and L are sizes.

- Item 2, `block` for the remaining Linux `audit` jobs (M).
- Item 11, the owner's choice (S).
- Item 13, mise in place of `tools.txt` (L).

On hold: items 4 and 6 (an actionlint release), 7 (jactionlint's release
history), 12 (shfmt's `ignore` on a single file), and 15 and 22 (the owner's
decision). Later: item 8.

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
  back on `block`, and each restored allow list has run under it:
  `checks.yml`'s two and `release-note.yml` (in say-hi, sharerr-rs,
  instadroid and python-constricter) green, `pages.yml`'s build green in
  sharerr-rs and instadroid, and `bump-tools.yml`'s `Apply the bumps` through
  every step that reaches the network, failing after them only at the
  unchanged-hash check since relaxed ([CHANGELOG](CHANGELOG.md)). One `pages.yml` deploy failed with GitHub Pages held at
  `syncing_files`, its status calls to `api.github.com` answered throughout.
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
- **Still runs:** 7m40s and 5m34s on two sync pull requests, where every
  other Rust and Docker job skipped.
- **Answered:** a skipped `CodeQL (rust)` holds the merge. With the job
  skipped and every required check green, a test pull request in sharerr-rs
  stayed blocked on code scanning, its `/language:rust` configuration "not
  found" ([CHANGELOG](CHANGELOG.md)). So an `if:` on the job is no fix.
- **Left:** the owner's call between keeping the run, about six minutes a sync
  pull request, and finding a way to give code scanning a `/language:rust`
  result without the analysis, which is not evaluated.

### Replacements

#### 13. `mise.toml` in place of `tools.txt` (_batch_, L)

- **What:** make `mise.toml` and `mise.lock` the one list of pinned CI tools, in
  place of `.github/actions/setup-tool/tools.txt`, its installer, and the
  `setup-tools` action. say-hi's mise pins are a second copy of `tools.txt`
  today, the shared `.config/mise/conf.d/ci-tools.toml`, held to it by
  `scripts/mise_pins.sh`; a single list removes the copy.
- **Why:** a standard tool in place of the installer (`install.sh`, `lib.sh`,
  `resolve.sh`, `install-missing.sh`: 370 lines), `mise_pins.sh` (72) and the
  tool kind of `apply_bumps.sh`, with signature checks the sha256 rows lack and
  a bump that is one command. `check_tool_versions.sh` keeps every section but
  its first.
- **Read (`mise registry` of 2026.12.9, mise's docs of 2026-12-17):** 16 of
  `tools.txt`'s 22 tools are in the registry, `tofu` as `opentofu`.
  `cargo-llvm-cov` and `freeze` are not, but the aqua registry has both
  (`aqua:taiki-e/cargo-llvm-cov`, `aqua:charmbracelet/freeze`).
  `cargo-semver-checks` and `cargo-mutants` are in neither (aqua-registry's
  `pkgs/<owner>/<repo>` is a 404) and take the `github:` backend, which checks
  the asset against GitHub's digest and attestations and records its URL and
  checksum in `mise.lock`. `checkbashisms` fits the `http:` backend, a raw URL
  with `{{ version }}`; `mandoc` alone needs a build.
- **The cooldown:** `mise lock --bump` and `--minimum-release-age` leave an
  exact pin as it is, and `mise upgrade --bump` rewrites one with no age
  filter. The 7-day cooldown `check_tool_versions.sh` applies holds only with
  `"latest"` (or a major) in `mise.toml` and the exact version in `mise.lock`,
  bumped by `mise lock --bump --minimum-release-age 7d`; the pin then lives
  in the lock alone.
- **Tried (mise 2026.12.9, every `tools.txt` tool but `mandoc`, isolated
  data and config dirs):**
  - `mise lock --platform linux-x64` took 4s; every checksum matches
    `tools.txt`'s but `rg`, where the registry picks the gnu asset and
    `tools.txt` the musl one it chose for PCRE2. The gnu build has PCRE2
    too (`--pcre2-version`: 10.45, with JIT). The lock adds a provenance the
    install checks: GitHub attestations for 5 tools, cosign for 3, minisign
    for 1. Ten checksums came from mise's own `mise-versions` service, not
    the release.
  - macos-arm64 locked for all but `cargo-mutants`, which has no such asset
    and is recorded as `unsupported_platforms`.
  - `mise lock --bump --dry-run --json` on exact pins printed `[]`. With
    `"latest"`, `--minimum-release-age 7d` locked nfpm 2.49.1 and yq 4.54.3
    where a bump without it offered 2.49.2 and 4.55.1, so the cooldown
    holds that way. `mise outdated --bump` applies none and offers both.
  - `mise install --locked` reached only `github.com` release URLs and
    `salsa.debian.org`, with no `api.github.com` call; `mise lock` also
    calls `api.github.com` and `mise-versions`. Redirect hosts are not in
    mise's debug log.
  - A lock of every tool serves a target requesting a subset
    (`mise lock --check` passes, `mise install --locked <tools>` installs
    them), but a plain
    `mise install` there rewrites `.config/mise/mise.lock` down to the
    target's tools, with or without lockfile settings in the fragment. Cut
    down offline (`MISE_OFFLINE=1 mise lock`), the full lock gives the same
    bytes as that rewrite. Lockfile settings in the fragment reach a target's
    own `mise.toml`.
  - On a cold runner, `MISE_OFFLINE=1 mise lock` failed on `cargo-mutants`,
    which has no macos-arm64 build: mise asked `mise-versions.jdx.dev` for
    the missing platform. `os = ["linux"]` on the tool makes the lock skip
    that platform, and the check then passes with an empty mise cache.
  - `checkbashisms` resolves on the `http:` backend from salsa's tags API,
    reversed (mise takes the list's last entry as the newest), with each
    tag's date for the cooldown: 2.26.18, at `tools.txt`'s checksum.
- **Cost:** every job that needs a tool installs mise, through one more pinned
  action or a download, and each harden-runner allow list gains mise's hosts.
  `check_tool_versions.sh`, `scripts/apply_bumps.sh` and say-hi's `tools_test.sh`
  and `drift_test.sh` are rewritten. Every target using `setup-tools` gets a
  `mise.toml` and a `mise.lock`. `mandoc` stays outside mise, on apt or a
  small kept installer.
- **How:**
  - **a.** Done in say-hi: `quick lint` on a pinned mise 2026.12.9 download
    (sha256-checked) and one `actions/cache` entry, `mise install --locked`,
    `mise bin-paths` onto `PATH`. Cold: install step 3s, cache save 3s, job
    38s, against 23 to 36s on `setup-tools` warm. Under `block`, quick lint's
    existing allow list (`github.com`, `api.github.com`, `codeload`,
    `results-receiver`, `release-assets`, `objects.githubusercontent.com`)
    blocked nothing, so mise needs no host beyond it. Warm: install step 0s,
    cache restore 1s, save 1s, job 31s.
  - **b.** ci-shared: one lock of every tool, each tool's entry inside the
    fragment's `shared:if` markers, so each target renders its own;
    `scripts/mise_lock.sh` writes, bumps and checks it.
  - **c.** every target moves as one batch, say-hi first. Their own
    workflows that name `tools.txt` or `setup-tool/`: say-hi `ci.yml`,
    `coverage.yml`, `release.yml`; sharerr-rs `ci.yml` (`tofu` becomes
    `opentofu`), `coverage.yml`, `docker.yml`; instadroid `ci.yml`,
    `publish.yml`; python-constricter `ci.yml`, `security.yml`. say-hi's
    `drift` and `tools` suites, which its canary runs, read `tools.txt`, and
    its `quick lint` trial files under `.github/mise/quick-lint/` go.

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
  within three weeks with a major bump four days in, has kept shipping minors
  since (v2.6.0 on 2026-11-12, v2.7.0 on 2026-11-28, v2.7.1 on 2026-12-05,
  v2.7.2 on 2026-12-13), and has one maintainer. mise 2026.12.9's registry
  marks `actionlint` deprecated in its favour. Revisit once it has a settled release history, or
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
  pinned at 1.33.1 since), which could later replace zizmor as well.

### Known issues, on hold

#### 12. shfmt and `brew style` disagree on homebrew-tap's shell layout (S)

- **What:** homebrew-tap's `brew style` runs Homebrew's shfmt wrapper over
  every `*.sh` in the tap, which wants `then` and `do` on their own line and
  `case` items indented. Plain shfmt with the shared `.editorconfig` (an
  editor's format-on-save, a format-on-write hook) rewrites both back, so
  `docs/tapes/fixtures.sh` fails `brew style` after any such save. shfmt
  3.15.0 adds `block_next_line` (`{`, `then` and `do` on their own lines),
  which with `switch_case_indent` gives Homebrew's layout outright.
- **Done:** a `shared:if repo=homebrew-tap` block in `files/.editorconfig`,
  merged in homebrew-tap, sets `ignore = true` for `[docs/tapes/*.sh]`, so
  `shfmt -l` over its tree skips `fixtures.sh` and `brew style` alone owns that
  layout.
- **Tried (shfmt 3.15.0, `shfmt -d` over two copies of `fixtures.sh`):** the
  copy under `ignore = true` still gets the full diff, as on 3.14.1, so
  `ignore` still holds only when shfmt walks a directory. The copy under
  `block_next_line = true` and `switch_case_indent = true` gets none.
- **Left:** in `files/.editorconfig`'s homebrew-tap block, replace
  `ignore = true` with those two keys and its comment with why, so any
  shfmt 3.15.0 or later formats `docs/tapes/*.sh` as `brew style` does. An
  older shfmt on save still rewrites it. Only `fixtures.sh` was tried, which
  has no `if`, so `then` is unchecked.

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

## Decisions

- A file joins `files/` with a single target when it is a kind of
  file any repository may carry, such as a common config or an agent rule, and
  holds nothing that could only ever apply to one repository.
- Item 2: the jobs listed under its "Stay `audit` by decision" stay `audit`.
- Item 7: jactionlint is not taken for now; revisit once it has a settled
  release history.
- Item 13: mise replaces `tools.txt` and its scripts; a standard system is
  preferred over custom code. ci-shared generates each target's `mise.lock`
  for now; other ways to generate it are open.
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
