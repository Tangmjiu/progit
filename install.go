package main

// install.go —— 自安装子命令：progit install / progit uninstall（品牌名 ProGit，命令名 progit）。
// install：把当前可执行文件复制到用户 PATH 下的 bin 目录，并把 shell wrapper
//          注入 bash/zsh 或 PowerShell 配置文件，让回车能真正 cd。
// uninstall：移除已安装的二进制并从配置文件中删除 wrapper 段。
// 全程仅用标准库，跨平台（Windows / Linux），路径一律 os.UserHomeDir + filepath.Join。

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// wrapper 段的包裹标记：注入/卸载时据此定位，保证可重复执行不重复追加。
const (
	wrapMarkBegin = "# >>> progit shell wrapper >>>"
	wrapMarkEnd   = "# <<< progit shell wrapper <<<"
)

// installBinDir 返回本平台推荐的可执行文件安装目录。
// Windows: %USERPROFILE%\bin   Linux: ~/.local/bin
func installBinDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if isWindows() {
		return filepath.Join(home, "bin"), nil
	}
	return filepath.Join(home, ".local", "bin"), nil
}

// binName 返回目标二进制文件名（Windows 带 .exe）。
func binName() string {
	if isWindows() {
		return "progit.exe"
	}
	return "progit"
}

// bashWrapper / pwshWrapper 是注入到用户配置文件里的 wrapper 函数体（含包裹标记）。
func bashWrapper() string {
	return wrapMarkBegin + "\n" +
		"progit() {\n" +
		"  local dir\n" +
		"  dir=\"$(command progit \"$@\")\" || return\n" +
		"  if [ -d \"$dir\" ]; then\n" +
		"    cd \"$dir\" || return\n" +
		"  fi\n" +
		"}\n" +
		"export PATH=\"$HOME/.local/bin:$PATH\"\n" +
		wrapMarkEnd + "\n"
}

func pwshWrapper() string {
	return wrapMarkBegin + "\n" +
		"function progit {\n" +
		"    $exe = (Get-Command progit -CommandType Application | Select-Object -First 1).Source\n" +
		"    $dir = & $exe @args\n" +
		"    if ($dir -and (Test-Path $dir -PathType Container)) {\n" +
		"        Set-Location $dir\n" +
		"    }\n" +
		"}\n" +
		wrapMarkEnd + "\n"
}

// copyFile 复制 src 到 dst（覆盖），保留可执行权限。
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// targetProfiles 返回本平台需要注入 wrapper 的配置文件路径列表（存在的优先，否则给默认）。
func targetProfiles() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	if isWindows() {
		// PowerShell 7 与 Windows PowerShell 5 的 profile 路径不同，两个都尝试。
		docs := filepath.Join(home, "Documents")
		return []string{
			filepath.Join(docs, "PowerShell", "Microsoft.PowerShell_profile.ps1"),
			filepath.Join(docs, "WindowsPowerShell", "Microsoft.PowerShell_profile.ps1"),
		}
	}
	// Linux：bashrc + zshrc（存在哪个写哪个；都不存在则至少写 bashrc）
	var out []string
	for _, name := range []string{".bashrc", ".zshrc"} {
		out = append(out, filepath.Join(home, name))
	}
	return out
}

// injectWrapper 把 wrapper 段幂等写入 profile：已存在则替换，否则追加。
func injectWrapper(profile, wrapper string) error {
	if err := os.MkdirAll(filepath.Dir(profile), 0o755); err != nil {
		return err
	}
	existing, _ := os.ReadFile(profile)
	content := stripWrapper(string(existing))
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += wrapper
	return os.WriteFile(profile, []byte(content), 0o644)
}

// stripWrapper 从文本中删除 begin/end 之间（含标记行）的 wrapper 段。
func stripWrapper(text string) string {
	if !strings.Contains(text, wrapMarkBegin) {
		return text
	}
	var out []string
	skip := false
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		ln := sc.Text()
		if strings.TrimSpace(ln) == wrapMarkBegin {
			skip = true
			continue
		}
		if strings.TrimSpace(ln) == wrapMarkEnd {
			skip = false
			continue
		}
		if !skip {
			out = append(out, ln)
		}
	}
	res := strings.Join(out, "\n")
	return strings.TrimRight(res, "\n") + "\n"
}

// runInstall 执行自安装：复制二进制 + 注入 wrapper，并打印后续提示。
func runInstall() int {
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot locate current executable:", err)
		return 1
	}
	self, _ = filepath.EvalSymlinks(self)

	binDir, err := installBinDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot resolve home dir:", err)
		return 1
	}
	dst := filepath.Join(binDir, binName())

	// 若正从目标位置运行（如已安装后再次 install），跳过自我复制。
	if !sameFile(self, dst) {
		if err := copyFile(self, dst); err != nil {
			fmt.Fprintln(os.Stderr, "copy binary failed:", err)
			return 1
		}
	}
	fmt.Println("✓ installed binary  ->", dst)

	// 注入 wrapper
	wrapper := bashWrapper()
	if isWindows() {
		wrapper = pwshWrapper()
	}
	var injected []string
	for _, p := range targetProfiles() {
		// Linux 上只写已存在的 profile；都不存在则退回第一个（bashrc）。
		if !isWindows() {
			if _, err := os.Stat(p); err != nil {
				continue
			}
		}
		if err := injectWrapper(p, wrapper); err == nil {
			injected = append(injected, p)
		}
	}
	if len(injected) == 0 {
		// 一个都没写成（Linux 无任何 rc 文件）——兜底写默认 bashrc。
		if def := targetProfiles(); len(def) > 0 {
			if err := injectWrapper(def[0], wrapper); err == nil {
				injected = append(injected, def[0])
			}
		}
	}
	for _, p := range injected {
		fmt.Println("✓ shell wrapper     ->", p)
	}

	fmt.Println()
	fmt.Println("done. restart your terminal (or source the profile above), then run: progit")
	if isWindows() {
		fmt.Println("note: if 'progit' is not found, add", binDir, "to your PATH.")
	} else {
		fmt.Println("note: the wrapper adds ~/.local/bin to PATH automatically.")
	}
	return 0
}

// runUninstall 执行卸载：删除已安装二进制 + 移除 wrapper 段。
func runUninstall() int {
	binDir, err := installBinDir()
	if err == nil {
		dst := filepath.Join(binDir, binName())
		if err := os.Remove(dst); err == nil {
			fmt.Println("✓ removed binary    ->", dst)
		}
	}
	for _, p := range targetProfiles() {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if !strings.Contains(string(data), wrapMarkBegin) {
			continue
		}
		cleaned := stripWrapper(string(data))
		if err := os.WriteFile(p, []byte(cleaned), 0o644); err == nil {
			fmt.Println("✓ removed wrapper   ->", p)
		}
	}
	fmt.Println()
	fmt.Println("uninstalled. restart your terminal to drop the progit function.")
	return 0
}

// sameFile 判断两个路径是否指向同一个文件（比较绝对路径）。
func sameFile(a, b string) bool {
	aa, e1 := filepath.Abs(a)
	bb, e2 := filepath.Abs(b)
	if e1 != nil || e2 != nil {
		return false
	}
	return strings.EqualFold(aa, bb)
}
