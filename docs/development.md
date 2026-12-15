# Development

## Prerequisites

Install Go 1.27.2 or later and [`task`](https://taskfile.dev) (go-task 3.x):

```sh
go install github.com/go-task/task/v3/cmd/task@v3.54.0
```

Make sure `$(go env GOPATH)/bin` (or `$GOBIN`) is on your `PATH`. If `task` is
not installed, run the Go commands from `.github/workflows/checks.yml` directly.
With Nix, `nix develop` provides Go and `task`, so you can skip the install.

## Commands

Run these commands from the repository root:

```sh
task build    # build bin/wtr
task test     # run tests with the race detector and coverage
task fmt-md   # format the Markdown files with dprint
task check-md # check the Markdown formatting
task all      # format (Go and Markdown), vet, test, and build
```

`task` with no arguments lists every task. `task fmt-md` and `task check-md`
download the pinned `dprint` binary into `bin/tools` on first run.

## Changelog

`CHANGELOG.md` follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Every pull request
that changes a watched path adds an entry under `[Unreleased]` in the same
pull request. The `changelog` CI job watches the paths listed in
`scripts/check-changelog.sh`: the CLI and its domain, the npm channel, the
setup and publish scripts, the release packaging and the dependencies. It
fails when the `[Unreleased]` section gains no new entry. Apply
the `skip-changelog` label when the change is not user-visible, for example an
internal refactor or a CI fix. The `release` skill cuts `[Unreleased]` into
the released version section.

## Local build

To test your checkout in daily use, prepend its `bin/` directory to `PATH`
after any package manager setup (`brew shellenv`, `mise activate`) in your
shell rc file:

```sh
if [ -x "$HOME/path/to/what-to-run/bin/wtr" ]; then
  PATH="$HOME/path/to/what-to-run/bin:$PATH"
fi
```

Check which binary is active:

```sh
wtr --version # wtr 0.9.0 (release) or wtr v0.9.0-18-g1ff1695 (local build)
```

For a one-off widget test without changing `PATH`:

```sh
eval "$(task bind)"                  # zsh, Ctrl-O
eval "$(task bind-bash)"             # bash, Ctrl-O
eval "$(task bind KEY=ctrl-g)"       # zsh on another key
eval "$(task bind-bash KEY=ctrl-g)"  # bash on another key
```

## Windows

Cross-build the Windows binary from any platform:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o bin/wtr.exe ./cmd/wtr
```

To test the PowerShell widget from the repository root:

```powershell
$env:Path = "$PWD\bin;$env:Path"
wtr.exe init powershell | Out-String | Invoke-Expression
```

## README demo

`docs/demo/demo.tape` records the GIF in the README:

```sh
task demo
```

`task demo` requires `vhs` (with `ttyd` and `ffmpeg`), ImageMagick 7
(`magick`), `gifski` and JetBrainsMono Nerd Font (`DEMO_FONT` overrides the
font path).

## npm publishing

The release publishes seven npm packages: `what-to-run` and the six platform
packages `what-to-run-<os>-<arch>`. The workflow stores no registry token. It
uses trusted publishing, so the runner's GitHub OIDC token authenticates the
publish.

Register the trusted publisher on npmjs.com for each of the seven packages
before the first publish. Open the package settings, choose **Trusted
publishing**, and set the repository to `zanza00/what-to-run`. npm matches the
workflow file name exactly, and one package accepts several publishers, so add
two entries:

- `release.yml` publishes the packages when a tag starts a release.
- `republish-packages.yml` publishes a version that a release left behind.

The `NPM_PUBLISH` repository variable turns the channel on. While the variable
is not `true`, the release skips npm and prints a warning.

When a release publishes every other channel and npm fails, dispatch the
recovery workflow for that tag:

```sh
gh workflow run republish-packages.yml -f tag=vX.Y.Z
```

The publisher is idempotent. It skips a version that the registry already
carries, so a second dispatch publishes only the missing packages.
