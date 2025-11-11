#!/bin/bash

# 后端静态编译脚本
# 在 CentOS 服务器上执行此脚本进行编译

set -e

echo "=========================================="
echo "开始编译后端（静态编译）"
echo "=========================================="

# 检查是否在正确的目录
if [ ! -f "main.go" ]; then
    echo "错误: 请在 backend 目录下执行此脚本"
    exit 1
fi

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "错误: 未找到 Go，请先安装 Go 1.21+"
    echo ""
    echo "解决方案："
    echo "1. 检查 Go 是否已安装:"
    echo "   ls -la /usr/local/go/bin/go"
    echo ""
    echo "2. 如果已安装但找不到，添加 PATH:"
    echo "   export PATH=\$PATH:/usr/local/go/bin"
    echo "   source /etc/profile"
    echo ""
    echo "3. 如果未安装，请参考 DEPLOYMENT.md 安装 Go"
    echo ""
    echo "4. 验证安装:"
    echo "   go version"
    exit 1
fi

echo "Go 版本: $(go version)"

# 下载依赖
echo ""
echo "正在下载依赖..."
go mod download

# 删除旧的可执行文件
if [ -f "video-system" ]; then
    echo "删除旧的可执行文件..."
    rm -f video-system
fi

# 静态编译
echo ""
echo "开始静态编译..."
echo "编译参数: CGO_ENABLED=0 GOOS=linux GOARCH=amd64"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o video-system main.go

# 检查编译结果
if [ ! -f "video-system" ]; then
    echo "错误: 编译失败，未生成可执行文件"
    exit 1
fi

# 设置执行权限
chmod +x video-system

# 显示编译结果
echo ""
echo "=========================================="
echo "编译完成！"
echo "=========================================="
echo ""
echo "文件信息:"
ls -lh video-system
echo ""
echo "文件类型:"
file video-system
echo ""
echo "检查静态链接:"
ldd video-system 2>&1 | head -1 || echo "静态链接（不依赖系统库）"
echo ""
echo "可执行文件位置: $(pwd)/video-system"
echo ""
echo "测试运行（按 Ctrl+C 停止）:"
echo "  ./video-system"
echo ""

