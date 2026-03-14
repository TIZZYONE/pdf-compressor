#!/bin/bash
# 一键在 Ubuntu 上部署上传服务（端口 22322）
# 用法：在项目根目录执行 ./deploy-upload-server.sh
# 或：bash deploy-upload-server.sh
# 需本机已安装 Go，且能编译 Linux 二进制；或把已编译好的 upload-server 放到当前目录

set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 配置（可按需修改）
SERVICE_NAME="upload-server"
BINARY_NAME="upload-server"
PORT="${UPLOAD_PORT:-22322}"
BASE_DIR="${UPLOAD_BASE_DIR:-/var/lib/upload-server/uploads}"
AUTH_TOKEN="${UPLOAD_AUTH_TOKEN:-}"

if [ -z "$AUTH_TOKEN" ]; then
  echo "请设置环境变量 UPLOAD_AUTH_TOKEN，例如："
  echo "  export UPLOAD_AUTH_TOKEN=your-secret-token"
  echo "  $0"
  exit 1
fi

# 若存在 upload-server 目录则编译
if [ -d "upload-server" ]; then
  echo "正在编译 Linux 二进制..."
  (cd upload-server && GOOS=linux GOARCH=amd64 go build -o "$BINARY_NAME" .)
  BINARY_SRC="upload-server/$BINARY_NAME"
else
  BINARY_SRC="$BINARY_NAME"
fi

if [ ! -f "$BINARY_SRC" ]; then
  echo "未找到可执行文件: $BINARY_SRC"
  exit 1
fi

INSTALL_DIR="/opt/$SERVICE_NAME"
sudo mkdir -p "$INSTALL_DIR"
sudo mkdir -p "$BASE_DIR"
sudo cp "$BINARY_SRC" "$INSTALL_DIR/$BINARY_NAME"
sudo chmod +x "$INSTALL_DIR/$BINARY_NAME"

# systemd 环境变量
ENV_FILE="$INSTALL_DIR/env"
sudo tee "$ENV_FILE" > /dev/null << EOF
UPLOAD_PORT=$PORT
UPLOAD_BASE_DIR=$BASE_DIR
UPLOAD_AUTH_TOKEN=$AUTH_TOKEN
EOF

sudo tee "/etc/systemd/system/${SERVICE_NAME}.service" > /dev/null << EOF
[Unit]
Description=PDF project upload server (port $PORT)
After=network.target

[Service]
Type=simple
WorkingDirectory=$INSTALL_DIR
ExecStart=$INSTALL_DIR/$BINARY_NAME
EnvironmentFile=$INSTALL_DIR/env
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable "$SERVICE_NAME"
sudo systemctl restart "$SERVICE_NAME"

echo "部署完成。"
echo "  二进制: $INSTALL_DIR/$BINARY_NAME"
echo "  上传目录: $BASE_DIR"
echo "  端口: $PORT"
echo "  状态: sudo systemctl status $SERVICE_NAME"
echo "  日志: sudo journalctl -u $SERVICE_NAME -f"
