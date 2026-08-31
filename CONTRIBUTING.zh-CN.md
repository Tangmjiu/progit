# 贡献指南 · Contributing to ProGit

**其他语言 / Other languages: [English](CONTRIBUTING.md) · [简体中文](CONTRIBUTING.zh-CN.md)**

感谢你考虑为 **ProGit** 做贡献！无论是报告 bug、改进文档、还是提交代码，都非常欢迎。本项目坚持「单模块、易读、易二次开发」，上手成本很低。

> **命名约定**：品牌 / 显示名写作 **ProGit**；命令与二进制为 `progit`（全小写），模块路径、`~/.progit.yaml`、shell wrapper 函数亦同 —— 命令行工具惯例（如品牌 ripgrep、命令 rg）。

## 目录

- [行为准则](#行为准则)
- [我可以怎么参与](#我可以怎么参与)
- [提 Issue](#提-issue)
- [开发环境](#开发环境)
- [项目结构](#项目结构)
- [开发流程](#开发流程)
- [跨平台约束（务必遵守）](#跨平台约束务必遵守)
- [提交规范](#提交规范conventional-commits)
- [Pull Request](#pull-request)
- [DCO 签署](#dco-签署)

## 行为准则

参与本项目即表示你同意遵守友善、尊重、包容的协作原则：对事不对人，欢迎新人提问，不容忍任何骚扰。维护者有权移除不当言论。

## 我可以怎么参与

不会写 Go 也能贡献：

- 🐛 **报告 Bug** —— 见 [提 Issue](#提-issue)。
- 📖 **改进文档** —— 错别字、不清楚的说明、翻译（中/英）都欢迎。
- 💡 **提功能建议** —— 先开一个 Issue 讨论，避免白做。
- 🧑‍💻 **写代码** —— 建议先认领带 `good first issue` / `help wanted` 标签的 Issue。
- ⭐ **点个 Star / 分享** —— 也是实打实的支持。

## 提 Issue

开 Issue 前请先搜索是否已存在。报告 Bug 时请附：

1. **环境**：OS（Windows/Linux）+ 版本、`progit --version` 输出、Go 版本（若源码构建）。
2. **复现步骤**：尽量最小化，一步步写清。
3. **期望 vs 实际**：你以为会发生什么，实际发生了什么。
4. **证据**：终端截图 / 录屏 / `~/.progit.yaml` 内容（脱敏后）。

## 开发环境

- **Go 1.22 或更高版本**（`go version` 确认）
- Git
- 可选：`make`（Windows 可用 Git Bash / WSL / scoop 安装）

克隆并初始化：

```bash
git clone https://github.com/Tangmjiu/progit.git
cd progit
go mod download
```

> 国内网络若拉取依赖超时，设置代理：
> ```bash
> go env -w GOPROXY=https://goproxy.cn,direct
> ```

## 项目结构

| 文件 | 职责 |
| :-- | :-- |
| `main.go` | Bubble Tea 主模型、面板切换、事件循环、渲染、跨平台外部动作 |
| `scanner.go` | 项目扫描、Git 命令并发调用、远程地址归一化、时间格式化 |
| `ai_detector.go` | 检测 Claude Code / Codex / DeepSeek Harness 及桥接状态 |
| `config.go` | 读写 `~/.progit.yaml` 与默认值生成 |
| `i18n.go` | 中英双语文案与 `tr()` 查询 |
| `install.go` | `progit install/uninstall` 自安装与 shell wrapper 注入 |
| `scanner_test.go` | 纯解析函数的单元测试 |

## 开发流程

1. 从 `main` 切出特性分支：`git checkout -b feat/your-feature`
2. 编码，保持中文注释，遵守跨平台约束（见下）
3. 格式化与静态检查：
   ```bash
   make fmt
   make vet
   ```
4. 运行测试（新增逻辑请补测试）：
   ```bash
   make test
   ```
5. 双平台构建验证：
   ```bash
   make build-windows
   make build-linux
   ```

提交前请确保 `fmt` / `vet` / `test` 以及双平台 `build` 全绿。

## 跨平台约束（务必遵守）

ProGit 承诺 Windows / Linux 原生、零运行时依赖，因此：

- 仅用标准库 `os/exec` 调用系统命令；**禁止** `syscall` / `golang.org/x/sys/unix`
- 所有路径用 `filepath.Join`，主目录用 `os.UserHomeDir()`，**严禁硬编码** `C:\Users\` 或 `/home/user`
- Windows 打开程序用 `cmd /c start`，Linux 用 `xdg-open` / `$EDITOR`
- 注意 Windows 下 Git 输出编码，必要时用 `applyUTF8Env` 注入 UTF-8 环境
- 面向用户的新文案走 `i18n.go`，中英两套都要给

## 提交规范（Conventional Commits）

```
feat:     新增 AI 控制台模型切换
fix:      修复 Windows 下编辑器降级逻辑
docs:     更新 README 安装说明
test:     补充 normalizeRemote 用例
refactor: 精简项目表格渲染
chore:    升级依赖 / 构建脚本
```

## Pull Request

- 一个 PR 聚焦一件事，标题用 Conventional Commits 风格，描述写清**动机**与**改动**。
- 关联相关 Issue（`Closes #123`）。
- 确保 CI（fmt / vet / test / 双平台 build）全绿。
- 涉及交互变更请附终端截图或录屏。
- 保持提交历史整洁，必要时 `rebase` / squash。

## DCO 签署

本项目采用 [DCO](https://developercertificate.org/)（开发者原创声明）。每个提交请加 `-s` 附上 Signed-off-by：

```bash
git commit -s -m "feat: ..."
```

这表示你确认拥有该贡献的提交权、并同意以项目的 AGPL-3.0 协议发布。

---

有任何疑问，开一个 [Discussion](https://github.com/Tangmjiu/progit/discussions) 或 Issue 即可。期待你的第一个 PR！
