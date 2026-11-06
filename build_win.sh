#!/bin/bash
# HiDnsLog Windows 构建脚本：前端 + 后端（CGO_ENABLED=0 纯 Go 静态编译）
set -e
cd "$(dirname "$0")"

echo "[1/2] build frontend (web-src)..."
cd web-src
npm install
npm run build
cd ..

echo "[2/2] build backend..."
CGO_ENABLED=0 go build -o HiDnsLog.exe .

echo "Done: $(pwd)/HiDnsLog.exe"
