# 发布前自检清单 · Release Checklist

发布新版本前，逐项核对以下内容，全部勾选后方可 tag 并发布。

## 构建与运行

- [ ] \`make build-windows\` 生成 \`progit.exe\`，在 Windows 10/11 的 PowerShell 中运行无报错
- [ ] \`make build-linux\` 生成 \`progit\`，在 Ubuntu 24.04 的 bash 中运行无报错
- [ ] \`progit --version\` 输出正确版本号
- [ ] \`make test\` 全绿，\`make vet\` 无告警

## 功能验证

- [ ] 首次运行自动生成 \`~/.progit.yaml\`，字段与默认值正确
- [ ] 项目列表能正确展示项目名、相对路径、分支、未提交文件数、最后修改时间
- [ ] 未提交文件数 > 0 显示黄色，干净显示绿色 clean
- [ ] \`↑↓ / j k\` 选择、\`/\` 搜索、\`r\` 刷新均正常
- [ ] \`Enter\` 输出绝对路径到 stdout，配合 wrapper 能真正 cd
- [ ] \`o\` 能唤起编辑器（Windows: code/notepad；Linux: \$EDITOR/vim）
- [ ] \`g\` 能在浏览器打开远程仓库，SSH 地址正确转换为 HTTPS
- [ ] \`d\` 删除有二次确认，确认后目录被移除并自动刷新

## AI 控制台

- [ ] \`Tab\` / \`1\` \`2\` 能正常切换项目面板与 AI 控制台
- [ ] AI 控制台能正确检测已安装的 Claude Code / Codex / DeepSeek Harness（状态、版本、模型）
- [ ] 未安装的助手显示红色 ✗，已安装显示绿色 ✓
- [ ] \`s\` 能在当前选中项目目录启动助手
- [ ] \`w\` 能打开 Harness Web UI（默认 http://127.0.0.1:3080）
- [ ] \`c\` 弹出输入框，提交后展示助手输出
- [ ] Harness ≥ rc.8 时显示子代理 Bundle 与桥接状态；\`i\` 能触发桥接插件安装；\`j\` 显示任务队列数

## 跨平台合规

- [ ] 代码中无硬编码用户路径（grep \`C:\Users\` / \`/home/\` 应为空）
- [ ] 未引入 \`syscall\` / \`golang.org/x/sys/unix\`
- [ ] Windows 下 Git 中文输出无乱码

## 文档与发布物

- [ ] README 徽章、安装命令、wrapper 脚本均可用
- [ ] CHANGELOG / Release Notes 已更新
- [ ] GitHub Release 附带 \`progit.exe\` 与 \`progit\` 双平台产物
