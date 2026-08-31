# 推广文案模板 · Marketing Copy

> 以下文案可直接复制使用，占位链接请替换为实际地址。

---

## V2EX / 掘金 标题

**《我把 Claude Code、Codex 和 DeepSeek Harness 塞进了一个 TUI 里，开源了》**

副标题备选：
- 一个终端面板，管好你所有的本地仓库和 AI 编程助手
- 不用再在三个终端窗口之间反复横跳了

---

## 掘金 / V2EX 正文开头（可续写）

每次想用 AI 写代码，我都要：开一个终端跑 Claude Code、再开一个跑 Codex、然后浏览器还挂着 DeepSeek Harness 的 Web UI。切来切去，光找窗口就耗掉不少精力。

于是我写了 **ProGit** —— 一个 Go 单二进制的 TUI 工具，把"项目导航"和"AI 助手调度"收进同一个面板：

- 左边：扫描本地所有 Git 仓库，实时看分支、未提交状态、最后修改时间，回车直接 cd 过去。
- 右边：自动检测 Claude Code / Codex / DeepSeek Harness 的版本和模型，一键在当前项目目录启动、切模型、装桥接插件。

Windows 和 Linux 原生跨平台，零运行时依赖。AGPL-3.0 开源。

👉 GitHub：https://github.com/Tangmjiu/progit

---

## Twitter / X 线程（5 条）

**1/ 痛点**
> Every time I want to code with AI, I end up juggling 3 terminal windows — Claude Code here, Codex there, DeepSeek Harness in a browser tab. 🤯
> 每次用 AI 写代码，都要在 3 个终端/窗口间反复切换。受够了。

**2/ 解决方案**
> So I built ProGit — a single-binary TUI that unifies project navigation AND all your AI coding assistants in one panel.
> 于是有了 ProGit：一个面板搞定项目导航 + 所有 AI 编程助手。
> [附控制台截图]

**3/ 功能**
> Scan every local git repo (branch, dirty files, last-modified), hit Enter to cd. Flip to the AI panel: detect versions/models, start any assistant in the current project, switch models, install bridges. ⚡
> [附操作动图]

**4/ 安装**
> Cross-platform (Windows + Linux), zero runtime deps, AGPL-3.0 licensed.
>   winget install progit
>   curl -sSL https://raw.githubusercontent.com/Tangmjiu/progit/main/install.sh | bash
> ⭐ https://github.com/Tangmjiu/progit

**5/ 号召**
> It's fully open source. Star it, open an issue, send a PR — and if it saves you time, sponsorship funds team shared favorites, enterprise SSO, and multi-assistant orchestration. 💜
> 开源、可赞助，欢迎 Star / Issue / PR！

---

## 一句话简介（用于 GitHub About / 目录站）

> ProGit —— 可视化项目启动器 + AI 编程助手统一控制台（Claude Code / Codex / DeepSeek Harness），Go TUI，跨平台单二进制。
