# mise in place of tools.txt: the ci-shared part

Status: done but for the bump (the template lock; `mandoc` from apt). Steps 1
to 4 are in every target; step 3's `scripts/mise_lock.sh --bump` has not yet
moved the lock in CI, which the roadmap item tracks.

Roadmap item 13, step b. Step a, the first target's `quick lint` job on mise,
runs in that target; its time and hosts feed the setup action below.

## What the probes settled (mise 2026.12.9)

- A fragment in `.config/mise/conf.d/` locks into `.config/mise/mise.lock`,
  clear of a target's own root `mise.toml`.
- A lock holding every tool serves a target that requests a subset:
  `mise lock --check` passes, and `mise install --locked <tools>` installs the
  named tools even when the target's own `mise.toml` has unlocked ones.
- A plain `mise install` in a target rewrites `.config/mise/mise.lock` down to
  that target's tools, with or without lockfile settings in the fragment. So
  each target needs its own lock, or a developer's install dirties a synced
  file.
- `MISE_OFFLINE=1 mise lock` over the full lock and a target's rendered
  fragment cuts it down with no network, and the result is byte-identical to
  what that developer's `mise install` writes.
- Lockfile settings in the fragment reach the target's own `mise.toml` (it
  then needs a lock of its own), so the fragment carries none; CI and the
  generator set them in the environment.
- `checkbashisms` resolves through the `http:` backend with a version list
  (salsa's tags API, reversed, with each tag's date for the cooldown).

## Shape

- **`files/.config/mise/conf.d/ci-tools.toml`** becomes the one list, in
  `_base.toml`: every tool at `"latest"`, a target's subset in
  `shared:if repo=` blocks as `tools.txt` has them today, `checkbashisms` on
  its version list. Unrendered, it is the full list.
- **The full lock** is generated in ci-shared from the unrendered fragment,
  for `linux-x64` and `macos-arm64`, with `minimum_release_age = "7d"`.
- **Each target's lock** is that full lock cut down to its rendered fragment
  (see the choice below), and synced to `.config/mise/mise.lock`.
- **`files/.github/actions/setup-tools/action.yml`** keeps its `tools:` input,
  so no target workflow changes: it installs a pinned mise (a release download
  checked against its sha256, as step a does), restores one `actions/cache`
  entry keyed on mise's version and the lock's hash, runs
  `mise install --locked` with the named tools, and appends
  `mise bin-paths <tools>` to `GITHUB_PATH`. A name mise does not manage goes
  to the existing `apt` helper.
- **Bumps:** `bump-tools.yml` runs `mise lock --bump` on the full lock, then
  regenerates every target's lock, and opens its pull request as today.
  `scripts/apply_bumps.sh` loses its tool kind; `check_tool_versions.sh` loses
  section 1 (the `tools.txt` rows); its other sections stay.
- **Checks:** `scripts/check.sh` replaces `mise_pins.sh` with a check that
  each target's lock is the full lock cut down to its fragment.
- **Removed:** `tools.txt`, `setup-tool/install.sh`, `setup-tool/lib.sh`,
  `setup-tools/resolve.sh`, `setup-tools/install-missing.sh`,
  `scripts/mise_pins.sh`, and their tests.

## Choice: how each target gets its lock

1. **A template lock.** `files/.config/mise/mise.lock` holds the full lock
   with each tool's block inside the same `shared:if` condition as its line in
   the fragment; the sync renders it like any template. A generator script
   wraps mise's output in those markers after each `mise lock`; the check
   compares each rendering with `MISE_OFFLINE=1 mise lock`. The sync stays a
   renderer and runs no tool.
2. **Cut at sync time.** The sync renders the fragment, copies the full lock
   beside it and runs `MISE_OFFLINE=1 mise lock`. The least code, but mise
   runs in `sync.yml`, the job holding the App's write tokens.
3. **A committed lock per target.** A script writes `locks/<repo>.lock` with
   `MISE_OFFLINE=1 mise lock`, and the config gains a per-target source for
   `.config/mise/mise.lock`. The sync runs no tool; the config schema grows.

Recommended: 1. mise itself does each cut in the check, so the generator only
places markers, and nothing new runs where the tokens are.

## Choice: `mandoc`

Not in mise, and built from source today. apt's `mandoc` (Ubuntu's, at its
own version) through the existing `apt` helper, or a kept source build for
this one tool. Recommended: apt; the pin is frozen today anyway, its snapshots
page having no feed.

## Order

1. Done. The fragment lists every tool at `"latest"`; `scripts/mise_lock.sh`
   writes, bumps and checks the lock; `files/.config/mise/mise.lock` is
   generated (21 tools, `linux-x64` and `macos-arm64`; nfpm moves 2.49.0 to
   2.49.1, the newest past the cooldown); `_base.toml` ships both; `check.sh`
   runs `--check` in place of `mise_pins.sh`, which is gone, as is
   `apply_bumps.sh`'s edit of the fragment.
2. Written: `setup-tools/action.yml` resolves each name to its fragment key or
   to apt, caches mise and the tools in one entry, installs a pinned mise
   2026.12.9 (sha256-checked) and runs `mise install --locked`, putting
   `mise bin-paths` on `PATH`. Linux x64 alone. No allow list changes: step a
   ran under `block` on the hosts `setup-tools` already needed. A name must
   match a key's last segment, so `tofu` becomes `opentofu` in the workflows
   that ask for it.
3. Written:
   - ci-shared's own `.config/mise/conf.d` and `.config/mise/mise.lock` are
     links into `files/`, as its actions are, and a root `mise.toml` sets
     `locked`, so a local `mise install` never rewrites `files/`'s lock.
   - The action installs mise even with no tools, and leaves it on `PATH`
     with its data directory in the environment.
   - `check.sh`'s `pins` check asks `mise which` for each tool `checks.yml`
     installs and wants `PATH`'s to be that binary.
   - `bump-tools.yml` installs mise through the action and runs
     `scripts/mise_lock.sh --bump` after `apply_bumps.sh`, which loses its
     tool kind; its allow list gains `mise-versions.jdx.dev` (the host
     `mise lock` reads, from the mise binary's own strings).
     `check_tool_versions.sh` loses its first section.
   - `image-scan.yml`'s sparse checkout takes `.config/mise/` and
     `.github/actions/apt/`; the comments naming `tools.txt` name the lock.
   - Removed: `tools.txt`, `setup-tool/`, `setup-tools/resolve.sh`,
     `setup-tools/install-missing.sh`, from `files/` and `_base.toml`.
   - mise's own version in the action is a hand bump, with its sha256.
4. One `dev` → `main` pull request for the set, so each target gets one sync
   pull request; each target's own workflows change in the same batch.
