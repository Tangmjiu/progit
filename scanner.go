package main

// scanner.go —— 项目扫描与 Git 信息采集。
// 使用 Goroutine + sync.WaitGroup 并发采集各仓库的 Git 元数据，提升大目录下的响应速度。
// 所有系统命令仅通过标准库 os/exec 调用，禁止 syscall / unix。

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Project 描述一个被识别的 Git 项目及其展示所需的元数据。
type Project struct {
	Name      string    // 文件夹名称
	AbsPath   string    // 绝对路径
	RelPath   string    // 相对于其扫描根目录的相对路径
	Branch    string    // 当前分支，失败为 N/A
	Dirty     int       // 未提交（含未跟踪）文件数
	ModTime   time.Time // .git 目录的最后修改时间
	RemoteURL string    // 远程仓库 origin 的 URL（已转为 HTTPS 形式）
}

// pruneDirs 是遍历时直接跳过的目录名集合（不下钻）：依赖/构建产物、缓存、
// 各语言虚拟环境，以及整盘扫描会遇到的系统与噪音目录。比较不区分大小写。
var pruneDirs = map[string]bool{
	// 依赖 / 构建产物
	"node_modules": true, "vendor": true, "bower_components": true,
	"target": true, "build": true, "dist": true, "out": true,
	"bin": true, "obj": true, "pkg": true,
	".next": true, ".nuxt": true, ".svelte-kit": true, ".angular": true,
	".gradle": true, ".m2": true, ".cargo": true, ".rustup": true,
	// 缓存 / 临时
	".cache": true, "cache": true, "tmp": true, "temp": true,
	"__pycache__": true, ".pytest_cache": true, ".mypy_cache": true, ".ruff_cache": true,
	// 虚拟环境
	".venv": true, "venv": true, "env": true, ".tox": true, "site-packages": true,
	// IDE / 平台元数据
	".idea": true, ".vscode": true, ".vs": true,
	"pods": true, "deriveddata": true, ".terraform": true,
	// Windows 系统 / 用户噪音（整盘扫描时命中）
	"windows": true, "$recycle.bin": true, "system volume information": true,
	"programdata": true, "program files": true, "program files (x86)": true,
	"appdata": true, "$windows.~bt": true, "$windows.~ws": true, "recovery": true,
	"perflogs": true, "msocache": true, "config.msi": true,
	// Linux 系统目录（root 落在类系统路径时兜底）
	"proc": true, "sys": true, "dev": true, "run": true,
}

// shouldPrune 判断目录名是否应跳过（依赖/系统/缓存等）。统一小写比较；
// 额外跳过以 . 开头的隐藏目录（仓库极少置于隐藏目录内；.git 已在下钻前单独处理）。
func shouldPrune(name string) bool {
	if pruneDirs[strings.ToLower(name)] {
		return true
	}
	if strings.HasPrefix(name, ".") && name != "." && name != ".." {
		return true
	}
	return false
}

// findGitReposDeep 从 root 深度并发查找 Git 仓库（含 .git 子目录的文件夹）。
//   - 命中一个仓库后不再深入其内部，避免把子模块 / vendor 里的仓库当作独立项目。
//   - 通过 pruneDirs 剪枝跳过依赖/系统/缓存目录，使整盘扫描仍然可行。
//   - 目录遍历本身并发化（有界 worker），maxDepth 作为安全上限防止极端深树。
//   - 不跟随符号链接目录，规避环路与越权。
func findGitReposDeep(root string, maxDepth int) []string {
	rootClean := filepath.Clean(root)
	info, err := os.Stat(rootClean)
	if err != nil || !info.IsDir() {
		return nil
	}

	var (
		repos []string
		mu    sync.Mutex
		wg    sync.WaitGroup
	)
	// 有界并发：限制同时遍历目录的 goroutine 数，避免整盘扫描 fork 爆炸。
	sem := make(chan struct{}, 32)

	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		defer wg.Done()

		// 该目录自身是否为 Git 仓库：命中即记录且不再下钻。
		if gi, err := os.Stat(filepath.Join(dir, ".git")); err == nil && gi.IsDir() {
			mu.Lock()
			repos = append(repos, dir)
			mu.Unlock()
			return
		}
		if depth >= maxDepth {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return // 权限不足等：静默跳过
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if e.Type()&os.ModeSymlink != 0 {
				continue // 跳过符号链接目录，防环路/越权
			}
			name := e.Name()
			if shouldPrune(name) {
				continue
			}
			child := filepath.Join(dir, name)
			wg.Add(1)
			// 有额度就并发，否则同步递归（防阻塞与死锁）。
			select {
			case sem <- struct{}{}:
				go func(c string, d int) {
					defer func() { <-sem }()
					walk(c, d)
				}(child, depth+1)
			default:
				walk(child, depth+1)
			}
		}
	}

	wg.Add(1)
	walk(rootClean, 0)
	wg.Wait()
	return repos
}

// defaultScanRoots 返回未显式配置 scan_dirs 时的默认扫描根。
// Windows：当前工作目录所在盘符的根（在 D:\Sourse\x 启动 → 扫 D 盘根）。
// Linux：卷根不可移植，退化为当前工作目录本身。
// 全程从 os.Getwd 动态取，绝不硬编码任何盘符。
func defaultScanRoots() []string {
	cwd, err := os.Getwd()
	if err != nil || cwd == "" {
		if home, herr := os.UserHomeDir(); herr == nil {
			return []string{home}
		}
		return []string{"."}
	}
	if isWindows() {
		if vol := filepath.VolumeName(cwd); vol != "" {
			return []string{vol + string(filepath.Separator)}
		}
	}
	return []string{cwd}
}

// gitOutput 在指定仓库目录执行 git 命令并返回去除首尾空白的标准输出。
// 出错时返回空字符串（调用方据此降级）。
func gitOutput(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	// Windows 下强制 UTF-8 输出，规避 GBK 乱码
	applyUTF8Env(cmd)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// applyUTF8Env 为命令注入使 Git / 终端使用 UTF-8 的环境变量，缓解 Windows 下的编码乱码。
func applyUTF8Env(cmd *exec.Cmd) {
	env := os.Environ()
	// LC_ALL / LANG 影响 Git 输出编码；Windows 与 Linux 均可安全设置
	env = append(env, "LC_ALL=C.UTF-8", "LANG=C.UTF-8")
	cmd.Env = env
}

// collectProject 采集单个仓库的分支、脏文件数、修改时间与远程地址。
func collectProject(absPath, root string) Project {
	name := filepath.Base(absPath)
	rel, err := filepath.Rel(root, absPath)
	if err != nil {
		rel = name
	}

	p := Project{
		Name:    name,
		AbsPath: absPath,
		RelPath: rel,
		Branch:  "N/A",
	}

	// 当前分支
	if b := gitOutput(absPath, "branch", "--show-current"); b != "" {
		p.Branch = b
	}

	// 未提交文件数：git status --porcelain 每行一个变更（跨平台，无需 wc/find）
	if s := gitOutput(absPath, "status", "--porcelain"); s != "" {
		lines := strings.Split(s, "\n")
		count := 0
		for _, ln := range lines {
			if strings.TrimSpace(ln) != "" {
				count++
			}
		}
		p.Dirty = count
	}

	// .git 目录修改时间
	if gi, err := os.Stat(filepath.Join(absPath, ".git")); err == nil {
		p.ModTime = gi.ModTime()
	}

	// 远程地址并归一化为 HTTPS
	if u := gitOutput(absPath, "remote", "get-url", "origin"); u != "" {
		p.RemoteURL = normalizeRemote(u)
	}

	return p
}

// normalizeRemote 将 SSH 形式的 Git 远程地址转换为可在浏览器打开的 HTTPS 地址。
// 例：git@github.com:user/repo.git -> https://github.com/user/repo
func normalizeRemote(url string) string {
	url = strings.TrimSpace(url)
	url = strings.TrimSuffix(url, ".git")

	// scp 形式：git@host:path
	if strings.HasPrefix(url, "git@") {
		rest := strings.TrimPrefix(url, "git@")
		if i := strings.Index(rest, ":"); i >= 0 {
			host := rest[:i]
			path := rest[i+1:]
			return "https://" + host + "/" + path
		}
	}
	// ssh://git@host/path
	if strings.HasPrefix(url, "ssh://") {
		rest := strings.TrimPrefix(url, "ssh://")
		rest = strings.TrimPrefix(rest, "git@")
		return "https://" + rest
	}
	return url
}

// ScanAll 并发扫描 Git 仓库并返回项目切片。
// scanDirs 为空时，扫描"当前工作目录所在盘符"（Windows）/ 当前目录（Linux）——
// 即 defaultScanRoots()；非空时按配置逐个深扫。
// maxDepth<=0 时使用一个足够大的默认上限，实现"整盘深扫"。
// progress 回调用于向 TUI 汇报 "已完成/总数"（可为 nil）。
func ScanAll(scanDirs []string, maxDepth int, progress func(done, total int)) []Project {
	roots := scanDirs
	if len(roots) == 0 {
		roots = defaultScanRoots()
	}
	if maxDepth <= 0 {
		maxDepth = 40 // 安全上限；配合剪枝足以覆盖整盘而不至无限深
	}

	// 深度并发发现所有仓库路径，并记录其所属根目录（用于相对路径展示）。
	type repoRef struct {
		abs  string
		root string
	}
	var refs []repoRef
	seen := make(map[string]bool) // 去重：多个根可能覆盖同一仓库
	for _, root := range roots {
		expanded := expandHome(root)
		for _, r := range findGitReposDeep(expanded, maxDepth) {
			if seen[r] {
				continue
			}
			seen[r] = true
			refs = append(refs, repoRef{abs: r, root: expanded})
		}
	}

	total := len(refs)
	results := make([]Project, total)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0

	// 限制并发度，避免同时 fork 出过多 git 进程
	sem := make(chan struct{}, 8)

	for i, ref := range refs {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, rr repoRef) {
			defer wg.Done()
			defer func() { <-sem }()
			results[idx] = collectProject(rr.abs, rr.root)
			mu.Lock()
			done++
			if progress != nil {
				progress(done, total)
			}
			mu.Unlock()
		}(i, ref)
	}
	wg.Wait()
	return results
}

// expandHome 将以 ~ 开头的路径展开为用户主目录下的绝对路径。
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(p, "~"), string(filepath.Separator)))
		}
	}
	return p
}

// humanizeTime 将时间格式化为人类可读的相对时间；文案随当前语言切换。
func humanizeTime(t time.Time) string {
	if t.IsZero() {
		return tr("time.unknown")
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return tr("time.now")
	case d < time.Hour:
		return fmt.Sprintf(tr("time.min"), int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf(tr("time.hour"), int(d.Hours()))
	default:
		return fmt.Sprintf(tr("time.day"), int(d.Hours()/24))
	}
}

// itoa 是一个不依赖 strconv 的简单整数转字符串（保持文件自洽，减少 import 面）。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// isWindows 报告当前是否运行于 Windows。
func isWindows() bool {
	return runtime.GOOS == "windows"
}
