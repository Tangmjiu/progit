// ProGit — terminal git workspace launcher × AI assistant console.
// Copyright (C) 2026 ProGit contributors
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

// main.go —— ProGit 主程序：Bubble Tea 模型、面板切换、事件循环与渲染。
// 定位：项目快速启动器 + AI 编程助手统一控制台。跨平台（Windows / Linux），无 MacOS 依赖。

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// ===================== 面板枚举 =====================

type panel int

const (
	panelProjects panel = iota // 项目列表面板
	panelAI                    // AI 控制台面板
)

// screen 表示当前处于哪个顶层界面。
type screen int

const (
	screenOnboard screen = iota // 首次运行引导界面
	screenMain                  // 主界面（项目 / AI 面板）
)

// ===================== 样式（Lip Gloss 深色主题）=====================
//
// 所有表格列宽以「终端显示宽度」为单位（一个中文字符占 2 格），
// 通过 lipgloss 的 Width() 与 go-runewidth 的 Truncate() 保证中英文混排对齐。

// 配色：终端极客风蓝色主题。主色青蓝，前景冷灰，避免花哨与 emoji，
// 用方块/竖线等 box-drawing 字符与小写标签营造 hacker 质感。
var (
	brand    = lipgloss.Color("#38BDF8") // 主色：亮青蓝
	brandDim = lipgloss.Color("#0EA5E9") // 主色暗：天蓝
	accent   = lipgloss.Color("#22D3EE") // 强调：青
	fg       = lipgloss.Color("#C9D6E3") // 主前景：冷白
	fgMuted  = lipgloss.Color("#7E8CA0") // 次前景
	fgFaint  = lipgloss.Color("#556274") // 提示灰
	line     = lipgloss.Color("#1E2A3A") // 边框/分隔：深蓝灰

	styApp = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(line).
		Padding(0, 1)

	styLogo  = lipgloss.NewStyle().Bold(true).Foreground(brand)
	styTitle = lipgloss.NewStyle().Bold(true).Foreground(brand)
	styBrand = lipgloss.NewStyle().Foreground(fgFaint)

	styHeader = lipgloss.NewStyle().Bold(true).Foreground(fgMuted)
	styRule   = lipgloss.NewStyle().Foreground(line)

	stySelected = lipgloss.NewStyle().Foreground(lipgloss.Color("#04141F")).Background(brand).Bold(true)

	styNormal = lipgloss.NewStyle().Foreground(fg)
	styMutedS = lipgloss.NewStyle().Foreground(fgMuted)

	styDirty = lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")) // 琥珀：有未提交
	styClean = lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E")) // 绿：干净

	styOK   = lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E"))
	styMiss = lipgloss.NewStyle().Foreground(lipgloss.Color("#64748B"))

	styHint      = lipgloss.NewStyle().Foreground(fgFaint)
	styStatusVal = lipgloss.NewStyle().Foreground(fg)
	styAccent    = lipgloss.NewStyle().Foreground(accent)

	styPopup = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(brandDim).
			Foreground(fg).
			Padding(0, 1)

	styTab       = lipgloss.NewStyle().Foreground(fgFaint)
	styTabActive = lipgloss.NewStyle().Foreground(brand).Bold(true)

	styKey = lipgloss.NewStyle().Foreground(brand).Bold(true)
)

// 项目表列宽（显示宽度，单位=终端格）。
const (
	colName    = 22
	colPath    = 28
	colBranch  = 16
	colChange  = 8
	colModTime = 10
)

// AI 表列宽。
const (
	aiName    = 18
	aiStatus  = 10
	aiVersion = 14
	aiModel   = 26
	aiSession = 6
)

// ===================== Bubble Tea 消息类型 =====================

// scanDoneMsg 携带一次扫描完成后的项目列表。
type scanDoneMsg struct{ projects []Project }

// scanProgressMsg 携带扫描进度（已完成 / 总数）。
type scanProgressMsg struct{ done, total int }

// aiDoneMsg 携带 AI 助手检测结果与桥接状态。
type aiDoneMsg struct {
	tools  []AITool
	bridge BridgeStatus
}

// actionResultMsg 携带某次外部动作（chat/install 等）的文本输出，用于底部弹窗。
type actionResultMsg struct{ text string }

// bootTickMsg 驱动首次引导界面的开机动画逐帧推进。
type bootTickMsg struct{}

// 开机动画节奏：每帧间隔与总帧数（帧数决定 logo 点亮 + boot 日志刷出的时长）。
const (
	bootFrameInterval = 55 * time.Millisecond
	bootTotalFrames   = 26 // 超过此帧数动画结束，落定到语言选择
)

// bootLog 是仿终端启动日志（英文固定，boot 气氛用，不随语言切换）。
var bootLog = []string{
	"probe scan_dirs",
	"index git repositories",
	"detect ai assistants",
	"link harness bridge",
	"load ~/.progit.yaml",
}

// bootTickCmd 返回一个定时 tick 命令，推进动画帧。
func bootTickCmd() tea.Cmd {
	return tea.Tick(bootFrameInterval, func(time.Time) tea.Msg { return bootTickMsg{} })
}

// ===================== 主模型 =====================

type model struct {
	cfg    Config
	width  int
	height int

	screen     screen // 顶层界面：引导 / 主界面
	onbLang    int    // 引导界面语言选择光标（0=en, 1=zh）
	firstRun   bool   // 是否首次运行（无配置文件）
	onbBooting bool   // 引导界面：是否正在播放开机动画
	onbFrame   int    // 开机动画帧计数

	active panel

	// 项目面板状态
	projects []Project
	filtered []Project // 搜索过滤后的视图
	cursor   int

	scanning bool
	scanDone int
	scanTot  int

	// 搜索
	searching bool
	query     string

	// 删除确认
	confirmDelete bool

	// AI 面板状态
	aiTools  []AITool
	bridge   BridgeStatus
	aiCursor int
	aiLoaded bool

	// Chat 输入
	chatting  bool
	chatInput string

	// 底部弹窗信息
	popup string

	quitting  bool
	printPath string // 退出时输出到 stdout 的路径（供 shell wrapper cd）
}

func initialModel(cfg Config, firstRun bool) model {
	m := model{
		cfg:      cfg,
		active:   panelProjects,
		scanning: true,
		firstRun: firstRun,
	}
	if firstRun {
		m.screen = screenOnboard
		m.onbBooting = true // 首次进入先播放开机动画
		// 引导默认高亮英文（与 setLang 初始一致）
		m.onbLang = 0
	} else {
		m.screen = screenMain
	}
	return m
}

// ===================== 命令（tea.Cmd）=====================

// scanCmd 执行一次全量项目扫描。
func scanCmd(cfg Config) tea.Cmd {
	return func() tea.Msg {
		projects := ScanAll(cfg.ScanDirs, cfg.MaxDepth, nil)
		// 默认按最后修改时间倒序
		sort.Slice(projects, func(i, j int) bool {
			return projects[i].ModTime.After(projects[j].ModTime)
		})
		return scanDoneMsg{projects: projects}
	}
}

// detectAICmd 执行一次 AI 助手检测。
func detectAICmd(cfg Config) tea.Cmd {
	return func() tea.Msg {
		tools := DetectAll(cfg)
		bridge := DetectBridges(tools[2])
		return aiDoneMsg{tools: tools, bridge: bridge}
	}
}

// chatCmd 以一次性 prompt 模式调用助手（claude -p / codex -p）。
func chatCmd(t AITool, prompt string) tea.Cmd {
	return func() tea.Msg {
		var bin, flag string
		switch {
		case strings.Contains(t.Name, "Claude"):
			bin, flag = "claude", "-p"
		case strings.Contains(t.Name, "Codex"):
			bin, flag = "codex", "-p"
		default:
			return actionResultMsg{text: fmt.Sprintf(tr("msg.chat.unsupported"), t.Name)}
		}
		out, _ := runCmd(bin, flag, prompt)
		if out == "" {
			out = tr("msg.chat.empty")
		}
		return actionResultMsg{text: out}
	}
}

// installBridgeCmd 一键安装 Codex 子代理桥接插件。
func installBridgeCmd() tea.Cmd {
	return func() tea.Msg {
		out, ok := runCmd("dsh", "plugin", "--profile", "web", "add", "@deepseek-ai/dsh-subagent-codex")
		if !ok && out == "" {
			out = tr("msg.bridge.nodsh")
		}
		return actionResultMsg{text: out}
	}
}

func (m model) Init() tea.Cmd {
	// 引导界面不预扫描，待用户确认语言后进入主界面再启动。
	if m.screen == screenOnboard {
		if m.onbBooting {
			return bootTickCmd() // 启动开机动画
		}
		return nil
	}
	// 启动即并发扫描项目 + 检测 AI
	return tea.Batch(scanCmd(m.cfg), detectAICmd(m.cfg))
}

// ===================== Update =====================

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case scanDoneMsg:
		m.scanning = false
		m.projects = msg.projects
		m.applyFilter()
		if m.cursor >= len(m.filtered) {
			m.cursor = max(0, len(m.filtered)-1)
		}
		return m, nil

	case scanProgressMsg:
		m.scanDone, m.scanTot = msg.done, msg.total
		return m, nil

	case bootTickMsg:
		// 仅在引导开机动画阶段推进；到达总帧数后落定到语言选择。
		if m.screen == screenOnboard && m.onbBooting {
			m.onbFrame++
			if m.onbFrame >= bootTotalFrames {
				m.onbBooting = false
				return m, nil
			}
			return m, bootTickCmd()
		}
		return m, nil

	case aiDoneMsg:
		m.aiTools = msg.tools
		m.bridge = msg.bridge
		m.aiLoaded = true
		return m, nil

	case actionResultMsg:
		m.popup = msg.text
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

// handleKey 分发键盘事件；不同子模式（搜索 / 删除确认 / chat）优先拦截。
func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// —— 引导界面 ——
	if m.screen == screenOnboard {
		return m.handleOnboardKey(msg)
	}

	// —— 搜索模式 ——
	if m.searching {
		switch msg.Type {
		case tea.KeyEsc:
			m.searching = false
			m.query = ""
			m.applyFilter()
		case tea.KeyEnter:
			m.searching = false
		case tea.KeyBackspace:
			if len(m.query) > 0 {
				m.query = m.query[:len(m.query)-1]
				m.applyFilter()
			}
		case tea.KeyRunes:
			m.query += string(msg.Runes)
			m.applyFilter()
		}
		return m, nil
	}

	// —— Chat 输入模式 ——
	if m.chatting {
		switch msg.Type {
		case tea.KeyEsc:
			m.chatting = false
			m.chatInput = ""
		case tea.KeyEnter:
			prompt := m.chatInput
			m.chatting = false
			m.chatInput = ""
			if prompt != "" && len(m.aiTools) > 0 {
				m.popup = fmt.Sprintf(tr("msg.chat.request"), m.aiTools[m.aiCursor].Name)
				return m, chatCmd(m.aiTools[m.aiCursor], prompt)
			}
		case tea.KeyBackspace:
			if len(m.chatInput) > 0 {
				m.chatInput = m.chatInput[:len(m.chatInput)-1]
			}
		case tea.KeyRunes:
			m.chatInput += string(msg.Runes)
		}
		return m, nil
	}

	// —— 删除确认模式 ——
	if m.confirmDelete {
		switch msg.String() {
		case "y", "Y":
			m.confirmDelete = false
			return m, m.doDelete()
		default:
			m.confirmDelete = false
			m.popup = tr("msg.del.cancel")
		}
		return m, nil
	}

	// —— 全局按键 ——
	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "tab":
		if m.active == panelProjects {
			m.active = panelAI
		} else {
			m.active = panelProjects
		}
		m.popup = ""
		return m, nil
	case "1":
		m.active = panelProjects
		return m, nil
	case "2":
		m.active = panelAI
		return m, nil
	}

	if m.active == panelProjects {
		return m.handleProjectKey(msg)
	}
	return m.handleAIKey(msg)
}

// handleOnboardKey 处理首次引导界面的按键：开机动画期间任意键跳过；之后选语言 + 确认进入。
func (m model) handleOnboardKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 开机动画播放中：q 退出，其余任意键立即跳过动画。
	if m.onbBooting {
		if s := msg.String(); s == "q" || s == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
		m.onbBooting = false
		return m, nil
	}
	switch msg.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "up", "k", "down", "j", "left", "h", "right", "l", "tab":
		// 两个语言项之间切换
		m.onbLang = 1 - m.onbLang
		if m.onbLang == 1 {
			setLang(LangZH)
		} else {
			setLang(LangEN)
		}
	case "enter":
		// 落盘语言选择，进入主界面，并启动首次扫描与检测
		if m.onbLang == 1 {
			m.cfg.Lang = string(LangZH)
		} else {
			m.cfg.Lang = string(LangEN)
		}
		_ = SaveConfig(m.cfg)
		m.screen = screenMain
		m.scanning = true
		return m, tea.Batch(scanCmd(m.cfg), detectAICmd(m.cfg))
	}
	return m, nil
}

// handleProjectKey 处理项目面板专属按键。
func (m model) handleProjectKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
		}
	case "enter":
		if p := m.current(); p != nil {
			m.quitting = true
			m.printPath = p.AbsPath
			return m, tea.Quit
		}
	case "o":
		if p := m.current(); p != nil {
			openEditor(m.cfg, p.AbsPath)
			m.popup = fmt.Sprintf(tr("msg.editor.opened"), p.Name)
		}
	case "g":
		if p := m.current(); p != nil && p.RemoteURL != "" {
			openBrowser(p.RemoteURL)
			m.popup = fmt.Sprintf(tr("msg.remote.opened"), p.RemoteURL)
		} else {
			m.popup = tr("msg.remote.none")
		}
	case "r":
		m.scanning = true
		return m, scanCmd(m.cfg)
	case "/":
		m.searching = true
		m.query = ""
	case "d":
		if p := m.current(); p != nil {
			m.confirmDelete = true
		}
	}
	return m, nil
}

// handleAIKey 处理 AI 控制台专属按键。
func (m model) handleAIKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 注意：AI 面板导航仅用方向键（j 已被 Job 队列占用）
	switch msg.String() {
	case "up", "k":
		if m.aiCursor > 0 {
			m.aiCursor--
		}
	case "down":
		if m.aiCursor < len(m.aiTools)-1 {
			m.aiCursor++
		}
	case "s":
		if t := m.currentAI(); t != nil && t.Installed {
			dir := ""
			if p := m.current(); p != nil {
				dir = p.AbsPath
			}
			startAssistant(*t, dir)
			m.popup = fmt.Sprintf(tr("msg.ai.started"), t.Name)
		} else {
			m.popup = tr("msg.ai.notinstalled")
		}
	case "w":
		openBrowser(m.cfg.AI.HarnessURL)
		m.popup = fmt.Sprintf(tr("msg.web.opened"), m.cfg.AI.HarnessURL)
	case "c":
		if t := m.currentAI(); t != nil && t.Installed {
			m.chatting = true
			m.chatInput = ""
		} else {
			m.popup = tr("msg.ai.notinstalled")
		}
	case "m":
		m.popup = m.switchModelHint()
	case "i":
		m.popup = tr("msg.bridge.installing")
		return m, installBridgeCmd()
	case "j":
		m.popup = fmt.Sprintf(tr("msg.jobs.count"), m.bridge.Jobs)
	case "r":
		m.aiLoaded = false
		return m, detectAICmd(m.cfg)
	}
	return m, nil
}

// switchModelHint 生成模型切换提示（真实切换需用户编辑配置，避免误改）。
func (m model) switchModelHint() string {
	t := m.currentAI()
	if t == nil {
		return ""
	}
	switch {
	case strings.Contains(t.Name, "Codex"):
		return tr("model.codex")
	case strings.Contains(t.Name, "Claude"):
		return tr("model.claude")
	default:
		return tr("model.harness")
	}
}

// ===================== 辅助方法 =====================

func (m *model) applyFilter() {
	if m.query == "" {
		m.filtered = m.projects
		return
	}
	q := strings.ToLower(m.query)
	var out []Project
	for _, p := range m.projects {
		if strings.Contains(strings.ToLower(p.Name), q) || strings.Contains(strings.ToLower(p.RelPath), q) {
			out = append(out, p)
		}
	}
	m.filtered = out
	if m.cursor >= len(out) {
		m.cursor = max(0, len(out)-1)
	}
}

func (m model) current() *Project {
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		return &m.filtered[m.cursor]
	}
	return nil
}

func (m model) currentAI() *AITool {
	if m.aiCursor >= 0 && m.aiCursor < len(m.aiTools) {
		return &m.aiTools[m.aiCursor]
	}
	return nil
}

// doDelete 删除当前选中项目文件夹（os.RemoveAll）后触发重新扫描。
func (m model) doDelete() tea.Cmd {
	p := m.current()
	if p == nil {
		return nil
	}
	path := p.AbsPath
	return func() tea.Msg {
		_ = os.RemoveAll(path)
		projects := ScanAll(m.cfg.ScanDirs, m.cfg.MaxDepth, nil)
		sort.Slice(projects, func(i, j int) bool {
			return projects[i].ModTime.After(projects[j].ModTime)
		})
		return scanDoneMsg{projects: projects}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ===================== View（渲染）=====================

// viewOnboard 渲染首次运行界面：开机动画（onbBooting）→ 语言选择 + 配置概览。
func (m model) viewOnboard() string {
	// Logo：box-drawing 符号拼出的 ProGit 字标（与 UI 边框同字符族）。
	logo := []string{
		"┌─┐ ┬─┐ ┌─┐ ┌─┐ ┬ ┌┬┐",
		"├─┘ ├┬┘ │ │ │ ┬ │  │ ",
		"┴   ┴└─ └─┘ └─┘ ┴  ┴ ",
	}
	if m.onbBooting {
		return m.viewBoot(logo)
	}

	inner := m.contentWidth()
	var b strings.Builder
	for _, ln := range logo {
		b.WriteString(styLogo.Render(ln))
		b.WriteString("\n")
	}
	b.WriteString(styBrand.Render("  " + tr("onb.subtitle")))
	b.WriteString("\n")
	b.WriteString(styRule.Render(strings.Repeat("─", inner)))
	b.WriteString("\n\n")

	// 语言选择
	b.WriteString(styHeader.Render("  " + tr("onb.lang.q")))
	b.WriteString("\n")
	langs := []struct{ code, label string }{
		{"en", "English"},
		{"zh", "简体中文"},
	}
	for i, l := range langs {
		if i == m.onbLang {
			b.WriteString(stySelected.Render("❯ " + l.label + " (" + l.code + ")"))
		} else {
			b.WriteString(styMutedS.Render("   " + l.label + " (" + l.code + ")"))
		}
		b.WriteString("\n")
	}
	b.WriteString(styHint.Render("  " + tr("onb.lang.hint")))
	b.WriteString("\n\n")

	// 配置概览
	cfgPath, _ := configPath()
	b.WriteString(styHeader.Render("  " + tr("onb.setup.title")))
	b.WriteString("\n")
	editor := m.cfg.Editor
	if editor == "" {
		editor = tr("onb.setup.editor.auto")
	}
	rows := [][2]string{
		{tr("onb.setup.scan"), scanRangeLabel(m.cfg.ScanDirs)},
		{tr("onb.setup.editor"), editor},
		{tr("onb.setup.harness"), m.cfg.AI.HarnessURL},
		{tr("onb.setup.cfg"), cfgPath},
	}
	for _, r := range rows {
		b.WriteString(styAccent.Render("  • ") + styMutedS.Render(cell(r[0], 14)) +
			styNormal.Render(clip(r[1], inner-18, 1)))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(styHint.Render("  " + tr("onb.wrapper")))
	b.WriteString("\n")
	b.WriteString(styRule.Render(strings.Repeat("─", inner)))
	b.WriteString("\n")
	b.WriteString(styAccent.Render("  ❯ ") + styKey.Render(tr("onb.start")))

	return styApp.Render(b.String())
}

// viewBoot 渲染开机动画帧：logo 逐列点亮 + 仿终端 boot 日志逐行刷出。
func (m model) viewBoot(logo []string) string {
	inner := m.contentWidth()
	var b strings.Builder
	f := m.onbFrame

	// 阶段 A（前 9 帧）：logo 按列从左到右点亮，未点亮部分暗显，边缘一个扫描光标。
	const revealFrames = 9
	logoW := runewidth.StringWidth(logo[0])
	reveal := logoW
	if f < revealFrames {
		reveal = logoW * (f + 1) / revealFrames
	}
	blink := (f % 2) == 0
	for _, ln := range logo {
		lit := runewidth.Truncate(ln, reveal, "")
		cursor := ""
		gap := logoW - reveal // 未点亮的显示格数
		if gap > 0 && blink {
			cursor = "▓" // 扫描光标占 1 格
			gap--
		}
		rest := strings.Repeat("·", gap) // 未点亮区域用点阵浮现
		b.WriteString(styLogo.Render(lit) + styAccent.Render(cursor) + styRule.Render(rest))
		b.WriteString("\n")
	}
	b.WriteString(styBrand.Render("  " + tr("onb.subtitle")))
	b.WriteString("\n")
	b.WriteString(styRule.Render(strings.Repeat("─", inner)))
	b.WriteString("\n\n")

	// 阶段 B：logo 点亮后逐行刷出 boot 日志（每 3 帧一行）。
	spin := []string{"|", "/", "-", "\\"}
	shown := 0
	if f > revealFrames {
		shown = (f - revealFrames) / 3
	}
	if shown > len(bootLog) {
		shown = len(bootLog)
	}
	for i := 0; i < shown; i++ {
		b.WriteString(styOK.Render("  [ ok ] ") + styMutedS.Render(bootLog[i]))
		b.WriteString("\n")
	}
	if shown < len(bootLog) {
		s := spin[f%len(spin)]
		b.WriteString(styAccent.Render("  [  "+s+" ] ") + styNormal.Render(bootLog[shown]))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(styHint.Render("  " + tr("onb.boot.skip")))

	return styApp.Render(b.String())
}

// scanRangeLabel 为引导/概览生成"扫描范围"的可读描述：
// 显式配置了 scan_dirs 就列出目录；留空则展示自动模式与实际生效的根。
func scanRangeLabel(scanDirs []string) string {
	if len(scanDirs) > 0 {
		return strings.Join(scanDirs, "  ")
	}
	roots := defaultScanRoots()
	return tr("onb.setup.scan.auto") + " (" + strings.Join(roots, " ") + ")"
}

// contentWidth 返回内容区可用宽度（去掉边框与内边距）。
func (m model) contentWidth() int {
	w := m.width - 4 // 左右边框(2) + 左右内边距(2)
	if w < 60 {
		w = 60
	}
	if w > 120 {
		w = 120
	}
	return w
}

func (m model) View() string {
	if m.quitting {
		return ""
	}
	if m.screen == screenOnboard {
		return m.viewOnboard()
	}

	inner := m.contentWidth()
	var b strings.Builder

	// 顶部品牌行 + 选项卡：极客风记号 + 小写副标题
	brandLine := lipgloss.JoinHorizontal(lipgloss.Left,
		styLogo.Render("▚ ProGit"),
		styBrand.Render("  "+tr("app.tagline")),
	)
	b.WriteString(brandLine)
	b.WriteString("\n")
	b.WriteString(m.renderTabs())
	b.WriteString("\n")
	b.WriteString(styRule.Render(strings.Repeat("─", inner)))
	b.WriteString("\n")

	if m.active == panelProjects {
		b.WriteString(m.viewProjects(inner))
	} else {
		b.WriteString(m.viewAI(inner))
	}

	// 交互覆盖行：搜索 / chat / 删除确认（优先于弹窗）
	overlay := ""
	switch {
	case m.searching:
		overlay = styKey.Render(tr("overlay.search")+" ") + styHint.Render("› ") + m.query + "▏"
	case m.chatting:
		name := ""
		if t := m.currentAI(); t != nil {
			name = t.Name
		}
		overlay = styKey.Render(tr("overlay.chat")+" ") + styMutedS.Render(name+" › ") + m.chatInput + "▏" +
			styHint.Render("   "+tr("overlay.chat.hint"))
	case m.confirmDelete:
		if p := m.current(); p != nil {
			overlay = styDirty.Render(tr("overlay.del")+" ") + p.AbsPath +
				styHint.Render("   "+tr("overlay.del.hint"))
		}
	}

	if overlay != "" {
		b.WriteString("\n")
		b.WriteString(overlay)
		b.WriteString("\n")
	} else if m.popup != "" {
		b.WriteString("\n")
		b.WriteString(styPopup.Width(inner - 2).Render(clip(m.popup, inner-4, 8)))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(m.renderStatusBar(inner))

	// 整体套一层方框
	return styApp.Render(b.String())
}

func (m model) renderTabs() string {
	tabs := []struct {
		key    string
		active bool
	}{
		{tr("tab.projects"), m.active == panelProjects},
		{tr("tab.ai"), m.active == panelAI},
	}
	parts := make([]string, len(tabs))
	for i, t := range tabs {
		n := fmt.Sprintf("%d", i+1)
		if t.active {
			// 极客风：激活项用 [n·LABEL] 方括号包裹并高亮
			parts[i] = styTabActive.Render("[" + n + "·" + t.key + "]")
		} else {
			parts[i] = styTab.Render(" " + n + "·" + t.key + " ")
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Left, parts...)
}

// viewProjects 渲染项目表格。
func (m model) viewProjects(inner int) string {
	var b strings.Builder

	if m.scanning && len(m.filtered) == 0 {
		msg := tr("proj.scanning")
		if m.scanTot > 0 {
			msg = fmt.Sprintf(tr("proj.scanning.n"), m.scanDone, m.scanTot)
		}
		return styMutedS.Render("  " + msg)
	}
	if len(m.filtered) == 0 {
		return styHint.Render("  " + tr("proj.empty"))
	}

	// 表头（小写风格标签见 i18n）
	header := "  " + cell(tr("proj.col.name"), colName) + cell(tr("proj.col.path"), colPath) +
		cell(tr("proj.col.branch"), colBranch) + cell(tr("proj.col.change"), colChange) + cell(tr("proj.col.mtime"), colModTime)
	b.WriteString(styHeader.Render(header))
	b.WriteString("\n")

	for i, p := range m.filtered {
		selected := i == m.cursor
		name := cell(p.Name, colName)
		path := cell(p.RelPath, colPath)
		branch := cell(p.Branch, colBranch)
		mtime := cell(humanizeTime(p.ModTime), colModTime)

		var change string
		if p.Dirty > 0 {
			change = cell(fmt.Sprintf("+%d", p.Dirty), colChange)
		} else {
			change = cell(tr("proj.clean"), colChange)
		}

		if selected {
			rowText := "› " + name + path + branch + change + mtime
			b.WriteString(stySelected.Width(inner).Render(rowText))
		} else {
			row := styNormal.Render("  "+name+path) +
				styMutedS.Render(branch)
			if p.Dirty > 0 {
				row += styDirty.Render(change)
			} else {
				row += styClean.Render(change)
			}
			row += styMutedS.Render(mtime)
			b.WriteString(row)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// viewAI 渲染 AI 控制台。
func (m model) viewAI(inner int) string {
	var b strings.Builder

	if !m.aiLoaded {
		return styMutedS.Render("  " + tr("ai.detecting"))
	}

	header := "  " + cell(tr("ai.col.name"), aiName) + cell(tr("ai.col.status"), aiStatus) +
		cell(tr("ai.col.version"), aiVersion) + cell(tr("ai.col.model"), aiModel) + cell(tr("ai.col.session"), aiSession)
	b.WriteString(styHeader.Render(header))
	b.WriteString("\n")

	for i, t := range m.aiTools {
		selected := i == m.aiCursor
		ver, mod, sess := "—", "—", "—"
		statusText, statusSty, dot := tr("ai.missing"), styMiss, "○ "
		if t.Installed {
			statusText, statusSty, dot = tr("ai.installed"), styOK, "● "
			ver, mod = t.Version, t.Model
			if t.Sessions > 0 {
				sess = fmt.Sprintf("%d", t.Sessions)
			}
		}

		name := cell(t.Name, aiName)
		verC := cell(ver, aiVersion)
		modC := cell(mod, aiModel)
		sessC := cell(sess, aiSession)

		if selected {
			statC := cell(dot+statusText, aiStatus)
			rowText := "› " + name + statC + verC + modC + sessC
			b.WriteString(stySelected.Width(inner).Render(rowText))
		} else {
			statC := statusSty.Render(cell(dot+statusText, aiStatus))
			b.WriteString(styNormal.Render("  "+name) + statC +
				styMutedS.Render(verC+modC+sessC))
		}
		b.WriteString("\n")
	}

	// 桥接状态区
	b.WriteString("\n")
	b.WriteString(styRule.Render(strings.Repeat("┄", inner)))
	b.WriteString("\n")
	b.WriteString(styHeader.Render("  DeepSeek Harness 子代理桥接"))
	b.WriteString("\n")
	if m.bridge.HarnessReady {
		b.WriteString("  " + bridgeItem(m.bridge.SubagentCodex, "subagent-codex") + "   ")
		b.WriteString(bridgeItem(m.bridge.SubagentClaude, "subagent-claude") + "   ")
		b.WriteString(bridgeItem(m.bridge.Bridges, "dsh-bridges") + "\n")
		b.WriteString(styMutedS.Render(fmt.Sprintf("  任务队列 %d 个   ", m.bridge.Jobs)) +
			styHint.Render("j 查看队列 · i 安装桥接"))
		b.WriteString("\n")
	} else {
		b.WriteString(styHint.Render("  未检测到 Harness ≥ rc.8，桥接状态不可用。\n"))
	}
	return b.String()
}

// bridgeItem 渲染一条桥接项（[x]/[ ] 复选框风格 + 名称）。
func bridgeItem(ok bool, name string) string {
	if ok {
		return styOK.Render("[x] ") + styNormal.Render(name)
	}
	return styMiss.Render("[ ] ") + styHint.Render(name)
}

// renderStatusBar 渲染底部状态栏：上行当前上下文，下行快捷键提示。
func (m model) renderStatusBar(inner int) string {
	var context string
	var pairs [][2]string // {按键, 说明}
	if m.active == panelProjects {
		if p := m.current(); p != nil {
			context = p.AbsPath
		} else {
			context = tr("status.noproj")
		}
		pairs = [][2]string{
			{"↑↓", tr("key.move")}, {"↵", tr("key.enter")}, {"o", tr("key.edit")},
			{"g", tr("key.remote")}, {"/", tr("key.search")}, {"d", tr("key.delete")},
			{"r", tr("key.refresh")}, {"⇥", tr("key.switch")}, {"q", tr("key.quit")},
		}
	} else {
		if t := m.currentAI(); t != nil {
			context = t.Name + " · " + t.Model
		} else {
			context = tr("status.aiconsole")
		}
		pairs = [][2]string{
			{"↑↓", tr("key.move")}, {"s", tr("key.start")}, {"w", tr("key.web")},
			{"c", tr("key.chat")}, {"m", tr("key.model")}, {"i", tr("key.bridge")},
			{"j", tr("key.jobs")}, {"⇥", tr("key.switch")}, {"q", tr("key.quit")},
		}
	}

	keys := make([]string, len(pairs))
	for i, p := range pairs {
		keys[i] = styKey.Render(p[0]) + styHint.Render(":"+p[1])
	}

	rule := styRule.Render(strings.Repeat("─", inner))
	ctx := styAccent.Render("❯ ") + styStatusVal.Render(clip(context, inner-2, 1))
	hint := strings.Join(keys, styHint.Render("  "))
	return rule + "\n" + ctx + "\n" + hint
}

// cell 把文本按「显示宽度」填充/截断到 w 格，保证中英文混排列对齐。
// 内容最多占 w-1 格，确保列间始终留 1 格间距；超出时截断并加省略号。
func cell(s string, w int) string {
	limit := w - 1
	if limit < 1 {
		limit = 1
	}
	if runewidth.StringWidth(s) > limit {
		s = runewidth.Truncate(s, limit, "…")
	}
	return runewidth.FillRight(s, w)
}

// clip 按显示宽度截断到 w 格；当 lines>1 时按换行切分保留前若干行。
func clip(s string, w, lines int) string {
	if lines <= 1 {
		return runewidth.Truncate(strings.ReplaceAll(s, "\n", " "), w, "…")
	}
	parts := strings.Split(s, "\n")
	if len(parts) > lines {
		parts = parts[:lines]
	}
	for i := range parts {
		parts[i] = runewidth.Truncate(parts[i], w, "…")
	}
	return strings.Join(parts, "\n")
}

// ===================== 跨平台外部动作 =====================

// openEditor 在项目目录打开编辑器。
// Windows: cmd /c start <editor> . （默认 code，降级 notepad）
// Linux:   $EDITOR .（默认 vim）
func openEditor(cfg Config, dir string) {
	editor := cfg.Editor
	if isWindows() {
		bin := "code"
		if editor != "" {
			bin = editor
		}
		// 先尝试用户指定/code，失败则降级 notepad
		if err := exec.Command("cmd", "/c", "start", "", bin, ".").Start(); err != nil {
			_ = runDetached("cmd", "/c", "start", "", "notepad", dir)
			return
		}
		// start 无法设置工作目录时，直接以目录为参数也可用
		c := exec.Command("cmd", "/c", "start", "", bin, ".")
		c.Dir = dir
		_ = c.Start()
		return
	}
	// Linux
	bin := editor
	if bin == "" {
		bin = os.Getenv("EDITOR")
	}
	if bin == "" {
		bin = "vim"
	}
	c := exec.Command(bin, ".")
	c.Dir = dir
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	_ = c.Start()
}

// openBrowser 在默认浏览器打开 URL。Windows: cmd /c start / Linux: xdg-open。
func openBrowser(url string) {
	if isWindows() {
		_ = runDetached("cmd", "/c", "start", "", url)
		return
	}
	_ = runDetached("xdg-open", url)
}

// startAssistant 在指定目录（新终端窗口）启动 AI 助手。
func startAssistant(t AITool, dir string) {
	parts := strings.Fields(t.StartCmd)
	if len(parts) == 0 {
		return
	}
	if isWindows() {
		// 新开一个 cmd 窗口执行助手命令，/k 保持窗口
		args := append([]string{"/c", "start", "", "cmd", "/k"}, parts...)
		c := exec.Command("cmd", args...)
		if dir != "" {
			c.Dir = dir
		}
		_ = c.Start()
		return
	}
	// Linux：直接在当前终端后台启动（用户可自行接管）
	c := exec.Command(parts[0], parts[1:]...)
	if dir != "" {
		c.Dir = dir
	}
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	_ = c.Start()
}

// runDetached 以脱离方式启动命令（不等待）。
func runDetached(name string, args ...string) error {
	c := exec.Command(name, args...)
	return c.Start()
}

// ===================== 入口 =====================

// version 由构建时 -ldflags "-X main.version=..." 注入。
var version = "0.1.0-dev"

// printUsage 打印命令行用法。
func printUsage() {
	fmt.Println("ProGit " + version + " — git workspace launcher × AI console")
	fmt.Println()
	fmt.Println("usage:")
	fmt.Println("  progit              open the TUI")
	fmt.Println("  progit onboard      replay the first-run guide (boot animation + language)")
	fmt.Println("  progit install      copy binary to PATH and set up the shell wrapper")
	fmt.Println("  progit uninstall    remove the binary and shell wrapper")
	fmt.Println("  progit --version    print version")
	fmt.Println("  progit --help       show this help")
}

func main() {
	// 子命令 / 标志分发（在进入 TUI 之前处理）。
	forceOnboard := false // progit onboard：强制重放引导（演示 / 重新选语言）
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version", "-v", "version":
			fmt.Println("ProGit " + version)
			return
		case "install":
			os.Exit(runInstall())
		case "uninstall":
			os.Exit(runUninstall())
		case "onboard", "setup", "--onboard":
			forceOnboard = true
		case "--help", "-h", "help":
			printUsage()
			return
		}
	}

	cfg, needOnboard, err := LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "load config failed:", err)
		os.Exit(1)
	}
	if forceOnboard {
		needOnboard = true
	}

	// 应用界面语言：已有配置直接生效；未完成引导时默认英文，待引导界面选择。
	if cfg.Lang != "" {
		setLang(Lang(cfg.Lang))
	}

	// Bubble Tea 程序：接管全屏 TUI
	p := tea.NewProgram(initialModel(cfg, needOnboard), tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "程序运行出错:", err)
		os.Exit(1)
	}

	// 退出后，如果用户按 Enter 选中了项目，将绝对路径打印到 stdout，
	// 供 shell wrapper（progit 函数）捕获后执行 cd。
	if fm, ok := finalModel.(model); ok && fm.printPath != "" {
		fmt.Println(fm.printPath)
	}
}
