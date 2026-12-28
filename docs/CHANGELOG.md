# Changelog

What changed in this repository and the files it ships, newest first. A
[roadmap](ROADMAP.md) item moves here when it is done, with what it left in
force; nothing checks this file.

## 2026-12-28

### The tool bump builds the Go helpers again

- `bump-tools.yml`'s `block` list lacked `proxy.golang.org`, so
  `scripts/go/template` did not build and the bump run failed.
- `scripts/own_files.sh` then emptied `.github/workflows/codeql.yml`: it
  truncated each copy before rendering it. A copy is now written only once its
  render succeeds.

## 2026-12-27

### The shared Linux jobs run under `block`

- Roadmap item 2's shared part: `advisories.yml`'s job and `image-scan.yml`'s
  published-image and `pins` jobs set `egress-policy: block` with an allow
  list, from `scripts/egress_baseline.sh` over each workflow's last 10
  successful runs in sharerr-rs and instadroid. Each list holds every host a
  step reached, the cache service, and the release hosts setup-tools
  downloads from on a cache miss; the runner's own `Post Complete job` hosts
  are left off, as in the other lists. `advisories.yml` adds the crates
  index for Rust and PyPI for Python; `pins` adds
  `docker-images-prod.s3.dualstack.us-east-1.amazonaws.com`, where Docker Hub
  served some layers, and `lscr.io` for sharerr-rs.
- `pins` was on `block` in say-hi alone, by a `pins_egress` template value;
  with every target on `block` the value is gone and the list is shared.
- The targets' own Linux jobs follow, from the same baselines: sharerr-rs
  15, instadroid 13, homebrew-tap 3 and say-hi's arm64 job, each list
  commented with what reaches each host. Two jobs block with no host
  allowed, since they reach none. sharerr-rs's `integration.yml` tiers stay
  `audit`: their torrent clients reach DHT peers at any address and port.
  sharerr-rs's jobs that run on `RUNNER_LABEL` block on hosted runners and
  only log on the self-hosted box, which has no agent.

### say-hi's prettier plugin is type-checked

- Roadmap item 27: say-hi's `.github/prettier-plugin-docs.mjs` carries JSDoc
  types, and its lint group's tools suite runs `tsc -p .github/typecheck`
  over it, with typescript and `@types/node` pinned in say-hi's own
  `.github/typecheck/package.json` and its lock; the npm entry of
  `files/.github/dependabot.yml` names `/.github/typecheck` in say-hi's
  block. The check passes in say-hi's CI. A control, a copy of the plugin
  with `anchor()`'s `text` declared a number, run under the check's own
  settings, fails with TS2339 on that copy, and the check passes on the
  plugin itself (`tests/scratch/typecheck_control.sh`, since deleted).

### A real `.claude` folder of agents, hooks or skills is not ignored

- Roadmap item 37: the shared `.gitignore` adds `!/.claude/<name>/` for
  `agents`, `commands`, `hooks`, `output-styles`, `skills` and `workflows`,
  as it does for `/.vscode`. The sandbox's placeholder there, a device and
  not a folder, matches the ignore line alone and stays ignored; a real
  folder's files show as untracked, so a shared hook needs no `git add -f`.
  `git check-ignore -v` over the mounted devices names their ignore lines,
  and with `--no-index` over a file in each folder names none, while
  `/.claude/routines`, with no such line, still ignores one; `git status`
  shows no device. `routines` gets none: whether Claude Code keeps it as a
  folder was not read.

### Tabs for a Makefile

- Roadmap item 38: the shared `.editorconfig` sets `indent_style = tab` for
  `Makefile` and `*.mk`, whose recipe lines make reads by their leading tab.
  No target holds one yet.

### Image build times in the other targets

- Roadmap item 34, measured from the `build-push-action` step's duration in
  the targets' latest runs, so no timing line was added: sharerr-rs's
  `docker.yml` builds `sharerr` in 175 seconds on a pull request and 243 on
  a tag, and `lighthouse` in 167 on a tag; instadroid's `ci.yml` builds its
  image in 21 to 39 seconds and `publish.yml` in 40. Every build that runs on
  a pull request already reads and writes a `type=gha` layer cache;
  `publish.yml`, which has none, runs on a tag alone. homebrew-tap's image
  builds are in `docs/tapes/fixtures.sh`, a local script no workflow runs.
  No build gains a cache from this.

### say-hi's Go passes the shared lint config

- Roadmap item 35's step b is finished: say-hi's lint group runs
  golangci-lint 2.16.0 with the shared `.golangci.yml` over `tests/go` with
  no finding, in its CI, and `Canary` passes with the config written into
  say-hi.

### gitleaks allow entries pass their pinned value alone

- Each `[[allowlists]]` entry in the shared `.gitleaks.toml` names its rule,
  `targetRules = ["generic-api-key"]`: this repository's plan-scan fixture
  token and sharerr-rs's WireGuard and preview keys. Under gitleaks 8.30.1 an
  entry with `paths` and `regexes` under `condition = "AND"` and no
  `targetRules` passed every finding in a file its path matched, not the
  pinned value alone, which the header claimed. `generic-api-key` is the
  rule gitleaks' default set reports for each of the four values, from a
  scan of each file with the defaults alone. The header now says why.

## 2026-12-26

### The pull request template asks why agent settings changed

- The shared `pull_request_template.md` gains a line under its AI
  disclosure for a pull request that changes `.claude/settings.json`,
  with the reason to fill in. A contributor may edit that file on their own
  machine for an agent of their own; a pull request that carries the edit
  with no explanation is closed ([ROADMAP](ROADMAP.md), Decisions).

### CodeQL scans the Go here

- Roadmap item 35's step a: this repository's `codeql.yml` is the shared one
  rendered with `language=go`, so a `CodeQL (go)` job runs beside
  `CodeQL (actions)`, and `rulesets/self.toml` lists it among the required
  checks.
- The shared `codeql.yml` sets `build-mode: autobuild` for `go` and `none`
  for every other language: CodeQL 2.27.6, which the pinned action bundles,
  lists `autobuild` and `manual` alone for Go (its
  `go/codeql-extractor.yml`). The job runs under `audit`, as every language
  job does.
- say-hi's `codeql.yml` takes `language=go` too, for the module in its
  `tests/go`.

### The Go lint setup is shared

- Roadmap item 35's step b: `files/.golangci.yml` is this repository's
  golangci-lint config as a template, with the module's path as `go_module`
  and, in blocks, each repository's dependencies and this one's own
  settings. say-hi receives it for the module in its `tests/go`, and
  `.golangci.yml` here is its rendering, which `scripts/own_files.sh` writes.
- `golangci-lint` is in say-hi's block of the mise list and its lock, and
  `.editorconfig`'s Go section reaches every target, as its Python and Rust
  sections do.
- What differs here: two comments in `.golangci.yml`. golangci-lint over
  `scripts/` reports no issue with it.

### homebrew-tap's tapes take Homebrew's layout from shfmt's own keys

- Roadmap item 12: the homebrew-tap block of `files/.editorconfig` sets
  `block_next_line` and `switch_case_indent` for `docs/tapes/*.sh` in place
  of `ignore = true`, so shfmt 3.15.0 and later writes the layout
  `brew style` wants, on a format-on-save of one file too. An older shfmt
  still rewrites it.
- Tried with shfmt 3.15.0 on a copy of homebrew-tap's
  `docs/tapes/fixtures.sh` under the rendered section: `shfmt -d` prints
  nothing, where plain `shfmt -i 2 -d` would change 21 lines. `brew style`
  was not run on it.

### Dependabot ignores for say-hi's two new floor images

- Roadmap item 28: the say-hi block of `files/.github/dependabot.yml` holds
  `rockylinux/rockylinux` (semver-major) and `opensuse/leap` (semver-major
  and minor) under the docker entry's `ignore:`, the `ubuntu` row's comment
  names 22.04, and the header comment names `packaging/mkrepo.sh` as the one
  place an image runs outside a Dockerfile.
- say-hi's floor list in `check_tool_versions.local.sh` names
  `rockylinux/rockylinux:8` and `opensuse/leap:16.0`. Until the rows sync,
  its report says no ignore holds either floor.

### The sync runs weekly

- `sync.yml`'s weekly run opens or updates the sync pull requests, and no
  push to `main` starts a sync: a week's changes to `files/` and `repos/`
  reach each target as one pull request, where each push opened or updated
  one, about ten per target a month. A dispatch still syncs sooner.
- A push that changes `rulesets/` still compares them with the live rulesets
  the same day, and writes nothing.
- The weekly drift check follows the sync, so it fails for a target the sync
  could not write to. A target edited by hand, or whose pull request was
  closed unmerged, gets a pull request from the weekly sync, where the drift
  check named it before.

### `sync_remote.sh` is a Go program

- Roadmap item 35's seventh step: `scripts/go.sh sync-remote [--dry-run |
--drift] [NAME...]` in place of `scripts/sync_remote.sh`, which `sync.yml`
  runs for the drift check and the sync. It renders each path in-process
  through `internal/render`, which `template` now reads too, checks each
  target through `internal/protect`, which `protection` now reads too, and
  writes through `internal/gh`'s `Send`: the same `-X`, `-f`, `-F` and
  `--input -` calls `gh api` made, once each.
- It hashes each blob and the signed commit itself, as git's object ids,
  and still signs with `ssh-keygen -Y sign`; the key leaves the environment
  for a file of its own before gh runs, as before.
- Run against the bash over thirteen of the suite's scenarios, it made the
  same calls in the same order and wrote the same job summary, but where the
  fake GitHub's commit check was empty: its commit handler hashed with `git
hash-object`, which refuses the fixture's tree id `tree2`, so the id it
  answered and the one bash expected were both empty and compared equal. The
  fake now hashes `--literally`, and the program's check of the stored
  commit holds.
- What differs: a failed call names its endpoint before gh's reason; a
  failed blob names its path, not a temporary file; a read GitHub answered
  with a 5xx is tried twice more; and a template that cannot render, or a
  job summary that cannot be opened or written, fails as the rest do.

### `check_protection.sh` is a Go program

- Roadmap item 35's sixth step: `scripts/go.sh protection [NAME...]` in place
  of `scripts/check_protection.sh`, run by `sync.yml` and by
  `sync_remote.sh` before it writes to a target. `internal/repos` holds what
  it and `rulesets` share: the repositories covered, a choice of them by
  name, and a target's token. `lib.sh` loses `ci_load_self` and `ci_covered`,
  which only the two used.
- Run against the bash over the suite's thirteen scenarios, both printed the
  same lines and statuses but where an API call or a response failed: bash
  put gh's or jq's own message before the reason, the program puts gh's
  after it.
- What differs: a response that is not JSON fails as "cannot read its
  rules", not "unexpected rules response"; and the check no longer re-reads
  each repository's slug and branch once `repos/` is read, which bash did
  because it parsed the config program's printed rows. `internal/repos`
  checks both as it reads them, in the same process, and the suite's invalid
  config cases still fail closed.

### `rulesets.sh` is a Go program

- Roadmap item 35's fifth step: `scripts/go.sh rulesets render` and
  `scripts/go.sh rulesets diff` in place of `scripts/rulesets.sh`, and
  `sync.yml`'s ruleset comparison runs it. `internal/gh`'s `Client` runs `gh`
  with a target's own token, as `ci_as_target` did; `lib.sh` loses
  `ci_ruleset_values` and `ci_immutable_releases`, which only it used.
- Run against the bash, both printed the same bytes for every target's and
  this repository's main, dev and stable rulesets, and the same diff, `diff
-u`'s own, in five of the suite's drift scenarios.
- What differs: a ruleset or a list it cannot read names gh's reason after
  its line; a ruleset it cannot render counts as one difference and the
  target's others are still compared, where bash stopped the target; and a
  key `rulesets/main.json` holds that the rendering does not know fails it,
  where jq carried it through.

### A template's blocks must close, and its values cannot glob

- `template render` refuses a `shared:endif` with no block open, naming its
  file and line, as it refuses a stray `shared:else`; the awk passed it, and
  the blocks opened after it then dropped nothing. A block the file never
  closes fails too, named at the innermost one's opening line, where the
  awk dropped or kept the rest of the file by it.
- A template value may no longer hold `*`, `?` or `[`: the scripts split a
  row's pairs unquoted (`ci_render "$path" $vars`), where those match files
  in the working directory. `%`, `&` and `\` stay refused.
- No file in `files/` and no value in `repos/` breaks either rule: every
  target's rendering and `scripts/go.sh config` still pass.

### `near_census.py` is a Go program

- Roadmap item 35's fourth step: `scripts/go.sh near-census` in place of
  `scripts/near_census.py`, the last Python in `scripts/`. Its scores come
  from a port of `difflib.SequenceMatcher`'s matching with no junk and
  autojunk off, and its lines split as Python's `str.splitlines` and
  `bytes.splitlines` split them.
- Run against the Python over the sibling checkouts, both printed the same
  report byte for byte with no options, `--normalize`, `--all --min 1` and
  `--normalize --all`: 116 to 143 scored copies each.
- What differs: a `--min` without a count, a checkout git cannot list, a copy
  it cannot read and a tree without `repos/` each fail with their reason and
  no report, where Python raised; `repos/` is read even when REPO names make
  its list needless.

### The API measurements are Go programs

- Roadmap item 35's third step: `scripts/go.sh job-durations` and
  `scripts/go.sh retried-timeouts` in place of `job_durations.py` and
  `retried_timeouts.py`, on `scripts/go/internal/gh` in place of `gh_api.py`:
  the same calls through `gh api`, the same two tries more after a 5xx, the
  same pages. `scripts/go/internal/cli` holds their flags, which may sit among
  the repositories as argparse's could, and their output, which goes on past a
  write that failed and exits 1 for it.
- Run against the Python on the suites' fixtures, both printed the same rows
  and tables and wrote the same log lines byte for byte: json.dumps's
  spelling, non-ASCII escaped, minutes rounded from their exact value, so a
  3-second job is 0.1. Over this checkout's 139-entry log both printed the
  same totals.
- What differs in `retried-timeouts`: the log is made `0600` and its folder
  `0750`, where Python left them to the umask; the folder is made as each
  repository's entries are appended, not before the scan; a log it cannot read or a line it
  cannot parse stops the scan with the path and line, where Python raised;
  `--since` takes `YYYY-MM-DD`, `YYYY-MM-DDTHH:MM[:SS]` or RFC 3339, fewer
  forms than `fromisoformat`; and stdout and stderr lines come out in the
  order they happen, where Python's buffered stdout printed after.
- `.golangci.yml` has wrapcheck pass errors from the module's own packages,
  which already name what failed.

### The template markers are read in Go

- Roadmap item 35's second step: `scripts/go/template` does what the awk and
  jq in `lib.sh`'s `ci_rows`, `ci_is_template` and `ci_render` and
  `mise_lock.sh`'s `annotate` and `strip` did. The bash functions keep their
  names and arguments and call it. For this tree, its rows, all 230
  renderings and `is-template` over the 57 files of `files/` were byte for
  byte the old functions'.
- `scripts/go/internal/repos` holds what `config` read `repos/` with, so
  `template rows` reads the same entries.
- `lib.sh` builds `template` once when it is sourced and runs the binary
  straight after: each `scripts/go.sh` call checks the build, about 19 ms,
  and a sync renders every path each target receives.
- What differs: a rendering that fails prints nothing, where the awk had
  printed the lines before the fault, and a `KEY=VALUE` pair without `=` is
  refused.
- `tests/template_test.sh` holds the program's commands and every failure.

### `config.py` is a Go program

- Roadmap item 35's first step: `scripts/go/config` validates `repos/` and
  prints it as JSON in place of `scripts/config.py`. Both printed the same
  JSON for this tree, keys sorted, with and without `--self`, and
  `tests/config_test.sh` holds the program to the messages it held the Python
  to.
- What differs: the tree is `$CI_SHARED_DIR` alone, with no ROOT argument; a
  refused status check is shown as JSON; an integer key no longer takes `true`
  or `false`; a template value may hold no control character; unknown keys are
  reported sorted; and a template's values print sorted by key, not in the
  file's order, which reorders them in `USAGE.md`.
- `scripts/go.sh NAME` builds `scripts/go/NAME` into `local/bin` and runs it
  for its own exit status, which `go run` turns into 1. `GOTOOLCHAIN=local`
  keeps go from fetching another toolchain, so CI builds with the runner
  image's Go.
- One module besides the standard library, `github.com/BurntSushi/toml`, held
  to `go.sum`'s hash. The jobs that build under `block` allow
  `proxy.golang.org` for it.
- `scripts/check.sh` runs golangci-lint, pinned by the mise lock in a
  `repo=ci-shared` block no target receives, with every linter on but those
  `.golangci.yml` gives a reason for. `tests/coverage.sh` builds the programs
  with `-cover` and fails on any block no suite ran.

## 2026-12-25

### mise in place of `tools.txt` (_batch_)

- Roadmap item 13's three steps are in every target: the pinned CI tools
  have one list, `files/.config/mise/conf.d/ci-tools.toml`, every tool at
  `"latest"`, and one lock, `files/.config/mise/mise.lock` (21 tools,
  `linux-x64` and `macos-arm64`). Each tool's entry in both sits inside its
  `shared:if` markers, so a target renders the list and the lock of its own
  tools. `scripts/mise_lock.sh` writes the lock, bumps it and checks it.
- `setup-tools` keeps its `tools:` input. It installs a pinned mise
  (2026.12.9, sha256-checked) and the named tools with
  `mise install --locked`, in one `actions/cache` entry, and puts
  `mise bin-paths` on `PATH`. A name mise does not manage (`mandoc`) goes to
  the `apt` helper. `tofu` is asked for as `opentofu`. mise's own version is
  a hand bump, with its sha256.
- Gone: `tools.txt`, `setup-tool/`, `setup-tools/resolve.sh` and
  `install-missing.sh`, `scripts/mise_pins.sh`, the tool kind of
  `scripts/apply_bumps.sh`, the first section of `check_tool_versions.sh`,
  and say-hi's `quick lint` trial files.
- The pin lives in the lock alone: `mise lock --bump` leaves an exact pin in
  the list as it is, and `mise upgrade --bump` rewrites one with no age
  filter, so the 7-day cooldown holds only with `"latest"` in the list and
  `mise lock --bump --minimum-release-age 7d`.
- Each target needs a lock of its own tools: a plain `mise install` rewrites
  a lock of every tool down to the tools the checkout lists, which would
  dirty a synced file. `MISE_OFFLINE=1 mise lock` cuts the full lock down to
  the same bytes, which is what `scripts/mise_lock.sh --check` compares each
  rendering with. The list carries no lockfile settings, which would reach a
  target's own `mise.toml`.
- `cargo-mutants` has no macos-arm64 build and is `os = ["linux"]` in the
  list; without it an offline lock asks `mise-versions.jdx.dev` for the
  missing platform. `rg` is the gnu asset where `tools.txt` took the musl
  one; it has PCRE2 too. `checkbashisms` is on the `http:` backend, its
  versions from salsa's tags API, reversed.
- The lock records a provenance the install checks: GitHub attestations for
  5 tools, cosign for 3, minisign for 1. Ten checksums came from mise's
  `mise-versions` service, not the release.
- Hosts: `mise install --locked` reaches `github.com`'s release URLs and
  `salsa.debian.org`, nothing `setup-tools` did not already need, so no
  installing job's allow list changed. `mise lock` also calls `api.github.com`,
  `mise-versions.jdx.dev` and, for a release signed with cosign,
  `tuf-repo-cdn.sigstore.dev`.
- Seen: the sync pull requests of 2026-12-18 merged in all five targets, and
  each has reached that target's `main`; no target's `dev` names `tools.txt`
  or `setup-tool/` outside its own records; `CI` on this repository's `main`
  passed `Checks`, `Coverage` and `Canary` on the push that carried it.
- Left (roadmap item 13): `bump-tools.yml`'s first scheduled run with a tool
  to move (2026-12-21) left the lock unbumped. nfpm 2.49.2 failed its
  lock-time provenance check, in the second harden-runner logged
  `domain not allowed: tuf-repo-cdn.sigstore.dev`. The job's allow list now
  has that host; no run has shown the bump pass with it.

### say-hi's image scan allows trivy's second database source

- Roadmap item 26 is closed: say-hi's block of
  `files/.github/workflows/image-scan.yml` allows `ghcr.io` and
  `pkg-containers.githubusercontent.com`, beside `mirror.gcr.io`. The
  `pinned images` job runs under `block` in say-hi alone; the other targets
  run it under `audit`.
- What it was: say-hi's scheduled scan of 2026-12-23 failed with
  `scan_pinned_images.sh`'s exit 3, "could not download the trivy
  vulnerability database". `mirror.gcr.io` answered `BLOB_UNKNOWN` for the
  database's layer, trivy fell back to `ghcr.io/aquasecurity/trivy-db`, and
  harden-runner refused the host that serves its layer,
  `pkg-containers.githubusercontent.com`.
- `ghcr.io` was not on the list, yet trivy's call to it went through:
  harden-runner resolved the host at its own start and logged the call with
  nothing dropped. It is listed so the fallback does not lean on that.
- Not seen: a run that takes the fallback with the new list. A run with a
  healthy mirror never does.

### Sync pull requests keep running sharerr-rs's `CodeQL (rust)`

- Roadmap item 11 is closed as an accepted cost: the shared `codeql.yml`'s
  language job runs on every sync pull request, about six minutes each in
  sharerr-rs. A skipped job holds the merge while the ruleset requires code
  scanning results (2026-12-13), and no way to give code scanning a
  `/language:rust` result without the analysis was looked for.

### A run stops its processes by PID

- `files/.claude/rules/runs-own-their-ports.md` has a script's cleanup stop
  each process by the PID it recorded, where it said to stop the process
  groups: a signal to a group can reach a process the script did not start.

## 2026-12-18

### `plan-scan --replace` updates a promoted rule

- Roadmap item 25 is closed: `plan-scan --replace NAME...` scans each rule
  draft `local/rules/NAME.md` and moves one that passes over the existing
  `.claude/rules/NAME.md`. A draft that fails stays, and the rule is left as
  it was.
- `--replace` refuses a name with no rule in `.claude/rules/`, and
  `--promote` refuses one that already has a rule. Each error names the other
  option.
- `tests/plan_scan_test.sh` has a case for each.

## 2026-12-16

### A bump whose release file is unchanged lands

- Roadmap item 24 is closed: `scripts/apply_bumps.sh` moves a tool's pin
  alone when the new release's file has the pinned sha256 and the row's url
  names the version (`%v`), so the file was fetched at the new tag. devscripts
  releases with `checkbashisms.pl` unchanged no longer fail `Bump tools` at
  "Fail on a bump left for a hand".
- A url without `%v` still refuses an unchanged hash, the `tools.txt`
  header's red flag: the old file fetched again. The header says both.
- `tests/apply_bumps_test.sh` has a case for each.

### The targets' own harden-runner pins at v2.24.0 (_batch_)

- Roadmap item 23 is closed: every workflow of a target's own pins
  harden-runner `a0aec960f8e7f7f2a0335a089fb53d28a4bedeab` (v2.24.0, the tag's
  commit upstream), as `files/` does, in place of v2.22.4: 30 files, say-hi
  11, sharerr-rs 6, instadroid 6, python-constricter 5, homebrew-tap 2. No
  file in a target names v2.22.4 since.

## 2026-12-15

### `plan-scan` fails closed and narrows its path rules (_batch_)

- A search `rg` could not make (a pattern that does not compile, a file it
  cannot read) ends the scan with exit 2 and the reason, and so does a
  `gitleaks` that fails, writes no report or writes one that is not JSON.
  Each passed before, with at most an error on stderr. A target's lint job
  that runs the scan now fails where either tool does; `gitleaks` missing is
  still a note and a skip.
- A home, temp, mounted volume or tool prefix path is a finding as an
  absolute path, reported from the named folder on. A folder named `root`,
  `home`, `media` or the like inside a relative path (`infra/root/main.tf`)
  is none. A Windows home path counts with single backslashes as with
  doubled.
- `tests/plan_scan_test.sh` has a case for each. The file is byte for byte
  the copy kept elsewhere again.

### Sync pull requests go into each target's `dev`

- Every `repos/<name>.toml` names `dev` as its `sync_branch`, where it named
  `main`. A sync pull request reaches `main` with the target's next pull
  request from `dev`, so `main` holds no change `dev` lacks and nobody merges
  `main` back into `dev`.
- What reads `main` alone (the scheduled workflows, the runs on a push to
  `main`, Scorecard) sees a shared file once that pull request merges, not
  when the sync pull request does.
- In force already: every target's CI and the shared `codeql.yml` run on a
  pull request into `dev`. `scripts/canary.sh` clones a target's `dev`.

### Tool bumps go into this repository's `dev`

- `scripts/bump_pr.sh` opens its pull request into `dev`. `bump-tools.yml`'s
  first job reads `dev`'s pins, and its second writes the commit on `dev`'s
  head from a second checkout, while the script that holds the App's token
  stays `main`'s.
- A bump reaches the targets once `dev` reaches `main`.

### `rerun-timeouts.yml` is out of every target (_batch_)

- Roadmap item 3 is closed: the file is gone from `main` here and in say-hi,
  sharerr-rs, instadroid and python-constricter, and no target's `main` holds
  a workflow with a `dns-experiment` step (each checkout's last fetch,
  2026-12-15).
- Left in say-hi: `test_every_job_starts_with_harden_runner` has dropped its
  pass for that step on its `dev`, not yet on its `main`.

## 2026-12-13

### The DNS-experiment workaround removed (_batch_)

- The `dns-experiment` step is gone from every job that had one, and its
  exemption from `lint_workflows.sh` rule 6, which again asks for
  harden-runner as every job's first step: the shared `codeql.yml`,
  `pages.yml` and `tool-versions.yml`, this repository's `sync.yml` and
  `bump-tools.yml`, sharerr-rs's `docker.yml`, and instadroid's `publish.yml`
  and `prune-images.yml`.
- The five jobs that ran `audit` for the experiment are back on `block`:
  `release-note.yml`, `pages.yml`'s build, and here `checks.yml`'s `Checks`
  and `Coverage` and `bump-tools.yml`'s `Apply the bumps`. Each allow list is
  the one the job held before 2026-10-31, checked against
  `scripts/egress_baseline.sh` over its last 10 green runs (`bump-tools.yml`
  has 2 with data): every host seen is listed but `cafe.github.com`, which
  `gh` reached once in sharerr-rs's pages build. `Coverage` trades kcov's
  hosts for `index.rubygems.org`, which bashcov installs from. `checks.yml`'s
  `Canary` stays `audit`: a target's suites reach hosts it does not list.
- No run proved harden-runner's fix, since no runner on the experiment
  appeared. From 2026-11-12 to 12-13 none of 16 `Sync` runs and none of 215
  `CodeQL (actions)` jobs (every attempt, here and in say-hi, sharerr-rs,
  instadroid and python-constricter) carried the `dns experiment` notice;
  none stayed open to its limit under `block`, and of the 215, 213 passed and
  2 were cancelled. They ran harden-runner v2.22.4 and later, which turns its
  workaround on by default.
  [actions/runner-images#14925](https://github.com/actions/runner-images/issues/14925)
  closed as completed on 2026-11-06.
- What it was: on some westus2 hosted runners GitHub's own DNS resolver
  (`egress-dns-resolver.service`, on `127.0.0.100:53`) hid the answers from
  harden-runner's agent, which then dropped an allowed host's connections and
  the runner's own, so a `block` job failed or stayed open past its last
  step. Of the 10 jobs that hit a limit from 2026-10-24 to 10-31, the 9 whose
  logs remained all ran `block` on westus2. harden-runner v2.22.3
  (2026-10-27) fixed it behind a flag, and v2.22.4 (2026-11-06) turned the
  fix on by default.
- Should it return: `Region: westus2` in the job's set-up log, an active
  `egress-dns-resolver.service`, and in harden-runner's post step every
  `endpoint called` line with an empty `domain:` and `ip address dropped` for
  an allowed host's IP. Such a job stays open until its limit, and nothing
  reruns it.

### `rerun-timeouts.yml` dropped (_batch_)

- Gone from `files/`, `repos/_base.toml`, each target's `[templates]` table,
  `scripts/own_files.sh` and this repository's own workflows. It retried a run
  whose job hit a time limit, where the rule in every target is to fix a slow
  job in code, and what it still retried was the experiment's stuck jobs.
  Whether a rerun it started fired the workflows chained off `CI` was never
  checked, and no longer matters.
- The sync never deletes a file, so say-hi, sharerr-rs, instadroid and
  python-constricter delete their copies by hand, and reach `main` before
  this change does (roadmap item 3).

### A script run from a terminal no longer waits at its exit

- `ci_tmpdir`'s exit trap removes its directory with `rm -rf`. With `rm -r`,
  `scripts/canary.sh` run from a terminal stopped after its last line: `rm`
  asked before each write-protected pack file of the clone it had made, and
  the question went wherever the output was redirected. No suite shows it,
  since a test's stdin is no terminal.

### A skipped `CodeQL (rust)` holds a pull request's merge

- sharerr-rs pull request 188, into `main`, skipped the job by its branch's
  name. With every required check passed or skipped on a signed commit level
  with `main`, the merge stayed blocked, the merge box naming code scanning:
  the `CodeQL` results check was neutral, "1 configuration not found", for
  `/language:rust`, which `main` holds. So the shared `codeql.yml`'s language
  job cannot skip a sync pull request while the ruleset requires code scanning
  results (roadmap item 11). actionlint refuses a constant `if: false`, which
  the test's first commit tried.

## 2026-12-10

### `plan-scan` runs in each target's lint job (_batch_)

- Each target's own lint job installs `rg` (and `gitleaks` where the target
  pins it) through `setup-tools` and runs `.claude/plan-scan` over its
  committed plans and agent rules. `PLAN_SCAN_DIR` names a directory whose
  `allow` file holds `runner`: on a hosted runner the identity check reads the
  login `runner`, and a plan about CI says the word.
- say-hi's `quick lint` and homebrew-tap's `lint` run it as a step of their
  own, sharerr-rs and instadroid as a `plan-scan` check of `scripts/check.sh`,
  which their quick lint jobs call, and python-constricter as a step of its
  `Docs` job, the one job that runs where only `docs/` changed; its
  `tests/ci_local.py` runs the same step with the developer's own lists.
  homebrew-tap and instadroid install `rg` alone, having no pinned `gitleaks`
  binary, so the scan leaves secrets unchecked there.
- Passed on a hosted runner in all five: python-constricter (CI run
  47062382864, 2026-12-03), instadroid (48392899772) and homebrew-tap
  (48393095874) on 2026-12-09, sharerr-rs (48637138067) and say-hi
  (48662819836) on 2026-12-10.

## 2026-12-09

### `plan-scan` lets the repositories of one folder name each other (_batch_)

- Under each of `roots`, a folder two levels down groups one owner's
  repositories, and the scan blocked each one's name in the others' files: as
  a folder name and, where the denylist holds it, as a denylisted name. In a
  file of a repository three levels down it now skips the names of the git
  repositories that share its folder. A repository one level nearer the root
  gets no such pass, since the repositories beside it are other owners'.
  `tests/plan_scan_test.sh` has the case.

## 2026-11-29

### Every pin behind its release moved (_batch_)

- Tools: zizmor 1.33.0, checkbashisms 2.26.15, cargo-llvm-cov 0.9.2, cargo-deny
  0.22.0. Actions: harden-runner v2.23.0, codeql-action v4.39.4,
  scorecard-action v2.6.0, create-github-app-token v3.4.0. Dependencies:
  markdownlint-cli2 0.24.2, python-constricter 0.4.7, coverage 7.17.4.
- checkbashisms went in by hand: 2.26.15 ships the same script, so
  `scripts/apply_bumps.sh` refuses the unchanged sha256. It matches the copy in
  Debian's devscripts_2.26.15 source tarball.
- cargo-deny 0.22.0 narrows `advisories.unmaintained` from `all` to `workspace`
  where a `deny.toml` does not set it. On sharerr-rs's lock it finds what 0.21.0
  does, and warns that the ignored RUSTSEC-2026-0374 was not encountered.
- zizmor 1.33.0's new `dangerous-checkout` audit, run offline, finds nothing
  here or in the five targets.
- Left: the targets' own workflows, which `scripts/stale_pins.sh` lists, after
  the sync.

## 2026-11-23

### `plan-scan` leaves a repository's own folders unnamed (_batch_)

- The folder walk under each of `roots` blocked the name of every folder two
  levels down, which is right under a folder of repositories and wrong for a
  repository at the first level, whose `docs`, `src` and the like then counted
  as names to block. It now skips the folders of one that holds a `.git`, at
  the first level as it did at the second; the repository's own name is still
  blocked. `tests/plan_scan_test.sh` has the case.

## 2026-11-20

### `re2js` override dropped (_batch_)

- markdownlint-cli2 0.24.0 → 0.24.1, which takes markdownlint 0.42.1; that
  pins `re2js` 2.9.1 itself, so the override in `files/.github/package.json`
  goes. `npm ls re2js` resolves 2.9.1 with no override.

### Two more shared agent rules (_batch_)

- `files/.claude/rules/runs-own-their-ports.md` loads with scripts, tests and
  compose files: a script that starts a server probes its ports first, fails
  when the server does not start, checks that what answers is its own process,
  and stops everything it started. sharerr-rs and instadroid receive it.
- `files/.claude/rules/gates-cover-one-commit.md` loads with scripts, tests,
  `docs/RUNS.md` and `CHANGELOG.md`: a run a release decision rests on covers
  the commit and settings it ran on, and a later change un-gates the tree.
  python-constricter and sharerr-rs receive it.

### `plan-scan` shipped (_batch_)

- `files/.claude/plan-scan` goes to every target: a bash scanner of plans
  (`docs/plans/`) and agent rules (`.claude/rules/`) for paths, addresses,
  identifiers and names that describe a developer or their machines, and for
  secrets through gitleaks. Its private lists stay on the developer's machine.
  This copy is the scan's one source: `tests/plan_scan_test.sh` is its suite
  (the bash 3.2 check runs where podman or docker does, outside CI), and
  `scripts/check.sh` lints it with the `*.sh` files. `checks.yml`'s coverage
  job installs `rg` and `gitleaks` for the suite. `files/.editorconfig`
  indents its `case` branches (`[plan-scan]`), since copies kept byte for byte
  elsewhere are formatted that way.
- As a hook, an installed copy now defers to the project's own copy only when
  the project's `.claude/settings.json` or `settings.local.json` runs
  `.claude/plan-scan --hook`. A target carries the scan without running it as a
  hook and needs no `plan-scan.sha256`, so an installed hook keeps scanning its
  plans.
- The scan turns errexit off itself: bashcov exports `SHELLOPTS`, which
  carried the suite's `set -e` into it and ended it silently at the first
  false test. ci-shared's `.gitleaks.toml` allows the suite's invented
  `GH_TOKEN` value, by path and value, since `gitleaks git` scans the commit
  that added it.
- `tools.txt` gains `rg` 15.2.0 for every target, and the shared mise file the
  same pin: the scanner needs PCRE2, which the musl release carries
  (`rg --pcre2-version` is the row's verify).
- **No default `plan-scan.paths`:** over every target's `CLAUDE.md`,
  `README.md` and `docs/*.md`, the scan found 216 matches (say-hi 192), nearly all
  deliberate (say-hi's documented `~/` paths, example addresses, and the shared
  `CODE_OF_CONDUCT.md`'s contact email), so every target would fail. Plans and
  rules held none.
- **Left:** a step in each target's lint job that runs it (roadmap item 14).

## 2026-11-17

### picomatch's ReDoS accepted until 2027-02-17 (_batch_)

- `files/.github/osv-scanner.toml` takes GHSA-fc5q-39xc-vjpf. OSV lists every
  picomatch release up to 4.0.7 as affected, and micromatch 4.0.8, which
  markdownlint-cli2 pulls in, requires `^2.3.1`, so no patched version fits.
  The lint feeds it only the repository's own glob patterns.
- sharerr-rs took the same file by hand ahead of the sync, so its release is
  not held by `scripts/check.sh`'s osv step.

### Fewer per-repository blocks in the shared files (_batch_)

- **`.gitignore`:** say-hi's block loses its blanket patterns (`**key**`,
  `**local**`, `*.toml`, `*.txt` and the like) and the thirteen `!` lines that
  undid them, plus a `dist/` the shared `/dist/` covers; what is left names
  say-hi's own outputs. `*.env`, nix's `/result` links and OpenTofu and
  Terraform state (`.terraform/`, `*.tfstate`, `*.tfvars`) move into the shared
  part, out of say-hi's, instadroid's and sharerr-rs's blocks. instadroid's
  `target/`, `output/`, `tmp/` and `temp/` go: nothing writes them.
- **Verified:** rendered before and after for each target, its checkout ignores
  the same untracked paths and no tracked file, except that say-hi's tracked
  `mise.toml` no longer matches a rule.
- **`.gitattributes`:** `.git_archival.txt export-subst` is unconditional; it
  does nothing where the file is absent.
- **`pull_request_template.md`:** one shared checklist in place of four. Each
  repository's own items live in its `docs/CONTRIBUTING.md`, which say-hi
  (coverage target, dash) and sharerr-rs (no secret in `sharerr.toml`) gained
  where they lacked them.
- **`.scorecard.yml`:** say-hi's and sharerr-rs's comment-only notes move to
  their `docs/TESTING.md` and `docs/OPENSSF-IMPROVEMENTS.md`; say-hi's
  annotations stay.

### Shared agent rules: the tag is the release, and git fixtures (_batch_)

- `files/.claude/rules/release-is-the-tag.md` loads with `.github/**` and
  `CHANGELOG.md`: merging and pushing a signed tag is the whole release, and a
  tag gate checks only the tag. Every target receives it but homebrew-tap,
  which releases nothing by tag.
- `files/.claude/rules/git-fixtures.md` loads with test paths: fixtures turn
  off a developer's commit and tag signing, and `git log` parsers pass
  `--no-show-signature`. say-hi, instadroid and python-constricter receive it,
  the targets whose suites build git fixtures.
- A file now joins `files/` with a single target when it is a kind of file any
  repository may carry and holds nothing specific to one (README, "Layout").

### Release tags immutable and review threads resolved (_batch_)

- `rulesets/stable.json` takes the `update` rule, so a `v*` or `*-rc` tag can
  no longer be moved; no workflow or script in `files/` or a target moves one.
- `rulesets/main.json` sets `required_review_thread_resolution`, so a pull
  request cannot merge past an open review thread.
- **Left:** each target's import with an admin token, from
  `scripts/rulesets.sh render <name> main` and `... stable`. Until then the
  weekly `scripts/rulesets.sh diff` fails for every target.

### gitleaks: passwords in connection strings (_batch_)

- `files/.gitleaks.toml` extends gitleaks' default rules with a password in a
  database or broker URL and in a `Server=...;Password=...` string, each with
  an allow list for placeholders. Every target that runs gitleaks receives it,
  so all but homebrew-tap; sharerr-rs's own allow lists move into its
  `shared:if repo=sharerr-rs` block, and this repository keeps a rendered copy
  through `scripts/own_files.sh`.
- **Verified:** each target's local history, and this repository's, scans clean
  under its rendering. A probe repository holding the file at its root, scanned
  with no `--config`, reports both rules and passes a `${...}` placeholder. The
  local gitleaks was a source build, not the pinned 8.30.1, and instadroid's
  gitleaks-action v3.0.0 was not run.
- say-hi's `.gitignore` block re-includes `!.gitleaks.toml`, which its `*.toml`
  would hide. `pyproject.toml` has typos skip base64 keys: typos 1.52.2 reads
  two letters of sharerr-rs's WireGuard key as a misspelling, in sharerr-rs's
  own copy too.

## 2026-11-16

### A target's tests run against `files/` before a sync

- **Why:** say-hi's sync pull request 285 failed its coverage sweep: its
  `drift` suite holds its `mise.toml` to the synced `tools.txt`, and the tool
  bump moved `tools.txt` alone. A target's own file cannot change in the sync
  pull request, so it took a commit by hand on `ci-sync`.
- **The pins:** `files/.config/mise/conf.d/ci-tools.toml`, which only say-hi
  receives, holds the `tools.txt` pins as mise reads them, beside say-hi's
  `mise.toml` (mise 2026.11.8 reads a checkout's `.config/mise/conf.d/`, and
  trusting the checkout covers it). `scripts/mise_pins.sh`, in `check.sh`,
  fails a pin that parts from `tools.txt`; `scripts/apply_bumps.sh` moves both.
- **The canary:** `repos/<name>.toml`'s `canary` names the target's suites that
  read shared files; `scripts/canary.sh` runs them on a clone of its sync
  branch with `files/` written in, in `checks.yml`'s canary job. say-hi's are
  `drift`, `tools` and the five `packaging` suites, 6 seconds on a dev machine. On say-hi's
  `main` before 285 merged it failed `drift` on the four pins, as the sync pull
  request had.

### harden-runner `block` on macOS and Windows jobs (_batch_)

- harden-runner v2.20.0 supports `egress-policy: block` on GitHub's macOS and
  Windows runners in the free tier. `scripts/egress_census.sh` lists the jobs
  and `scripts/egress_baseline.sh` reads each job's endpoints from its audit
  runs for `allowed-endpoints`.
- **say-hi:** `test-macos`, `windows-client.yml`'s x64 legs and
  `windows-e2e.yml`'s OpenSSH job pass under `block` (pull request run
  42959387908; the Windows jobs again on `main`, run 42961496714).
- **homebrew-tap:** the macOS leg of `ci.yml`'s `test` passes under `block` on
  `main` (run 42941662948), through a `runner.os` expression; its Linux leg
  stays `audit`.
- **python-constricter:** `ci.yml`'s `test` and `compiled` pass under `block`
  on every leg (pull request run 42942084798). `build.yml`'s `compiled` passed
  on every leg of a dispatch on `dev` (run 43964697378, 21 jobs), before any
  tag ran it. Its harden-runner logs drop only the runners' own background
  traffic: Apple's daemons and `timed`'s NTP on macOS, and six Canonical
  addresses (`185.125.190.105` to `.110`) as the agent starts on two Linux
  legs. Two of its legs ran on westus2 and passed.
- **Stay `audit`:** say-hi's `windows-e2e.yml` WSL job, whose distribution's
  connections hang under `block` even to an allowed host, so setup-wsl timed
  out (run 42940405659); say-hi's `release.yml` `brew`, which runs only on a
  tag push, so its first `block` run would be a release; the weekly external
  link check. Windows arm64 has no agent. sharerr-rs and instadroid have no
  macOS or Windows job.
- **For the next target:** the baseline held endpoint data for 3 of `ci.yml`'s
  last 10 passing runs, so a host only a cold cache fetches is in none of them;
  read the action's source for it (setup-wsl downloads its distribution from
  `releases.ubuntu.com`). The Windows agent names a WSL distribution's apt
  mirrors on 443 where apt's stock sources are http, so list both ports.
  harden-runner's README still says Windows and macOS are audit only, against
  v2.20.0's release note and the action's source, which hand `block` and the
  list to both agents.

## 2026-11-12

### The scratch README moved to `scripts/scratch/README.md`

- Every target keeps its one-off scripts under `scripts/scratch/`, not a root
  `scratch/`; say-hi skips the shared copy, since its `scripts/` ships to users
  and its one-offs live in `tests/scratch/`. The sync never deletes a file, so
  each target moved its old copy by hand.

## 2026-11-11

### `cancel-closed-pr.yml` dropped (_batch_)

- Gone from `files/`, `repos/_base.toml` and every target that held it
  (say-hi, sharerr-rs, instadroid, python-constricter); a merged or closed
  PR's in-flight runs now finish on their own. `rerun-timeouts.yml`, the
  other half of roadmap item 3, stays until item 10 closes.

## 2026-11-10

### Stale `setup-tool/action.yml` deleted in every target (_batch_)

- The sync writes files and never deletes one, so the `action.yml` that
  `setup-tools` replaced on 2026-11-08 stayed in each target until deleted by
  hand. It is gone from `main` in all five (say-hi, sharerr-rs, instadroid,
  python-constricter, homebrew-tap); `install.sh`, `lib.sh` and `tools.txt`
  stay beside it as `setup-tools`' backend.

## 2026-11-09

### `sync-health` issue closed

- The weekly run of 2026-11-09 (42721602217) passed every check, which closed
  #4, the `sync-health` issue left open when the sync App went live on
  2026-10-28. The first weekly run under the App (41540975712, 2026-11-02) had
  failed only the rulesets diff: three live `main` rulesets had dropped entries
  `repos/` still held, corrected in #33 (Trivy out of instadroid's and
  sharerr-rs's `code_scanning_tools`, say-hi's two `e2e` contexts out of its
  required checks).
- Still by hand per target: a mint step in `sync.yml`, which
  `scripts/check.sh` fails without.

## 2026-11-08

### Immutable releases on every releasing target

- Once on, a published release's tag and assets are locked and the release
  carries a Sigstore attestation, beside `protect-stable` and
  `.github/allowed_signers`. On in sharerr-rs and python-constricter since
  2026-10-31 and in say-hi and instadroid since 2026-11-08, as is the
  SHA-pinning requirement in every repository, both set by hand with the
  README's `gh api` calls; `immutable_releases = true` is in all four
  `repos/*.toml`. `scripts/rulesets.sh diff` compares them when its token has
  Administration read, which the sync App lacks (granting it also needs
  `permission-administration: read` on `sync.yml`'s mint steps), so the weekly
  run names them as hidden.
- say-hi (`7e6daa3a0f0da589e24933b78e2c4a641df9dc33`): `publish` creates a
  draft, attaches every asset and the package repository, then publishes with
  `gh release edit --draft=false`, in a step that runs whether the package
  repository attached or not. A new `demo` job renders the packages tape at the
  tag, so `demo.gif` goes on with the rest; `demos.yml`'s `attach` job is gone.
  `gh_asset.sh` reads the release id off the release list, since
  `releases/tags/<tag>` answers 404 for a draft.
- instadroid (#117): `publish.yml`'s `release` job creates a draft, uploads the
  deploy bundle, then publishes; a re-run against a published release edits
  only its notes.
- Proved: say-hi v0.8.5 (13 assets) and instadroid v0.2.0, both published
  2026-11-08, show `immutable: true` on the releases API. homebrew-tap and
  ci-shared publish no releases, so the setting has nothing to lock there.

### `setup-tool` replaced by `setup-tools` (_batch_)

- `setup-tool/action.yml` is gone from `files/` and `repos/_base.toml`;
  `install.sh`, `lib.sh` and `tools.txt` stay in `setup-tool/` as
  `setup-tools`' backend, and `install.sh` no longer writes `image=`
  (`resolve.sh` reads `$ImageOS` itself). The shared callers
  (`advisories.yml`, `image-scan.yml`, `link-check.yml`) call `setup-tools`,
  and `image-scan.yml`'s and sharerr-rs `docker.yml`'s sparse lists hold both
  directories.
- Every target's own caller moved (sharerr-rs `ci.yml`, whose terraform path
  filter gains `setup-tools/`, `docker.yml` and `coverage.yml`; instadroid
  `publish.yml`; python-constricter `ci.yml` and `security.yml`; say-hi
  `usage.yml`, whose `freeze` the release suite's row check now reads), and the
  sync PRs carrying the `files/` half merged in all five targets (say-hi 280,
  sharerr-rs 160, instadroid 123, python-constricter 82, homebrew-tap 93). No
  `uses:` names `setup-tool` in any target's `main`. Each tool downloads once
  more, since the cache key changed.

## 2026-11-06

### The targets' own action SHAs (_batch_)

- Every target's own workflows and actions, the files the sync does not
  deliver, are on `files/`' pins or the ones their `tool-versions` issues
  offered: harden-runner v2.22.3 everywhere, this repository and `files/`
  included; docker/login-action v4.7.0, codeql upload-sarif v4.39.1,
  setup-python v7.1.0, rust-cache v2.9.3, setup-uv v10.3.2, cibuildwheel v4.3.4
  and openbsd-vm v1.4.9 where used. `scripts/stale_pins.sh` lists none behind;
  `scripts/bump_pins.sh` makes the next round's edits.
- `setup-tool`'s `version` and `sha256` inputs went in the same round:
  `install.sh` reads the row's pin and sha256 alone.
- Left in the targets' issues, not action SHAs: say-hi's bashcov 4.0.1 and its
  `bash:3.2` digest.

## 2026-11-02

### Bumps as a pull request, not a hand edit

- `.github/workflows/bump-tools.yml` runs weekly after the version check.
  `check_tool_versions.sh` stays read-only and lists what is behind in
  `CI_FIX_LIST`; `scripts/apply_bumps.sh` edits it, in this repository alone
  since the sync owns the targets' copies and only this repository's manifest
  kinds are handled: `tools.txt` rows with each asset's sha256, every `uses:`,
  the inline pin, the npm manifest and lock, and the `.in` files and their
  locks. `scripts/bump_pr.sh` writes one draft pull request on `tool-bumps`, in
  a job of its own holding the App's token; a commit naming no author is signed
  by GitHub for the App, so it needs no SSH key and keeps file modes.
- The weekly run of 2026-11-02 (41491501365) found a bump and opened pull
  request 31 (python-constricter 0.4.2 to 0.4.3). Its commit `445647e` shows as
  verified, and the pull request job, under `block`, downloaded the artifact
  with `results-receiver` alone allowed.
- Not taken: pinact (v5.0.0), whose `pinact run --check` would add that each
  SHA is reachable from the tag its comment names, which rule 5 does not; and
  self-hosted Renovate (44.3.1 or later for CVE-2026-88884), a second bot and a
  config dialect for a roster the check already parses.

## 2026-10-31

### Simplifications

The review's 22 items are done. What they left in force:

- A label is created only with an issue, so a color or description changed in a
  workflow reaches GitHub only with the next new issue.
- `fetch-latest-artifact`'s `artifact-name` is a name or a `{a,b}` list, the
  forms every caller uses; a wildcard no longer matches. `find_tree_run.sh`
  keeps its run lookups for the event and conclusion, which an artifact does
  not carry.
- `link-check.yml` keeps `upsert-tracking-issue`'s `body-file`, since lychee's
  report is Markdown.
- `lint_workflows.sh` rule 7 does not judge an indented `source` in a script:
  it is conditional, and `setup-tool`'s `install.sh` reaches its apt library
  only for some kinds. A sparse checkout of an action or of `trivy_scan.sh`
  lists `lib.sh` too.
- `scratch/README.md` is shared and skipped by homebrew-tap, which has no
  `scratch/`, and by python-constricter, since the sync would overwrite its own
  README and the per-script list in it; drop that skip to replace them.

## 2026-10-30

### Lower job time limits, and a rerun for jobs that hit one

- `rerun-timeouts.yml` reruns a run's failed jobs when one hit a time limit, at
  most twice, under `block` since it holds a write token; roadmap item 10 can
  fail it, which leaves that run for a rerun by hand. It goes with roadmap
  item 3.
- Limits come from `scripts/job_durations.py`'s 20 newest passing runs: 5
  minutes under a 1-minute longest run, else 1.5 times the longest rounded up
  to 5 with a floor of 10, and 15 to 20 for jobs that compile or build an
  image, whose cold runs the sample may miss. Release and publish jobs and jobs
  seen under 5 times keep theirs.
- A rescan on 2026-11-09 (`scripts/retried_timeouts.py --since 2026-11-01`)
  added 34 rows, 139 in the log. 33 are item 10's kind: no step finished, or
  every step finished within a minute and the job stayed open to its limit.
  The one job a limit itself killed is say-hi's `pinned images (trivy,
advisory)` of 2026-11-02 (run 41542551840, job 125610073245): trivy
  downloaded its database in 4 seconds, then called `index.docker.io` with no
  output until the 10-minute limit; its usual run is under a minute, and
  attempt 2 passed. A hung pull, not a slow job, so the limits stand. If it
  recurs, `scan_pinned_images.sh` could pass trivy a `--timeout` under the
  job's limit so the report names the image.

## 2026-10-28

### One GitHub App in place of five fine-grained tokens

- `sync.yml` mints one token per target through
  `actions/create-github-app-token` v3.3.0, `repositories` scoping each to its
  target, and a `tokens` step exports them as the `SYNC_TOKEN_<NAME>` the
  scripts already read, so the scripts and their suites keep their contract.
  `check_tokens.sh` and its suite are gone; the health issue's `tokens` line
  now means the App minted no token for a target. The README's "The sync App"
  section has the permissions and credentials.
- Keeps: the SSH signing key and `create_commit`'s verification (the signature
  is checked against the committer email's registered key, not the token),
  `check_protection.sh` (the App is the actor whose bypass is read; not a
  bypass actor, so `never`), the `sync` environment.
- Live since 2026-10-28: the App is created and installed, its credentials set,
  and the change merged to `main`. Dry runs 40751549579 (homebrew-tap) and
  40751746191 (every target) minted all five tokens, and `check_protection.sh`
  passed every target's `main` and `dev` with the App's token. The five
  `SYNC_TOKEN_<NAME>` secrets are deleted and their PATs revoked. The first
  commit written with an App token, homebrew-tap's `db047dd` (pull request 82),
  shows as verified.
- The mint steps share one `with:` through a YAML anchor, reading
  `repositories` from each step's `env.TARGET`. That form minted all five
  tokens on 2026-11-02, in the push run (41534178362), which opened the sync
  pull requests, and in the weekly run, whose health issue has no `tokens`
  line.

## 2026-10-21

### Every workflow names `ubuntu-26.04`

- `ubuntu-latest` moves to Ubuntu 26.04 between 2026-10-19 and 2026-11-19.
  Every shared workflow job, and this repository's own, names `ubuntu-26.04`
  instead, so the next image change is a commit and not the label moving under
  a run. `.github/actionlint.yaml` tells actionlint 1.7.12 the label until a
  release knows it (roadmap item 6). What changed, from GitHub's image
  comparison (`actions/runner-images#14226`):

| Tool           | 24.04    | 26.04                                                           |
| -------------- | -------- | --------------------------------------------------------------- |
| system python3 | 3.12     | 3.14 (3.10, 3.11, 3.13 no longer cached)                        |
| node           | 22       | 24 (22 still cached)                                            |
| docker         | 28.0.4   | 29.4.2, compose 5.1.3                                           |
| cmake          | 3.31.6   | latest                                                          |
| gcc            | 12 to 14 | 13 to 15                                                        |
| removed        |          | miniconda, julia, mercurial, pulumi, fastlane, global npm tools |

- Proved since: instadroid's `main` CI (run 41258224153, 2026-10-31) and
  `image-scan.yml` under docker 29 in sharerr-rs (run 41302164981,
  2026-11-01). say-hi's live `main` ruleset requires its renamed suite jobs.
- Kept for it: `setup-tools`' cache key carries the image name (`ImageOS`), so
  a tool built from source on 24.04 (mandoc) is not restored on 26.04;
  `apt/lib.sh` drops vendor `*.sources` files as well as `*.list`;
  `checks.yml` takes a `runner` input on dispatch.

## 2026-10-18

### Dependabot's default cooldown

- Since 2026-07-14 Dependabot waits three days by default; the shared
  `dependabot.yml` sets seven explicitly on every entry, which wins. Nothing to
  change; `COOLDOWN_DAYS` in `check_tool_versions.sh` defaults to the same
  seven.
