# ProGit

**其他语言 / Other languages: [English](README.md) · [简体中文](README.zh-CN.md)**

> **在终端里秒切本地任意 Git 仓库，并一键在项目目录拉起 AI 编程助手。**
> 一个 Go 单二进制，扫全盘、发现所有仓库、回车即 `cd`；同屏管理 Claude Code / Codex / DeepSeek Harness。

![License](https://img.shields.io/badge/license-AGPL--3.0-38BDF8)
![Go](https://img.shields.io/badge/go-1.22%2B-00ADD8)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux-555)
![i18n](https://img.shields.io/badge/i18n-zh%20%7C%20en-38BDF8)
![Deps](https://img.shields.io/badge/runtime%20deps-0-22C55E)

<p align="center">
  <img src="docs/projects.png" alt="ProGit 项目面板" width="820" />
</p>
<p align="center">
  <img src="docs/onboard.png" alt="ProGit 首次运行引导" width="405" />
  <img src="docs/ai.png" alt="ProGit AI 控制台" width="405" />
</p>

<!-- 想要更生动的展示，可录一段 30s 的 asciinema / GIF 放 docs/demo.gif：
     启动动画 → 全盘发现仓库 → 搜索 → 回车 cd → 切到 AI 控制台启动助手。 -->

## 这是什么

在多仓库、多盘符的机器上，"找到那个项目并 cd 进去"是每天重复几十遍的动作。ProGit 把它压成三步：**开 → 选 → 回车**。

- **不用记路径**：真·递归扫描整个盘，仓库放哪都能被发现（不是预设几个目录）。
- **回车即到位**：选中项目回车，父 shell 直接 `cd` 过去（靠一层自动安装的 shell wrapper）。
- **AI 助手同屏**：自动探测 Claude Code / Codex / DeepSeek Harness 的版本与模型，一键在当前项目目录启动。
- **零负担**：单个二进制，无运行时依赖，Windows / Linux 原生，中英双语，首次运行有引导。

## 快速开始

下载对应平台的二进制（[Releases](https://github.com/Tangmjiu/progit/releases)），三步跑起来：

```bash
# Linux / macOS
chmod +x progit && ./progit install     # 装进 PATH + 配好 shell wrapper
exec $SHELL                              # 重载 shell
progit                                   # 开！首次运行有引导
```

```powershell
# Windows (PowerShell)
.\progit.exe install                    # 装进 PATH + 写入 $PROFILE
# 重开一个终端窗口
progit
```

> 没有二进制？`git clone` 后 `make build` 即可，见[从源码构建](#从源码构建需-go-122)。

## 功能

**项目面板**

- 并发深度递归扫描 Git 仓库：默认扫当前所在盘符（Windows）/ 当前目录（Linux），仓库放哪都能发现；靠剪枝跳过 `node_modules`、缓存与系统目录，整盘扫描通常也仅需一两秒。
- 表格展示：项目名、相对路径、当前分支、未提交文件数（脏黄净绿）、最后修改时间。
- 回车把选中项目的绝对路径打印到 stdout，配合 shell 函数实现 `cd`。
- `o` 打开编辑器，`g` 浏览器打开远程仓库（SSH 地址自动转 HTTPS），`/` 搜索，`d` 删除，`r` 刷新。

**AI 控制台**

- 检测 Claude Code / Codex / DeepSeek Harness 的安装状态、版本、当前模型。
- `s` 在当前项目目录启动助手，`w` 打开 Harness Web UI，`c` 一次性对话（`claude -p` / `codex -p`）。
- Harness 版本 ≥ rc.8 时，额外列出子代理 Bundle（`dsh-subagent-codex`、`dsh-subagent-claude`）与 `dsh-bridges` 桥接状态，`i` 安装桥接插件，`j` 查看任务队列。

## 安装

从 [Releases](https://github.com/Tangmjiu/progit/releases) 下载对应平台的单个二进制，然后运行 `install` 子命令 —— 它会把自己拷进 PATH 并注入 shell wrapper，一步到位：

**Linux**

```bash
chmod +x progit
./progit install       # 拷到 ~/.local/bin 并写入 ~/.bashrc / ~/.zshrc
```

**Windows（PowerShell）**

```powershell
.\progit.exe install   # 拷到 %USERPROFILE%\bin 并写入 PowerShell $PROFILE
```

重开终端后直接输入 `progit` 即可。卸载：`progit uninstall`。

> `install` 做了两件事：① 复制二进制到用户级 bin 目录；② 在 shell 配置里注入一个 `progit` 包装函数。包装函数是必需的 —— TUI 进程无法改变父 shell 的目录，回车时它只把选中项目的绝对路径打印到 stdout，由包装函数接收后执行 `cd`。重复运行 `install` 不会重复写入。

### 从源码构建（需 Go 1.22+）

```bash
git clone https://github.com/Tangmjiu/progit.git
cd progit
make build            # 当前平台
make build-windows    # 交叉编译 -> progit.exe
make build-linux      # 交叉编译 -> progit
./progit install      # 同上，自安装
```

macOS 上同样可以 `go build` 运行，只是未做针对性适配。

### 手动加 wrapper（可选）

若不想用 `install` 自动注入，可手动把包装函数加进 shell 配置：

bash / zsh（`~/.bashrc` 或 `~/.zshrc`）：

```bash
progit() {
  local dir
  dir="$(command progit "$@")" || return
  if [ -d "$dir" ]; then
    cd "$dir" || return
  fi
}
```

PowerShell（`$PROFILE`）：

```powershell
function progit {
    $exe = (Get-Command progit -CommandType Application | Select-Object -First 1).Source
    $dir = & $exe @args
    if ($dir -and (Test-Path $dir -PathType Container)) {
        Set-Location $dir
    }
}
```

`command` 前缀 / `-CommandType Application` 会跳过同名函数直接调可执行文件，因此不会递归。

## 首次运行

第一次启动会播放一段开机动画（logo 逐列点亮 + 仿终端 boot 日志），随后进入引导界面：选择界面语言（English / 简体中文），并展示扫描目录、编辑器、Harness 地址与配置文件路径。`↑↓` 切换语言、`Enter` 确认后写入配置并进入主界面（动画播放中按任意键可跳过）。

是否需要引导由配置里的 `lang` 字段决定：只要没写入过 `lang`（首次运行，或从旧版本升级、配置里没有该字段），就会触发引导；引导完成写入 `lang` 后不再触发。

想重新看引导 / 重新选语言，随时运行：

```bash
progit onboard
```

## 配置

引导完成后在 `~/.progit.yaml` 生成配置：

```yaml
lang: "zh"          # 界面语言：zh 或 en（引导写入，可手动改）
scan_dirs: []       # 扫描根目录；留空 = 自动（见下）。填了则只扫这些目录
max_depth: 0        # 递归深度上限；0 = 内置默认（足以覆盖整盘）
editor: ""          # 留空则自动检测：code / vim / notepad
ai:
  claude_path: ""    # 留空则自动检测（claude 命令或 npm 全局包）
  codex_path: ""
  harness_url: "http://127.0.0.1:3080"
```

### 扫描范围

ProGit 会**真正递归扫描**目录树找出所有 Git 仓库，而不是只看几个预设目录。`scan_dirs` 留空时的默认范围取决于你在哪儿启动：

- **Windows**：扫描**当前工作目录所在盘符的整个盘**。在 `D:\Sourse\x` 下运行 `progit`，就扫整个 `D:`；想扫 E 盘就切到 E 盘任意目录再运行。盘符从当前目录动态取，不写死。
- **Linux**：扫描**当前工作目录**及其子树。

想固定扫某几个目录（而非跟随启动位置），在 `scan_dirs` 里显式写路径即可，支持 `~` 展开：

```yaml
scan_dirs:
  - ~/work
  - D:\\repos
  - /srv/git
```

扫描靠一套剪枝规则跳过 `node_modules`、构建产物、缓存、虚拟环境以及 Windows 系统目录（`Windows`/`Program Files`/`AppData` 等），并对目录遍历并发化，所以整盘扫描通常也只需一两秒。

改 `lang` 字段即可切换语言；删除整个配置文件（或 `progit onboard`）可重新触发引导界面。

## 快捷键

项目面板：

| 按键 | 功能 |
| :-- | :-- |
| `↑ ↓` / `j k` | 选择项目 |
| `Enter` | 打印路径并退出（配合 wrapper 实现 cd） |
| `o` | 用编辑器打开 |
| `g` | 浏览器打开远程仓库 |
| `/` | 搜索 |
| `d` | 删除文件夹（二次确认） |
| `r` | 重新扫描 |
| `Tab` / `1` `2` | 切换面板 |
| `q` / `Ctrl+C` | 退出 |

AI 控制台：

| 按键 | 功能 |
| :-- | :-- |
| `↑ ↓` | 选择助手 |
| `s` | 在当前项目目录启动助手 |
| `w` | 打开 Harness Web UI |
| `c` | 一次性对话 |
| `m` | 模型切换提示 |
| `i` | 安装桥接插件 |
| `j` | 查看 Harness 任务队列 |

## 参与贡献

欢迎任何形式的参与 —— 报告 bug、改进文档、翻译、写代码。请先读 [CONTRIBUTING.zh-CN.md](CONTRIBUTING.zh-CN.md) 与[行为准则](CODE_OF_CONDUCT.zh-CN.md)。快速自检：

```bash
make fmt && make vet && make test
```

新人建议从带 `good first issue` 标签的 Issue 入手。项目结构、跨平台约束、提交规范等细节都在 [CONTRIBUTING.zh-CN.md](CONTRIBUTING.zh-CN.md)。

## 赞助

ProGit 免费开源（AGPL-3.0）。如果它帮到了你，欢迎[请作者喝杯咖啡](SPONSORS.zh-CN.md) ☕ —— 支持微信 / 支付宝。点个 ⭐ 或分享出去同样是极大的鼓励。

## 许可证

[GNU AGPL-3.0](LICENSE) © 2026 ProGit contributors

AGPL-3.0 是 copyleft 协议：任何分发或**通过网络提供服务**的衍生作品，都必须以同样的 AGPL-3.0 协议向用户公开完整源代码。

---

<sub>品牌名写作 <b>ProGit</b>，命令与二进制为 <code>progit</code>（全小写，命令行工具惯例）。Made with Go, Bubble Tea &amp; Lip Gloss.</sub>
