package main

// config.go —— 负责 ~/.progit.yaml 配置文件的读写与默认值生成。
// 全部路径均通过 os.UserHomeDir + filepath.Join 构造，保证 Windows / Linux 通用。

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// AIConfig 保存三大 AI 编程助手的可选自定义路径与 Harness Web 地址。
// 留空表示交由 ai_detector.go 自动探测（which / npm 等）。
type AIConfig struct {
	ClaudePath string `yaml:"claude_path"` // Claude Code 可执行文件路径，留空自动检测
	CodexPath  string `yaml:"codex_path"`  // Codex 可执行文件路径，留空自动检测
	HarnessURL string `yaml:"harness_url"` // DeepSeek Harness Web UI 地址
}

// Config 是 ~/.progit.yaml 的完整结构映射。
type Config struct {
	Lang     string   `yaml:"lang"`      // 界面语言：zh / en（首次引导时写入）
	ScanDirs []string `yaml:"scan_dirs"` // 扫描根目录；留空=扫当前盘符(Win)/当前目录(Linux)
	MaxDepth int      `yaml:"max_depth"` // 递归深度上限；<=0 用内置默认(整盘深扫)
	Editor   string   `yaml:"editor"`    // 首选编辑器；留空则自动检测（code/vim/notepad）
	AI       AIConfig `yaml:"ai"`        // AI 助手相关配置
}

// configPath 返回配置文件的绝对路径 ~/.progit.yaml。
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".progit.yaml"), nil
}

// defaultConfig 生成默认配置。
// scan_dirs 默认留空：按"启动时所在盘符/目录"自动决定扫描范围（见 defaultScanRoots）。
func defaultConfig() Config {
	return Config{
		Lang:     "",
		ScanDirs: nil, // 空 = 自动扫当前盘符(Win)/当前目录(Linux)
		MaxDepth: 0,   // 0 = 内置默认深度
		Editor:   "",
		AI: AIConfig{
			ClaudePath: "",
			CodexPath:  "",
			HarnessURL: "http://127.0.0.1:3080",
		},
	}
}

// LoadConfig 读取配置。返回 (配置, 是否需要引导, error)。
// needOnboard 的判定标准是"是否完成过引导"，而非"文件是否存在"：
// 只要配置里没有写入过 lang 字段（值为空），就视为未完成引导 → 触发引导动画。
// 这样既覆盖首次运行（文件不存在），也覆盖旧版本升级（文件在但从未走过引导）。
// 引导流程在用户确认语言后写入 lang 并落盘，从此不再触发。
func LoadConfig() (Config, bool, error) {
	path, err := configPath()
	if err != nil {
		return Config{}, false, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// 文件不存在：首次运行，此时不落盘，待引导确认后再写。
		return defaultConfig(), true, nil
	}
	if err != nil {
		return Config{}, false, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, false, err
	}

	// scan_dirs 留空是合法的（表示"自动扫当前盘符/目录"），故不在此兜底填充。
	if cfg.AI.HarnessURL == "" {
		cfg.AI.HarnessURL = "http://127.0.0.1:3080"
	}

	// lang 为空 = 从未完成引导（含旧版本升级场景）→ 需要引导。
	needOnboard := cfg.Lang == ""
	return cfg, needOnboard, nil
}

// SaveConfig 将配置以 YAML 格式写入 ~/.progit.yaml。
func SaveConfig(cfg Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	// 0644：用户可读写，其他人只读
	return os.WriteFile(path, data, 0o644)
}
