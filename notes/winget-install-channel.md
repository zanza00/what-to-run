# WinGet install channel

How `wtr` reaches Windows users who do not install Scoop, and what the
channel needed before the release pipeline could open its pull request alone.
History, not a snapshot: every claim is dated and cites the commit it was true
at.

- **2026-12-14**: the first package is `zanza00.WhatToRun` 0.9.0, opened by
  hand as microsoft/winget-pkgs#461382 and merged that day. The pull request's
  head branch is `what-to-run-0.8.0` while the manifest says 0.9.0, because
  the branch was cut when 0.8.0 was current. The automation names its branch
  after the version it publishes, so the mismatch is history, not a rule.
- **2026-12-14**: PR #62 (branch `feat/channel-winget`) adds the channel: the
  `winget` block in `.goreleaser.yaml` writes the manifest into the
  `zanza00/winget-pkgs` fork and opens the pull request against
  `microsoft/winget-pkgs:master`,
  `.github/workflows/release.yml` skips the pipe while `WINGET_TOKEN` is
  unset, and `scripts/check-winget-manifest.py` proves that a manifest matches
  `checksums.txt`. The channel is optional, like Scoop, until the maintainer
  sets the secret.
- **2026-12-14**: the pending state of the channel reads the head branch
  alone. Both `release.yml` and `verify-release.sh` asked `gh pr list` for
  `--head "zanza00:what-to-run-<version>"`, and that filter matches nothing:
  gh matches the head branch name without the owner. A manifest waiting in
  review would therefore have failed the release that published it. The fix
  reads the branch name and keeps the pull requests whose head repository is
  `zanza00/winget-pkgs`.
- **2026-12-14**: the fork sits 34,330 commits behind
  `microsoft/winget-pkgs`. GoReleaser syncs the fork before it opens the pull
  request, and that sync is best-effort, so a failed sync carries every
  manifest that changed since the last one. Section 5 of
  `references/recovery.md` in the `release` skill owns the repair.
