<div align="center">

# What to Run (wtr)

A task picker for the commands you can never remember.

[Install](#install) · [Widget setup](#set-up-the-widget) · [Task sources](#task-sources) · [Configuration](#configuration)

![ctrl-o opens the picker, typing "buld" fuzzy-matches make build, and enter runs it.](docs/images/what-to-run.gif)

</div>

`wtr` finds all the tasks declared in your repository and opens them in a fuzzy
picker from your shell prompt. Because the shell executes the command itself,
your environment, prefix variables, and command history stay intact.

| Key or scope | What it does |
| --- | --- |
| `ctrl-o` | Opens the inline picker below your prompt (`ctrl+f` toggles fullscreen). |
| `enter` / `tab` | Runs the task in your shell (keeping `ABC=1` prefixes), or places it on the prompt. |
| 16 sources | Reads Node, Make, Task, Just, Rust, Deno, mise, PHP, and Python files with no config. |
| `ctrl+t` & TOML | Previews 14 themes live and loads custom `[[tasks]]` or overrides from the rc files. |

## Install

With [Homebrew](https://brew.sh/) on macOS or Linux:

```sh
brew install zanza00/tap/what-to-run
```

With [WinGet](https://github.com/microsoft/winget-cli) on Windows:

```powershell
winget install zanza00.WhatToRun
```

With [mise](https://mise.jdx.dev/) on macOS or Linux:

```sh
mise use -g github:zanza00/what-to-run
```

For npm, Nix, apt, dnf, pacman, Scoop, and release archives, see
[Installation](docs/install.md).

## Set up the widget

Add the line for your shell to its rc file, then start a new shell (or `source`
the file in your current session):

```sh
# zsh: ~/.zshrc
eval "$(wtr init zsh)"
```

```sh
# bash 4.3 or later: ~/.bashrc
eval "$(wtr init bash)"
```

```powershell
# PowerShell 5.1 or 7+, in $PROFILE
wtr init powershell | Out-String | Invoke-Expression
```

Press `ctrl-o` to open the widget. See [Widget setup](docs/widget.md) for custom
key bindings and direct runs without the widget.

## Task sources

`wtr` discovers tasks from 16 built-in sources:

- `package.json`
- `Makefile`
- `Taskfile.yml`
- `justfile`
- `Makefile.toml`
- Cargo aliases (`.cargo/config`)
- `devbox.json`
- `composer.json`
- `deno.json`
- `mise.toml`
- Poe tasks (`pyproject.toml`)
- PDM scripts (`pyproject.toml`)
- taskipy tasks (`pyproject.toml`)
- Hatch scripts (`pyproject.toml`)
- tox environments (`tox.ini`)
- Pipenv scripts (`Pipfile`)

See [Task sources](docs/task-sources.md) for the source IDs, commands, and
discovery rules.

## Configuration

Two optional TOML rc files add custom tasks, override the Node package manager,
and disable sources. The global file also stores per-directory overrides and the
UI theme. See [Configuration](docs/config.md) for the schema, precedence rules,
and the `ctrl+t` theme picker.

## Inspiration

[television](https://github.com/alexpasmantier/television),
[fzf](https://github.com/junegunn/fzf), and
[lazygit](https://github.com/jesseduffield/lazygit) inspired `wtr`.

## License

[MIT](LICENSE)
