# Contributing to ProGit

**Read this in other languages: [English](CONTRIBUTING.md) · [简体中文](CONTRIBUTING.zh-CN.md)**

Thanks for considering a contribution to **ProGit**! Bug reports, doc improvements, and code are all welcome. The project deliberately stays a single, readable, easy-to-hack module, so the barrier to entry is low.

> **Naming convention**: the brand / display name is written **ProGit**; the command and binary are `progit` (all lowercase). The module path, `~/.progit.yaml`, and the shell wrapper function follow suit — standard CLI convention (like the brand ripgrep / command rg).

## Table of contents

- [Code of Conduct](#code-of-conduct)
- [Ways to contribute](#ways-to-contribute)
- [Filing issues](#filing-issues)
- [Development setup](#development-setup)
- [Project layout](#project-layout)
- [Development workflow](#development-workflow)
- [Cross-platform constraints (must follow)](#cross-platform-constraints-must-follow)
- [Commit convention](#commit-convention-conventional-commits)
- [Pull requests](#pull-requests)
- [DCO sign-off](#dco-sign-off)

## Code of Conduct

By participating you agree to collaborate kindly, respectfully, and inclusively: focus on the issue not the person, welcome newcomers' questions, and tolerate no harassment. Maintainers may remove inappropriate content. See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Ways to contribute

You don't need to write Go to help:

- 🐛 **Report bugs** — see [Filing issues](#filing-issues).
- 📖 **Improve docs** — typos, unclear wording, translations (EN/ZH) all welcome.
- 💡 **Suggest features** — open an issue to discuss first, so you don't build in vain.
- 🧑‍💻 **Write code** — ideally claim an issue labeled `good first issue` / `help wanted`.
- ⭐ **Star / share** — genuinely helps too.

## Filing issues

Search existing issues first. When reporting a bug, include:

1. **Environment**: OS (Windows/Linux) + version, `progit --version` output, Go version (if building from source).
2. **Steps to reproduce**: minimal, step by step.
3. **Expected vs actual**: what you thought would happen, what actually did.
4. **Evidence**: terminal screenshot / recording / `~/.progit.yaml` contents (redacted).

## Development setup

- **Go 1.22 or newer** (check with `go version`)
- Git
- Optional: `make` (on Windows use Git Bash / WSL / a scoop-installed make)

Clone and initialize:

```bash
git clone https://github.com/Tangmjiu/progit.git
cd progit
go mod download
```

> If dependency downloads time out in your region, set a proxy:
> ```bash
> go env -w GOPROXY=https://goproxy.cn,direct
> ```

## Project layout

| File | Responsibility |
| :-- | :-- |
| `main.go` | Bubble Tea root model, panel switching, event loop, rendering, cross-platform external actions |
| `scanner.go` | repo scanning, concurrent Git command calls, remote URL normalization, time formatting |
| `ai_detector.go` | detects Claude Code / Codex / DeepSeek Harness and bridge status |
| `config.go` | reads/writes `~/.progit.yaml` and generates defaults |
| `i18n.go` | English/Chinese strings and the `tr()` lookup |
| `install.go` | `progit install/uninstall` self-install and shell wrapper injection |
| `scanner_test.go` | unit tests for pure parsing functions |

## Development workflow

1. Branch off `main`: `git checkout -b feat/your-feature`
2. Write code, keep comments clear, follow the cross-platform constraints (below)
3. Format and vet:
   ```bash
   make fmt
   make vet
   ```
4. Run tests (add tests for new logic):
   ```bash
   make test
   ```
5. Verify both platforms build:
   ```bash
   make build-windows
   make build-linux
   ```

Before submitting, make sure `fmt` / `vet` / `test` and both-platform `build` are all green.

## Cross-platform constraints (must follow)

ProGit promises native Windows / Linux with zero runtime dependencies, therefore:

- Only use the standard library `os/exec` to run system commands; **no** `syscall` / `golang.org/x/sys/unix`
- Build all paths with `filepath.Join`, get the home dir via `os.UserHomeDir()`; **never hardcode** `C:\Users\` or `/home/user`
- Open programs with `cmd /c start` on Windows, `xdg-open` / `$EDITOR` on Linux
- Mind Git output encoding on Windows; inject a UTF-8 environment via `applyUTF8Env` where needed
- Route new user-facing strings through `i18n.go` — provide both English and Chinese

## Commit convention (Conventional Commits)

```
feat:     add model switching in the AI console
fix:      fix editor fallback on Windows
docs:     update README install instructions
test:     add normalizeRemote cases
refactor: simplify project table rendering
chore:    bump deps / build scripts
```

## Pull requests

- One PR, one focus. Title in Conventional Commits style; describe the **motivation** and the **change**.
- Link related issues (`Closes #123`).
- Make sure CI (fmt / vet / test / both-platform build) is green.
- Attach a terminal screenshot or recording for interaction changes.
- Keep history clean; `rebase` / squash when appropriate.

## DCO sign-off

This project uses the [DCO](https://developercertificate.org/) (Developer Certificate of Origin). Sign off every commit with `-s`:

```bash
git commit -s -m "feat: ..."
```

This certifies you have the right to submit the contribution and agree to release it under the project's AGPL-3.0 license.

---

Questions? Open a [Discussion](https://github.com/Tangmjiu/progit/discussions) or an issue. Looking forward to your first PR!
