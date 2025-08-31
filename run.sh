#!/bin/sh

OS=$(uname -s)
case "$OS" in
    Linux*)   OS_NAME="linux" ;;
    Darwin*)  OS_NAME="darwin" ;;
    CYGWIN*|MINGW*|MSYS*) OS_NAME="windows" ;;
    *)        OS_NAME="unknown" ;;
esac

ARCH=$(uname -m)
case "$ARCH" in
    x86_64)   ARCH_NAME="amd64" ;;
    aarch64)  ARCH_NAME="arm64" ;;
    arm64)    ARCH_NAME="arm64" ;;
    *)        ARCH_NAME="unknown" ;;
esac

if [ "$OS_NAME" = "unknown" ] || [ "$ARCH_NAME" = "unknown" ]; then
    echo '{"status":false,"error":"지원하지 않는 OS 또는 아키텍처입니다."}'
    exit 1
fi

EXEC="./bin/image-optimizer-${OS_NAME}-${ARCH_NAME}"

$EXEC "$@"