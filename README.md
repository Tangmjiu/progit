# ProGit

**Read this in other languages: [English](README.md) · [简体中文](README.zh-CN.md)**

> **Jump into any local Git repo from your terminal, and spin up your AI coding assistant right there in the project directory.**
> A single Go binary: scans your whole drive, discovers every repo, `cd`s in on Enter, and manages Claude Code / Codex / DeepSeek Harness in the same panel.

![License](https://img.shields.io/badge/license-AGPL--3.0-38BDF8)
![Go](https://img.shields.io/badge/go-1.22%2B-00ADD8)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux-555)
![i18n](https://img.shields.io/badge/i18n-en%20%7C%20zh-38BDF8)
![Deps](https://img.shields.io/badge/runtime%20deps-0-22C55E)

<p align="center">
  <img src="docs/projects.png" alt="ProGit project panel" width="820" />
</p>
<p align="center">
  <img src="docs/onboard.png" alt="ProGit first-run onboarding" width="405" />
  <img src="docs/ai.png" alt="ProGit AI console" width="405" />
</p>

<!-- Want a livelier demo? Record a 30s asciinema / GIF into docs/demo.gif:
     boot animation -> whole-drive discovery -> search -> Enter to cd -> switch to the AI console. -->

## What is it

On a machine with many repos across many drives, "find that project and cd into it" is something you do dozens of times a day. ProGit collapses it into three steps: **open -> select -> Enter**.

- **No paths to remember** — a real recursive scan of the entire drive; repos are found no matter where they live (not a handful of preset folders).
- **Enter drops you in** — select a project, hit Enter, and your parent shell `cd`s straight there (via a tiny auto-installed shell wrapper).
- **AI assistants on the same screen** — auto-detects the version and model of Claude Code / Codex / DeepSeek Harness, and launches them in the current project directory with one key.
- **Zero baggage** — one binary, no runtime deps, native on Windows / Linux, bilingual (English / 简体中文), with a first-run onboarding.

## Quick start

Download the binary for your platform ([Releases](https://github.com/Tangmjiu/progit/releases)) and get running in three steps:

```bash
# Linux / macOS
chmod +x progit && ./progit install     # install into PATH + set up the shell wrapper
exec $SHELL                              # reload the shell
progit                                   # go! first run shows the onboarding
```

```powershell
# Windows (PowerShell)
.\progit.exe install                    # install into PATH + write to $PROFILE
# open a new terminal window
progit
```

> No binary? `git clone` then `make build`, see [Build from source](#build-from-source-go-122).

## Features

**Project panel**

- Concurrent, deep recursive scan for Git repos: by default scans the current drive (Windows) / current directory (Linux); repos are found wherever they are. Pruning skips `node_modules`, caches, and system directories, so a whole-drive scan usually takes just a second or two.
- Table view: project name, relative path, current branch, uncommitted file count (dirty = amber, clean = green), last modified time.
- Enter prints the selected project's absolute path to stdout; a shell function turns that into a `cd`.
- `o` open in editor, `g` open the remote in a browser (SSH URLs are auto-converted to HTTPS), `/` search, `d` delete, `r` refresh.

**AI console**

- Detects install status, version, and current model of Claude Code / Codex / DeepSeek Harness.
- `s` launch the assistant in the current project directory, `w` open the Harness Web UI, `c` one-shot chat (`claude -p` / `codex -p`).
- When Harness >= rc.8, additionally lists subagent bundles (`dsh-subagent-codex`, `dsh-subagent-claude`) and `dsh-bridges` status; `i` installs the bridge plugin, `j` shows the job queue.

## Install

Download the single binary for your platform from [Releases](https://github.com/Tangmjiu/progit/releases), then run the `install` subcommand — it copies itself into PATH and injects the shell wrapper in one shot:

**Linux**

```bash
chmod +x progit
./progit install       # copies to ~/.local/bin and writes ~/.bashrc / ~/.zshrc
```

**Windows (PowerShell)**

```powershell
.\progit.exe install   # copies to %USERPROFILE%\bin and writes the PowerShell $PROFILE
```

Reopen your terminal and just type `progit`. Uninstall: `progit uninstall`.

> `install` does two things: (1) copy the binary into a user-level bin directory; (2) inject a `progit` wrapper function into your shell config. The wrapper is required — a TUI process cannot change its parent shell's directory, so on Enter it only prints the selected project's absolute path to stdout, and the wrapper receives it and runs `cd`. Running `install` again does not duplicate the block.

### Build from source (Go 1.22+)

```bash
git clone https://github.com/Tangmjiu/progit.git
cd progit
make build            # current platform
make build-windows    # cross-compile -> progit.exe
make build-linux      # cross-compile -> progit
./progit install      # self-install, as above
```

It also runs fine via `go build` on macOS, just without platform-specific tuning.

### Add the wrapper manually (optional)

If you'd rather not use `install` to auto-inject, add the wrapper function to your shell config by hand:

bash / zsh (`~/.bashrc` or `~/.zshrc`):

```bash
progit() {
  local dir
  dir="$(command progit "$@")" || return
  if [ -d "$dir" ]; then
    cd "$dir" || return
  fi
}
```

PowerShell (`$PROFILE`):

```powershell
function progit {
    $exe = (Get-Command progit -CommandType Application | Select-Object -First 1).Source
    $dir = & $exe @args
    if ($dir -and (Test-Path $dir -PathType Container)) {
        Set-Location $dir
    }
}
```

The `command` prefix / `-CommandType Application` skips the same-named function and calls the executable directly, so there's no recursion.

## First run

The first launch plays a boot animation (the logo lights up column by column plus a faux terminal boot log), then enters onboarding: pick the interface language (English / 简体中文) and review the scan directories, editor, Harness URL, and config file path. `↑↓` switches language, `Enter` confirms — it writes the config and enters the main UI (press any key to skip the animation).

Whether onboarding runs is decided by the `lang` field in the config: as long as `lang` was never written (first run, or an upgrade from an older version whose config lacks the field), onboarding triggers; once `lang` is written it won't trigger again.

To replay onboarding / re-pick the language, run any time:

```bash
progit onboard
```

## Configuration

After onboarding, config is generated at `~/.progit.yaml`:

```yaml
lang: "en"          # interface language: en or zh (written by onboarding, editable)
scan_dirs: []       # scan roots; empty = auto (see below). If set, only these are scanned
max_depth: 0        # recursion depth cap; 0 = built-in default (enough to cover a full drive)
editor: ""          # empty = auto-detect: code / vim / notepad
ai:
  claude_path: ""    # empty = auto-detect (claude command or npm global package)
  codex_path: ""
  harness_url: "http://127.0.0.1:3080"
```

### Scan scope

ProGit does a **true recursive scan** of the directory tree to find all Git repos, rather than looking only at a few preset folders. When `scan_dirs` is empty, the default scope depends on where you launch it:

- **Windows**: scans the **entire drive of the current working directory**. Run `progit` under `D:\Sourse\x` and it scans all of `D:`; to scan the E: drive, cd into any directory on E: and run it there. The drive letter is taken dynamically from the current directory — never hardcoded.
- **Linux**: scans the **current working directory** and its subtree.

To scan a fixed set of directories (instead of following the launch location), list paths explicitly in `scan_dirs` — `~` expansion is supported:

```yaml
scan_dirs:
  - ~/work
  - D:\\repos
  - /srv/git
```

Scanning uses a pruning ruleset to skip `node_modules`, build artifacts, caches, virtualenvs, and Windows system directories (`Windows` / `Program Files` / `AppData` etc.), and parallelizes directory traversal — so even a full-drive scan usually takes just a second or two.

Change the `lang` field to switch language; delete the whole config file (or run `progit onboard`) to trigger onboarding again.

## Keybindings

Project panel:

| Key | Action |
| :-- | :-- |
| `↑ ↓` / `j k` | select project |
| `Enter` | print path and exit (wrapper turns it into cd) |
| `o` | open in editor |
| `g` | open remote in browser |
| `/` | search |
| `d` | delete folder (with confirmation) |
| `r` | rescan |
| `Tab` / `1` `2` | switch panel |
| `q` / `Ctrl+C` | quit |

AI console:

| Key | Action |
| :-- | :-- |
| `↑ ↓` | select assistant |
| `s` | launch assistant in current project directory |
| `w` | open Harness Web UI |
| `c` | one-shot chat |
| `m` | model-switch hint |
| `i` | install bridge plugin |
| `j` | view Harness job queue |

## Contributing

All kinds of contributions are welcome — bug reports, doc improvements, translations, code. Please read [CONTRIBUTING.md](CONTRIBUTING.md) and the [Code of Conduct](CODE_OF_CONDUCT.md) first. Quick self-check:

```bash
make fmt && make vet && make test
```

New contributors: start from issues labeled `good first issue`. Project layout, cross-platform constraints, and commit conventions are all in [CONTRIBUTING.md](CONTRIBUTING.md).

## Sponsor

ProGit is free and open source (AGPL-3.0). If it helps you, consider [buying the author a coffee](SPONSORS.md) ☕ — WeChat / Alipay supported. A ⭐ or a share is equally appreciated.

## License

[GNU AGPL-3.0](LICENSE) © 2026 ProGit contributors

AGPL-3.0 is a copyleft license: any distributed derivative — or one **offered as a network service** — must make its complete source available to users under the same AGPL-3.0 terms.

---

<sub>Brand name is written <b>ProGit</b>; the command and binary are <code>progit</code> (all lowercase, per CLI convention). Made with Go, Bubble Tea &amp; Lip Gloss.</sub>
