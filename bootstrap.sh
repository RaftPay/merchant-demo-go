#!/usr/bin/env bash
set -euo pipefail

# ─── 颜色 ───
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

ok()   { echo -e "${GREEN}✔ $1${NC}"; }
warn() { echo -e "${YELLOW}⚠ $1${NC}"; }
fail() { echo -e "${RED}✘ $1${NC}"; exit 1; }

echo "=============================="
echo " RaftPay Go Demo - Bootstrap"
echo "=============================="
echo

# ─── 1. 检查 Go ───
if ! command -v go &>/dev/null; then
    fail "未检测到 Go，请先安装：https://go.dev/dl/"
fi
GO_VER=$(go version | grep -oP 'go\K[0-9]+\.[0-9]+' || go version | sed 's/.*go\([0-9]*\.[0-9]*\).*/\1/')
GO_MAJOR=$(echo "$GO_VER" | cut -d. -f1)
GO_MINOR=$(echo "$GO_VER" | cut -d. -f2)
if [ "$GO_MAJOR" -lt 1 ] || { [ "$GO_MAJOR" -eq 1 ] && [ "$GO_MINOR" -lt 16 ]; }; then
    fail "Go 版本过低: $GO_VER，需要 1.16+"
fi
ok "Go $GO_VER"

# ─── 2. 生成 config.json ───
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
EXAMPLE_FILE="$SCRIPT_DIR/config.example.json"

if [ -f "$CONFIG_FILE" ]; then
    warn "config.json 已存在，跳过生成"
else
    if [ ! -f "$EXAMPLE_FILE" ]; then
        fail "找不到 config.example.json"
    fi
    cp "$EXAMPLE_FILE" "$CONFIG_FILE"
    ok "已从模板生成 config.json，请编辑填入真实凭证"
fi

# ─── 3. 验证编译 ───
cd "$SCRIPT_DIR"
if go build ./...; then
    ok "编译验证通过"
else
    fail "编译失败，请检查代码"
fi

echo
echo -e "${GREEN}环境就绪！${NC}"
echo "  1. 编辑 config.json 填入商户凭证"
echo "  2. 运行示例：cd $SCRIPT_DIR && go run ./example"
echo "  3. 启动回调：cd $SCRIPT_DIR && go run ./callback"
