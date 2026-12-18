# Changelog

This file documents every notable change to the project.

The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.10.2] - 2026-12-19

### Fixed

- Fixed the npm registry verification step of the release pipeline. The
  step retried the registry for 60 seconds, but a release can take minutes
  to become visible on every package, and a failed `npx` caches an
  incomplete dependency tree that the next attempt reads instead of the
  registry. The verification now lives in `scripts/check-npm-registry.py`:
  it polls every package with `npm view` on a fresh npm cache each round,
  with an eight-minute budget, and runs the launcher once at the end. Both
  the release and the republish workflows run it, the release one on Linux
  and Windows.

## [0.10.1] - 2026-12-18

### Changed

- Release commits and package metadata now use one maintainer email
- The picker now reports a warning when a `devbox.json`, `composer.json`,
  `deno.json` or `deno.jsonc` file is empty or holds only whitespace. These
  sources stayed silent before. The `task` source reports a warning when a
  Taskfile holds only whitespace that contains a tab. Empty TOML, INI, make
  and just files stay silent. An empty `package.json` keeps its warning.

### Fixed

- Fixed the WinGet update pull requests a release opens: GoReleaser repeats
  `NestedInstallerType` in every installer entry and adds
  `UpgradeBehavior: uninstallPrevious` to each one, which the winget metadata
  check flags against the already published manifests. The release pipeline
  now rewrites the generated installer manifest into the published shape —
  one `NestedInstallerType` at the manifest root and no `UpgradeBehavior` —
  before the pull request goes to review. The pending 0.10.0 pull request was
  fixed by hand.

- Releases with WinGet enabled now push the tidy installer manifest to the
  fork branch, so the update pull request passes the winget consistency
  check. The tidy script preserves the manifest line endings, drops a
  root-level `UpgradeBehavior`, and places the root `NestedInstallerType`
  after the root `InstallerType` for any key order. A manifest with nothing
  to tidy passes through instead of failing the release.

## [0.10.0] - 2026-12-15

### Added

- Added a pacman repository for Arch Linux: `sudo pacman -Syu what-to-run`
  installs `wtr` and keeps it updated with the system. The repository serves
  one database per architecture.
- Added the one-line setup script `setup.arch.sh`, which imports the
  repository key, appends the `[what-to-run]` repository to `/etc/pacman.conf`,
  and refreshes the databases. Run it with
  `curl -fsSL https://zanza00.github.io/what-to-run/setup.arch.sh | sudo bash`.
- Added an Arch Linux package to every release: the release carries
  `what-to-run_<version>_linux_<arch>.pkg.tar.zst`.
- Added npm as an install channel: `npm install -g what-to-run` installs a small
  launcher plus one optional dependency per platform that contains the Go
  binary, and runs no install script. `npx what-to-run@latest` runs the picker
  without installing it.
- Added Nix as an install channel: the repository is a flake, so
  `nix run github:zanza00/what-to-run` runs the picker without installing it
  and `nix profile install github:zanza00/what-to-run` builds `wtr` from source
  on Linux and Apple silicon macOS. On NixOS, add the flake as an input to the
  system configuration.
- Added Poe tasks as a source: the picker lists the `[tool.poe.tasks]` of
  `pyproject.toml` and the tasks of a standalone `poe_tasks.toml`, and runs
  the chosen task with `poe <name>`. Tasks whose name starts with `_` stay
  hidden, as in poe's own listing.
- Added PDM scripts as a source: the picker lists the `[tool.pdm.scripts]` of
  `pyproject.toml` and runs the chosen script with `pdm run <name>`. A
  script of every pdm shape is listed, and its `help` is its description. The
  shared-options `_` key and scripts whose name starts with `_` stay hidden,
  as in pdm's own listing.
- Added taskipy as a source: the picker lists the `[tool.taskipy.tasks]` of
  `pyproject.toml` and runs the chosen task with `task <name>`. A task of
  every taskipy shape is listed, and its `help` is its description. The
  `[tool.taskipy.variables]` and `[tool.taskipy.settings]` tables declare
  no tasks.
- Added Hatch scripts as a source: the picker lists the scripts of the
  environments of `[tool.hatch.envs]` in `pyproject.toml` and runs the chosen
  script with `hatch run <env>:<script>`. Every script is named after its
  environment, because two environments can declare the same script name. The
  environment's `description` describes its scripts. Environments named with
  the `hatch-` prefix, and environments with a `matrix` or an `overrides`
  table, stay hidden, because their names expand or mutate at run time.
- Added tox environments as a source: the picker lists the environments of the
  `[tool.tox]` tables of `pyproject.toml` and of a standalone `tox.toml`, and
  runs the chosen environment with `tox run -e <env>`. An environment's
  `description` is its description, and without one its first command shows
  as text. Names with template braces stay hidden, because they expand at
  run time.
- Added the INI configuration of tox to the source: the picker lists the
  environments of `tox.ini` and `setup.cfg` too. The `[tox]` section accepts
  both `env_list` and the legacy `envlist` spelling, and a `setup.cfg` holds
  its core in `[tox:tox]`. In the INI files, the `[testenv]` base describes an
  environment that declares none of its own. Every environment runs with
  `tox run -e <env>`.
- Added Pipenv scripts as a source: the picker lists the `[scripts]` section
  of the `Pipfile` and runs the chosen script with `pipenv run <name>`. A
  Pipfile has no description field, so the body of a script shows as text:
  the command for a string, the commands joined with `&&` for an array, and
  the Python reference for a `call` table. A `cmd` table is listed with its
  command too: the pipenv documentation presents that shape, and
  `pipenv run <name>` runs it either way. A table of any other shape stays
  out of the list.
- Added WinGet as an install channel: `winget install zanza00.WhatToRun`
  installs `wtr` on Windows with native x64 and ARM64 builds.

### Changed

- **Breaking:** the `disable` key in the rc file now takes source IDs (`make`,
  `cargo-make`) instead of file names. The picker drops an entry that is not a
  source ID, with a warning naming the ID to use, so a source disabled by a
  file name runs again until the entry is fixed.
- Derived the file list of the no-tasks screen from the source registry and
  wrapped it to the picker width, so a narrow terminal shows every file name.
- Reused the filter results across a frame, which keeps the picker fast while a
  filter runs over a large task list.

### Fixed

- The prompt no longer doubles when the widget closes its picker, and
  multiline themes close cleanly too. The picker asked zle to invalidate its
  display, so zle redrew the whole prompt from wherever the cursor sat and
  left a stale copy of the old line above: an empty prompt above the one
  that runs the task, or a doubled header with a two-line theme. The picker
  now asks the terminal for the typed line itself and returns the cursor to
  its exact row and column: `enter` runs the chosen task on that line, `esc`
  leaves the prompt where it was, and a direct `wtr --inline` run keeps its
  echoed command line as before.
- The `ctrl+t` theme preview now restyles the status line together with the
  rest of the picker. Before, the message of the last run, or of a failed
  save, kept the colors of the theme that was active when it was written, so
  the status line did not follow the preview.
- Pressing `d` on a warning now dismisses it for good. The persisted dismissal
  no longer holds the warning text but a stable identity, so it survives a
  release that rewords the message, it follows the same broken source file
  from any subdirectory of the project, and a dismissed entry written by an
  older release keeps working. A wrong entry in the `disable` list of the rc
  file now shows one warning instead of two, so dismissing it silences it.
- Pressing `enter` in the widget now runs the chosen task with the text typed
  before the key still in front of it, like `tab` does: `ABC=1`, then `ctrl-o`
  and `enter` runs `ABC=1 <task>` instead of dropping `ABC=1` and running the
  task on a fresh line. The fix covers the zsh, bash and PowerShell widgets.

## [0.9.0] - 2026-10-25

### Added

- Added a Scoop install channel for Windows: `scoop install zanza00/what-to-run`
  installs the `wtr` command on amd64 and arm64.

### Changed

- Changed the widget's default key from `ctrl-s` to `ctrl-o`, leaving the
  shell's incremental forward search and flow control alone. `--key ctrl-s`
  binds the old key, and the widget keeps handling flow control for
  `ctrl-s` and `ctrl-q`.

## [0.8.0] - 2026-10-24

### Added

- Added `.rpm` packages for Fedora and RHEL to the release assets, for amd64 and
  arm64, signed with the same key as the apt repository.
- Added an RPM repository for `dnf` and `yum`, published next to the apt
  repository on the project's GitHub Pages site.
- Added the one-line setup scripts `setup.deb.sh` and `setup.rpm.sh`, which
  configure the signed apt and dnf repositories; the RPM script also works on
  hosts with `yum` but no `dnf`.

### Changed

- Shipped the single `wtr` binary, ending the `wtr` and `what-to-run` pair:
  each archive and `.deb` is about half the size, and Homebrew and AUR publish
  the single binary.

### Removed

- Removed the `what-to-run` command; rc files that call it must use `wtr`.

## [0.7.0] - 2026-10-23

### Added

- Added Taskfile as a task source: the picker lists the tasks of `Taskfile.yml`
  and the other go-task default names sorted by name, and each row runs `task
  <name>`. Descriptions come from the `desc`, the first line of the `summary` or
  the command line, flattened to one line, and the picker hides internal tasks.
- Followed local Taskfile includes recursively: each included task takes its
  include key as a namespace (`docs:build`) unless the include sets
  `flatten: true`, and the picker skips remote or templated paths, keeping the
  other tasks.
- Added justfile as a task source: the picker lists the recipes of `justfile`,
  `Justfile` and `.justfile` sorted by name, and each row runs `just <name>`.
  Descriptions come from the doc attribute or the comment above the recipe,
  flattened to one line; the picker hides private recipes and recipes declared
  for other platforms, and attributes, comments and multi-line headers parse
  the way `just --list` shows them.
- Followed local justfile imports recursively, keeping the root file's recipe
  names and commands, and skipping a missing, unreadable or cyclic file.
- Followed local justfile modules, listing their recipes as `name::recipe`,
  chained for nested modules.
- Searched parent directories for the justfile and Taskfile sources, like
  `just` and `task` do: the picker uses the nearest file, and a parent file's
  badge shows its path relative to the current directory.
- Added the `--shell` flag to choose the dialect command lines are quoted for:
  `posix`, `powershell` or `cmd`; `auto`, the default, uses PowerShell on
  Windows and POSIX elsewhere.
- Added the `init powershell` subcommand, printing a PSReadLine widget for
  Windows PowerShell 5.1 and PowerShell 7: enter runs the chosen task, tab
  inserts its command line in the buffer, the prompt redraws after the widget
  runs, and the widget honors `WTR_BIN` and `WTR_FLAGS`.
- Shipped Windows builds, amd64 and arm64, as zip archives; on Windows the
  usage, the messages and the picker title show the program name without the
  `.exe` suffix.

### Changed

- Quoted the command line the picker shows and the widget inserts for the shell
  that reads it back: the zsh and bash widgets pass `--shell posix`, the
  PowerShell widget passes `--shell powershell`, and in PowerShell the widget
  prefixes a quoted command word with the call operator `&`, so a path with
  spaces runs.
- Ran rc file tasks through the platform shell, `cmd /c` on Windows and `sh -c`
  elsewhere; on Windows the raw cmd.exe command line keeps quotes inside the
  command intact.

### Fixed

- Fell back to fullscreen when the terminal cannot report the cursor row, a
  Windows conhost console, where the inline picker used to come up blank.

## [0.6.0] - 2026-10-22

### Added

- Added the cargo aliases source: the picker reads `[alias]` in `.cargo/config`
  and `.cargo/config.toml` and lists each alias as a `cargo <name>` task, with
  the alias expansion, chains resolved the way cargo does, as the description.

## [0.5.0] - 2026-10-19

### Added

- Added the `ctrl+f` key binding to the inline picker: it expands the picker to
  fullscreen, pressing it again returns the picker to the inline area below the
  prompt, and the help line shows the toggle hint.

### Fixed

- Fixed the apt repository publishing: the release pipeline pushed the apt
  channel to gh-pages without a token, so the push failed and the channel did
  not update.

## [0.4.0] - 2026-10-19

### Added

- Added the `devbox.json` source, running its `shell.scripts` through `devbox
  run <name>`.
- Added the `composer.json` source, running custom `scripts` through `composer
  run-script <name>` and leaving out Composer's lifecycle and plugin events.
- Added the `deno.json` and `deno.jsonc` source, running its `tasks` through
  `deno task <name>`.
- Added the `mise.toml` and `.mise.toml` source, running its `[tasks]` through
  `mise run <name>`.

## [0.3.1] - 2026-10-19

### Added

- Added an apt repository for Debian and Ubuntu, so the CLI installs and updates
  through `apt`.

### Fixed

- Kept the inline picker open on a "no tasks found here" screen that lists the
  files it looked for, closed with enter or esc; before, the shell prompt redraw
  erased the error the run printed. Fullscreen runs continue to exit with the
  error.

## [0.3.0] - 2026-10-19

### Changed

- Changed the cargo-make source to read tasks from `Makefile.toml` instead of
  `Cargo.toml`, and skipped the private and disabled tasks the picker cannot run
  directly.
- Renamed the cargo-make value of the `disable` key in the rc file from
  `Cargo.toml` to `Makefile.toml`.

## [0.2.0] - 2026-10-19

### Added

- Added the bash widget: `wtr init bash` prints the integration to evaluate in
  an interactive shell, bound to `ctrl-s` by default and to the same `--key`
  values as `init zsh`. The chosen task runs like a typed line, with prompt,
  history and exit status. Bash 4.3 or later is required.

## [0.1.2] - 2026-10-19

### Added

- Added Linux `.deb` packages holding both binaries to the releases, with `apt
  install` instructions in the README.
- Added an AUR publishing step that pushes the `what-to-run-bin` PKGBUILD,
  skipped with a message while no AUR key is set.
- Documented installing both binaries with mise through the `github:` backend.

## [0.1.1] - 2026-10-19

### Fixed

- Silenced the zsh widget: `eval "$(wtr init zsh)"` no longer prints a greeting
  in every new shell.

## [0.1.0] - 2026-10-19

### Added

- Added the picker: it discovers tasks from `package.json` scripts, `Makefile`
  targets and cargo-make `[tasks]` in `Cargo.toml`, filters them while typing,
  and runs the selection with enter. The picker skips and reports a source that
  fails to parse, and keeps the other tasks listed.
- Detected the package.json runner from the `packageManager` field or a lock
  file, with npm as the fallback.
- Added inline mode with `--inline`, drawing the picker below the prompt while
  fullscreen stays the default, and `--debug-area` drawing a border around the
  managed area.
- Ran the chosen task in place in fullscreen; in inline mode the picker quits
  first and the shell runs the task at the prompt and returns its exit code.
- Built the binary as both `wtr` and `what-to-run`; usage, messages and the
  picker title follow the invoked name.
- Added the `init zsh` subcommand, printing the widget script to evaluate in
  `~/.zshrc`, with `--key` to pick the binding, `ctrl-s` by default, and
  `WTR_BIN` and `WTR_FLAGS` to point at another binary.
- Made the widget fzf-style: enter executes the chosen task through zle, with
  prompt, history and exit status, and tab places the command on the prompt
  without running it.
- Added the rc files `.what-to-run.toml` and
  `$XDG_CONFIG_HOME/what-to-run/config.toml`: `[[tasks]]` adds custom tasks run
  with `sh -c`, with an optional `cwd`; `package_manager` forces the
  package.json runner, and `disable` skips a source.
- Parsed the rc files best-effort, so unknown keys, wrong types and invalid
  entries drop only the offending item, and added per-project overrides under
  `[projects."<path>"]` in the user rc file; the picker honors
  `XDG_CONFIG_HOME` and `XDG_CACHE_HOME` on every platform.
- Opened warnings in the `ctrl+w` modal, where `d` dismisses one for future
  runs.
- Extended the filter to descriptions and command lines: matches rank
  fzf-style with contiguous matches first, and the picker highlights the
  matched characters in each row.
- Showed each row as the command line, the description and the badge, hiding a
  description that duplicates the command of an rc task; the description stays
  readable on the selected row of every theme.
- Added 14 named themes (classic, nord, dracula, tokyo, gruvbox, catppuccin,
  one-dark, monokai, solarized, everforest, kanagawa, rose-pine, system and
  mono) with `--theme` to pin one for a run, `--list-themes` to list them and
  `--preview` to show one.
- Opened the theme picker with `ctrl+t`: you preview each theme live, enter
  keeps the choice and esc restores the previous one; keeping a theme saves it
  to the user rc file, and a transient toast confirms the save.
- Added `--version`, reporting the release tag or the build's git describe
  string.
- Pointed at `wtr` from `what-to-run --help` and from the widget startup message
  when it resolves on PATH.
- Added the Homebrew install channel: tag pushes publish the Linux and Darwin
  archives and update the formula in the `zanza00/homebrew-tap` tap, creating
  the formula on the first release.

[Unreleased]: https://github.com/zanza00/what-to-run/compare/v0.9.0...HEAD
[0.9.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.9.0
[0.8.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.8.0
[0.7.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.7.0
[0.6.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.6.0
[0.5.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.5.0
[0.4.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.4.0
[0.3.1]: https://github.com/zanza00/what-to-run/releases/tag/v0.3.1
[0.3.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.3.0
[0.2.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.2.0
[0.1.2]: https://github.com/zanza00/what-to-run/releases/tag/v0.1.2
[0.1.1]: https://github.com/zanza00/what-to-run/releases/tag/v0.1.1
[0.1.0]: https://github.com/zanza00/what-to-run/releases/tag/v0.1.0
