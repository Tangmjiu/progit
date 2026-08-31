package main

// ai_detector.go —— 检测系统中已安装的 AI 编程助手及其版本 / 模型 / 桥接状态。
// 检测手段全部通过标准库 os/exec 执行外部命令，跨平台通用。

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// AITool 描述一个 AI 编程助手的检测结果。
type AITool struct {
	Name      string // 助手名称
	Installed bool   // 是否已安装
	Version   string // 版本号
	Model     string // 当前默认模型（尽力探测）
	Sessions  int    // 会话数（如可读取）
	StartCmd  string // 在项目目录启动它的命令
}

// BridgeStatus 描述 DeepSeek Harness 的子代理桥接安装情况。
type BridgeStatus struct {
	HarnessReady   bool // Harness 是否满足版本要求（>= rc.8）
	SubagentCodex  bool // 是否安装 dsh-subagent-codex
	SubagentClaude bool // 是否安装 dsh-subagent-claude
	Bridges        bool // 是否安装 dsh-bridges
	Jobs           int  // 当前任务队列条数（读取 ~/.dsh/jobs/*.json）
}

// runCmd 执行命令并返回 trim 后的合并输出；出错返回 (输出, false)。
func runCmd(name string, args ...string) (string, bool) {
	cmd := exec.Command(name, args...)
	applyUTF8Env(cmd)
	out, err := cmd.CombinedOutput()
	s := strings.TrimSpace(string(out))
	if err != nil {
		return s, false
	}
	return s, true
}

// firstLine 返回文本的第一行（去空白）。
func firstLine(s string) string {
	for _, ln := range strings.Split(s, "\n") {
		ln = strings.TrimSpace(ln)
		if ln != "" {
			return ln
		}
	}
	return ""
}

// detectClaude 检测 Claude Code。customPath 非空时优先使用该路径。
func detectClaude(customPath string) AITool {
	t := AITool{Name: "Claude Code", StartCmd: "claude"}
	bin := "claude"
	if customPath != "" {
		bin = customPath
		t.StartCmd = customPath
	}

	if out, ok := runCmd(bin, "--version"); ok {
		t.Installed = true
		t.Version = firstLine(out)
	} else if out, ok := runCmd("npm", "list", "-g", "@anthropic-ai/claude-code"); ok && strings.Contains(out, "claude-code") {
		// npm 全局包兜底检测
		t.Installed = true
		t.Version = parseNpmVersion(out, "claude-code")
	}

	if t.Installed {
		t.Model = detectClaudeModel()
	}
	return t
}

// detectClaudeModel 尝试从 ~/.claude/settings.json 或环境变量推断当前模型 / 代理状态。
func detectClaudeModel() string {
	if m := os.Getenv("ANTHROPIC_MODEL"); m != "" {
		return m
	}
	// 检测是否配置了第三方代理（如 OpenPowers 等）
	if os.Getenv("ANTHROPIC_BASE_URL") != "" || os.Getenv("ANTHROPIC_AUTH_TOKEN") != "" {
		return "claude (proxy)"
	}
	home, err := os.UserHomeDir()
	if err == nil {
		data, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
		if err == nil {
			if v := extractJSONString(string(data), "model"); v != "" {
				return v
			}
		}
	}
	return "default"
}

// detectCodex 检测 Codex。
func detectCodex(customPath string) AITool {
	t := AITool{Name: "Codex", StartCmd: "codex"}
	bin := "codex"
	if customPath != "" {
		bin = customPath
		t.StartCmd = customPath
	}

	if out, ok := runCmd(bin, "--version"); ok {
		t.Installed = true
		t.Version = firstLine(out)
	} else if out, ok := runCmd("npm", "list", "-g", "@openai/codex"); ok && strings.Contains(out, "codex") {
		t.Installed = true
		t.Version = parseNpmVersion(out, "codex")
	}

	if t.Installed {
		t.Model = detectCodexModel()
	}
	return t
}

// detectCodexModel 从 ~/.codex/config.toml 读取 model / model_provider 字段。
func detectCodexModel() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "default"
	}
	data, err := os.ReadFile(filepath.Join(home, ".codex", "config.toml"))
	if err != nil {
		return "default"
	}
	model := extractTOMLString(string(data), "model")
	provider := extractTOMLString(string(data), "model_provider")
	switch {
	case model != "" && provider != "":
		return model + " (" + provider + ")"
	case model != "":
		return model
	case provider != "":
		return provider
	default:
		return "default"
	}
}

// detectHarness 检测 DeepSeek Harness。
func detectHarness(customURL string) AITool {
	t := AITool{Name: "DeepSeek Harness", StartCmd: "dsh serve"}
	if out, ok := runCmd("dsh", "--version"); ok {
		t.Installed = true
		t.Version = firstLine(out)
	} else if out, ok := runCmd("npx", "@deepseek-ai/dsh", "--version"); ok {
		t.Installed = true
		t.Version = firstLine(out)
	}
	if t.Installed {
		t.Model = detectHarnessModel()
		t.Sessions = countHarnessJobs()
	}
	return t
}

// detectHarnessModel 从 ~/.dsh 配置尽力读取当前模型（无则 default）。
func detectHarnessModel() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "default"
	}
	for _, name := range []string{"config.json", "config.yaml"} {
		data, err := os.ReadFile(filepath.Join(home, ".dsh", name))
		if err == nil {
			if v := extractJSONString(string(data), "model"); v != "" {
				return v
			}
		}
	}
	return "default"
}

// countHarnessJobs 统计 ~/.dsh/jobs 目录下的 *.json 任务文件数量。
func countHarnessJobs() int {
	home, err := os.UserHomeDir()
	if err != nil {
		return 0
	}
	entries, err := os.ReadDir(filepath.Join(home, ".dsh", "jobs"))
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			n++
		}
	}
	return n
}

// DetectAll 并发检测三大助手，返回结果切片（固定顺序：Claude、Codex、Harness）。
func DetectAll(cfg Config) []AITool {
	// 三个检测互不依赖，可并发；数量少，直接用 channel 收集
	type item struct {
		idx int
		t   AITool
	}
	ch := make(chan item, 3)
	go func() { ch <- item{0, detectClaude(cfg.AI.ClaudePath)} }()
	go func() { ch <- item{1, detectCodex(cfg.AI.CodexPath)} }()
	go func() { ch <- item{2, detectHarness(cfg.AI.HarnessURL)} }()

	tools := make([]AITool, 3)
	for i := 0; i < 3; i++ {
		it := <-ch
		tools[it.idx] = it.t
	}
	return tools
}

// DetectBridges 检测 Harness 子代理桥接状态。
func DetectBridges(harness AITool) BridgeStatus {
	b := BridgeStatus{}
	if !harness.Installed {
		return b
	}
	b.HarnessReady = versionAtLeastRC8(harness.Version)
	b.Jobs = countHarnessJobs()

	if out, ok := runCmd("dsh", "plugin", "list"); ok {
		b.SubagentCodex = strings.Contains(out, "dsh-subagent-codex")
		b.SubagentClaude = strings.Contains(out, "dsh-subagent-claude")
		b.Bridges = strings.Contains(out, "dsh-bridges")
	}
	return b
}

// versionAtLeastRC8 粗略判断版本是否 >= rc.8（用于桥接功能门槛）。
func versionAtLeastRC8(v string) bool {
	v = strings.ToLower(v)
	if !strings.Contains(v, "rc.") {
		// 非 rc 版本（正式版）视为满足
		return !strings.Contains(v, "rc")
	}
	i := strings.Index(v, "rc.")
	num := ""
	for _, c := range v[i+3:] {
		if c >= '0' && c <= '9' {
			num += string(c)
		} else {
			break
		}
	}
	n := 0
	for _, c := range num {
		n = n*10 + int(c-'0')
	}
	return n >= 8
}

// parseNpmVersion 从 npm list 输出里粗略提取形如 pkg@1.2.3 的版本号。
func parseNpmVersion(out, pkgHint string) string {
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(ln, pkgHint) {
			if i := strings.LastIndex(ln, "@"); i >= 0 {
				return "v" + strings.TrimSpace(ln[i+1:])
			}
		}
	}
	return "installed"
}

// extractJSONString 从一段 JSON 文本里粗略取出 "key": "value" 的 value（无需完整解析）。
func extractJSONString(text, key string) string {
	needle := "\"" + key + "\""
	i := strings.Index(text, needle)
	if i < 0 {
		return ""
	}
	rest := text[i+len(needle):]
	c := strings.Index(rest, ":")
	if c < 0 {
		return ""
	}
	rest = rest[c+1:]
	q1 := strings.Index(rest, "\"")
	if q1 < 0 {
		return ""
	}
	rest = rest[q1+1:]
	q2 := strings.Index(rest, "\"")
	if q2 < 0 {
		return ""
	}
	return rest[:q2]
}

// extractTOMLString 从 TOML 文本里取出 key = "value" 的 value。
func extractTOMLString(text, key string) string {
	for _, ln := range strings.Split(text, "\n") {
		ln = strings.TrimSpace(ln)
		if strings.HasPrefix(ln, key) {
			rest := strings.TrimSpace(strings.TrimPrefix(ln, key))
			if !strings.HasPrefix(rest, "=") {
				continue
			}
			rest = strings.TrimSpace(strings.TrimPrefix(rest, "="))
			rest = strings.Trim(rest, "\"'")
			return rest
		}
	}
	return ""
}
