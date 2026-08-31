#!/usr/bin/env bash
# install.sh —— ProGit 一键安装脚本（Linux / macOS）
set -euo pipefail

REPO="Tangmjiu/progit"
BIN="progit"
INSTALL_DIR="\${INSTALL_DIR:-\$HOME/.local/bin}"

os="\$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="\$(uname -m)"
case "\$arch" in
  x86_64|amd64) arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
esac

echo "==> 检测平台: \${os}/\${arch}"
mkdir -p "\$INSTALL_DIR"

url="https://github.com/\${REPO}/releases/latest/download/\${BIN}-\${os}-\${arch}"
echo "==> 下载 \$url"
curl -fsSL "\$url" -o "\$INSTALL_DIR/\$BIN"
chmod +x "\$INSTALL_DIR/\$BIN"

echo "==> 已安装到 \$INSTALL_DIR/\$BIN"
echo "请确保 \$INSTALL_DIR 在 PATH 中，并在 shell 配置里添加 progit wrapper 函数（见 README）。"
