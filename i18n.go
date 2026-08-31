package main

// i18n.go —— 轻量国际化：内置中文(zh)/英文(en)两套文案，运行时按配置切换。
// 通过 tr(key) 取当前语言文案；缺失时回退英文，再回退 key 本身，保证永不崩。

// Lang 语言代码。
type Lang string

const (
	LangZH Lang = "zh"
	LangEN Lang = "en"
)

// currentLang 是全局当前语言，由 setLang 设置（默认英文）。
var currentLang = LangEN

// setLang 切换全局语言；未知值回退英文。
func setLang(l Lang) {
	if l == LangZH || l == LangEN {
		currentLang = l
	} else {
		currentLang = LangEN
	}
}

// dict 保存所有语言的 key -> 文案。
var dict = map[Lang]map[string]string{
	LangEN: {
		"app.tagline":           "git workspace × AI console",
		"tab.projects":          "PROJECTS",
		"tab.ai":                "AI CONSOLE",
		"proj.col.name":         "NAME",
		"proj.col.path":         "PATH",
		"proj.col.branch":       "BRANCH",
		"proj.col.change":       "DIFF",
		"proj.col.mtime":        "MODIFIED",
		"proj.scanning":         "scanning git repos…",
		"proj.scanning.n":       "scanning… %d/%d",
		"proj.empty":            "no git repos found. edit scan_dirs in ~/.progit.yaml",
		"proj.clean":            "clean",
		"time.unknown":          "unknown",
		"time.now":              "just now",
		"time.min":              "%dm ago",
		"time.hour":             "%dh ago",
		"time.day":              "%dd ago",
		"ai.col.name":           "ASSISTANT",
		"ai.col.status":         "STATUS",
		"ai.col.version":        "VERSION",
		"ai.col.model":          "MODEL",
		"ai.col.session":        "SESS",
		"ai.detecting":          "detecting installed AI assistants…",
		"ai.installed":          "ready",
		"ai.missing":            "absent",
		"ai.bridge.title":       "DeepSeek Harness subagent bridge",
		"ai.bridge.jobs":        "%d jobs queued",
		"ai.bridge.na":          "Harness >= rc.8 not detected; bridge unavailable.",
		"status.noproj":         "no project selected",
		"status.aiconsole":      "AI console",
		"overlay.search":        "search",
		"overlay.chat":          "chat",
		"overlay.chat.hint":     "enter: send · esc: cancel",
		"overlay.del":           "delete",
		"overlay.del.hint":      "y: confirm · any: cancel",
		"key.move":              "move",
		"key.enter":             "cd",
		"key.edit":              "edit",
		"key.remote":            "remote",
		"key.search":            "search",
		"key.delete":            "delete",
		"key.refresh":           "refresh",
		"key.switch":            "switch",
		"key.quit":              "quit",
		"key.start":             "start",
		"key.web":               "web",
		"key.chat":              "chat",
		"key.model":             "model",
		"key.bridge":            "bridge",
		"key.jobs":              "jobs",
		"msg.editor.opened":     "opened in editor: %s",
		"msg.remote.opened":     "opened remote: %s",
		"msg.remote.none":       "this project has no remote url",
		"msg.web.opened":        "opened Harness Web UI: %s",
		"msg.ai.notinstalled":   "assistant not installed",
		"msg.ai.started":        "launched %s in a new terminal",
		"msg.chat.request":      "requesting %s…",
		"msg.chat.empty":        "(no output)",
		"msg.chat.unsupported":  "%s does not support one-shot chat",
		"msg.bridge.installing": "installing bridge plugin dsh-subagent-codex…",
		"msg.bridge.nodsh":      "install failed: dsh command not found",
		"msg.jobs.count":        "Harness job queue: %d job(s)",
		"msg.del.cancel":        "delete cancelled",
		"model.codex":           "switch model: edit model_provider in ~/.codex/config.toml",
		"model.claude":          "Claude Code model/proxy is driven by ANTHROPIC_BASE_URL etc.",
		"model.harness":         "switch Harness model in the Web UI or ~/.dsh config",
		"onb.title":             "welcome to ProGit",
		"onb.subtitle":          "a git workspace launcher with an AI assistant console",
		"onb.lang.q":            "select language",
		"onb.lang.hint":         "↑↓ choose · enter confirm",
		"onb.setup.title":       "your setup",
		"onb.setup.scan":        "scan dirs",
		"onb.setup.editor":      "editor",
		"onb.setup.editor.auto": "auto-detect (code/vim/notepad)",
		"onb.setup.scan.auto":   "auto",
		"onb.setup.harness":     "harness url",
		"onb.setup.cfg":         "config file",
		"onb.keys.title":        "keys",
		"onb.start":             "enter: start · q: quit",
		"onb.boot.skip":         "booting… press any key to skip",
		"onb.wrapper":           "tip: add the shell wrapper (see README) so enter can cd for you",
	},
	LangZH: {
		"app.tagline":           "git 工作区 × AI 控制台",
		"tab.projects":          "项目",
		"tab.ai":                "AI 控制台",
		"proj.col.name":         "名称",
		"proj.col.path":         "路径",
		"proj.col.branch":       "分支",
		"proj.col.change":       "变更",
		"proj.col.mtime":        "修改于",
		"proj.scanning":         "正在扫描 git 仓库…",
		"proj.scanning.n":       "扫描中… %d/%d",
		"proj.empty":            "未发现 git 仓库，请编辑 ~/.progit.yaml 的 scan_dirs",
		"proj.clean":            "clean",
		"time.unknown":          "未知",
		"time.now":              "刚刚",
		"time.min":              "%d 分钟前",
		"time.hour":             "%d 小时前",
		"time.day":              "%d 天前",
		"ai.col.name":           "助手",
		"ai.col.status":         "状态",
		"ai.col.version":        "版本",
		"ai.col.model":          "模型",
		"ai.col.session":        "会话",
		"ai.detecting":          "正在检测已安装的 AI 助手…",
		"ai.installed":          "就绪",
		"ai.missing":            "缺失",
		"ai.bridge.title":       "DeepSeek Harness 子代理桥接",
		"ai.bridge.jobs":        "队列 %d 个任务",
		"ai.bridge.na":          "未检测到 Harness >= rc.8，桥接不可用。",
		"status.noproj":         "未选中项目",
		"status.aiconsole":      "AI 控制台",
		"overlay.search":        "搜索",
		"overlay.chat":          "对话",
		"overlay.chat.hint":     "enter 发送 · esc 取消",
		"overlay.del":           "删除",
		"overlay.del.hint":      "y 确认 · 其他键取消",
		"key.move":              "移动",
		"key.enter":             "进入",
		"key.edit":              "编辑",
		"key.remote":            "远程",
		"key.search":            "搜索",
		"key.delete":            "删除",
		"key.refresh":           "刷新",
		"key.switch":            "切换",
		"key.quit":              "退出",
		"key.start":             "启动",
		"key.web":               "网页",
		"key.chat":              "对话",
		"key.model":             "模型",
		"key.bridge":            "桥接",
		"key.jobs":              "队列",
		"msg.editor.opened":     "已在编辑器打开：%s",
		"msg.remote.opened":     "已打开远程：%s",
		"msg.remote.none":       "该项目没有远程地址",
		"msg.web.opened":        "已打开 Harness Web UI：%s",
		"msg.ai.notinstalled":   "该助手未安装",
		"msg.ai.started":        "已在新终端启动 %s",
		"msg.chat.request":      "正在请求 %s…",
		"msg.chat.empty":        "(无输出)",
		"msg.chat.unsupported":  "%s 不支持一次性对话",
		"msg.bridge.installing": "正在安装桥接插件 dsh-subagent-codex…",
		"msg.bridge.nodsh":      "安装失败：未找到 dsh 命令",
		"msg.jobs.count":        "Harness 任务队列：%d 个",
		"msg.del.cancel":        "已取消删除",
		"model.codex":           "切换模型：请编辑 ~/.codex/config.toml 的 model_provider",
		"model.claude":          "Claude Code 模型/代理由 ANTHROPIC_BASE_URL 等环境变量控制",
		"model.harness":         "Harness 模型可在 Web UI 或 ~/.dsh 配置中切换",
		"onb.title":             "欢迎使用 ProGit",
		"onb.subtitle":          "一个带 AI 助手控制台的 git 工作区启动器",
		"onb.lang.q":            "选择语言",
		"onb.lang.hint":         "↑↓ 选择 · enter 确认",
		"onb.setup.title":       "你的配置",
		"onb.setup.scan":        "扫描目录",
		"onb.setup.editor":      "编辑器",
		"onb.setup.editor.auto": "自动检测（code/vim/notepad）",
		"onb.setup.scan.auto":   "自动",
		"onb.setup.harness":     "harness 地址",
		"onb.setup.cfg":         "配置文件",
		"onb.keys.title":        "快捷键",
		"onb.start":             "enter 开始 · q 退出",
		"onb.boot.skip":         "启动中… 按任意键跳过",
		"onb.wrapper":           "提示：加上 shell wrapper（见 README），enter 即可自动 cd",
	},
}

// tr 返回当前语言下 key 对应文案；缺失时回退英文，再回退 key。
func tr(key string) string {
	if m, ok := dict[currentLang]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	if s, ok := dict[LangEN][key]; ok {
		return s
	}
	return key
}
