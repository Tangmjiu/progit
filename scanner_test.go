package main

// scanner_test.go —— 针对 scanner.go 中纯解析函数的单元测试。
// 这些函数不依赖外部 git 进程，可稳定跨平台运行。

import (
	"testing"
	"time"

	"github.com/mattn/go-runewidth"
)

// TestNormalizeRemote 覆盖 SSH / ssh:// / HTTPS 三类远程地址的归一化。
func TestNormalizeRemote(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"git@github.com:user/repo.git", "https://github.com/user/repo"},
		{"git@gitlab.com:group/sub/repo.git", "https://gitlab.com/group/sub/repo"},
		{"ssh://git@github.com/user/repo.git", "https://github.com/user/repo"},
		{"https://github.com/user/repo.git", "https://github.com/user/repo"},
		{"https://github.com/user/repo", "https://github.com/user/repo"},
	}
	for _, c := range cases {
		if got := normalizeRemote(c.in); got != c.want {
			t.Errorf("normalizeRemote(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestHumanizeTime 覆盖人类可读时间的各档位（分别验证中英文文案）。
func TestHumanizeTime(t *testing.T) {
	now := time.Now()

	setLang(LangZH)
	zh := []struct {
		in   time.Time
		want string
	}{
		{time.Time{}, "未知"},
		{now.Add(-30 * time.Second), "刚刚"},
		{now.Add(-5 * time.Minute), "5 分钟前"},
		{now.Add(-3 * time.Hour), "3 小时前"},
		{now.Add(-48 * time.Hour), "2 天前"},
	}
	for _, c := range zh {
		if got := humanizeTime(c.in); got != c.want {
			t.Errorf("zh humanizeTime(%v) = %q, want %q", c.in, got, c.want)
		}
	}

	setLang(LangEN)
	en := []struct {
		in   time.Time
		want string
	}{
		{time.Time{}, "unknown"},
		{now.Add(-30 * time.Second), "just now"},
		{now.Add(-5 * time.Minute), "5m ago"},
		{now.Add(-3 * time.Hour), "3h ago"},
		{now.Add(-48 * time.Hour), "2d ago"},
	}
	for _, c := range en {
		if got := humanizeTime(c.in); got != c.want {
			t.Errorf("en humanizeTime(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestItoa 覆盖不依赖 strconv 的整数转换。
func TestItoa(t *testing.T) {
	cases := map[int]string{0: "0", 7: "7", 42: "42", -13: "-13", 100: "100"}
	for in, want := range cases {
		if got := itoa(in); got != want {
			t.Errorf("itoa(%d) = %q, want %q", in, got, want)
		}
	}
}

// TestCell 覆盖按显示宽度的列填充与截断（中英文对齐）。
func TestCell(t *testing.T) {
	// 短文本右侧补空格到指定显示宽度
	if got := cell("hi", 5); got != "hi   " {
		t.Errorf("cell pad = %q, want %q", got, "hi   ")
	}
	// 超宽英文截断并加省略号，且结果显示宽度等于列宽
	got := cell("abcdefg", 4)
	if runewidth.StringWidth(got) != 4 {
		t.Errorf("cell width = %d, want 4 (%q)", runewidth.StringWidth(got), got)
	}
	// 中文按每字 2 格计宽，填充后显示宽度必须精确等于列宽
	got = cell("项目", 8)
	if runewidth.StringWidth(got) != 8 {
		t.Errorf("cell cjk width = %d, want 8 (%q)", runewidth.StringWidth(got), got)
	}
}

// TestExtractTOMLString 覆盖 Codex config.toml 的字段提取。
func TestExtractTOMLString(t *testing.T) {
	toml := "model = \"gpt-5.4-mini-codex\"\nmodel_provider = \"openai\"\n"
	if got := extractTOMLString(toml, "model_provider"); got != "openai" {
		t.Errorf("model_provider = %q", got)
	}
	if got := extractTOMLString(toml, "model"); got != "gpt-5.4-mini-codex" {
		t.Errorf("model = %q", got)
	}
}

// TestVersionAtLeastRC8 覆盖 Harness 桥接版本门槛判断。
func TestVersionAtLeastRC8(t *testing.T) {
	if !versionAtLeastRC8("rc.8") {
		t.Error("rc.8 应满足门槛")
	}
	if !versionAtLeastRC8("rc.12") {
		t.Error("rc.12 应满足门槛")
	}
	if versionAtLeastRC8("rc.7") {
		t.Error("rc.7 不应满足门槛")
	}
	if !versionAtLeastRC8("1.0.0") {
		t.Error("正式版应满足门槛")
	}
}

// TestI18n 覆盖翻译回退逻辑与语言切换。
func TestI18n(t *testing.T) {
	setLang(LangZH)
	if tr("tab.projects") != "项目" {
		t.Errorf("zh tab.projects = %q", tr("tab.projects"))
	}
	setLang(LangEN)
	if tr("tab.projects") != "PROJECTS" {
		t.Errorf("en tab.projects = %q", tr("tab.projects"))
	}
	// 未知 key 回退为 key 本身
	if tr("no.such.key") != "no.such.key" {
		t.Errorf("fallback = %q", tr("no.such.key"))
	}
	// 未知语言回退英文
	setLang(Lang("fr"))
	if tr("key.quit") != "quit" {
		t.Errorf("unknown lang fallback = %q", tr("key.quit"))
	}
}
