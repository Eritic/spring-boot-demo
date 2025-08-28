#!/bin/bash

# Hertz 文件下载演示运行脚本

echo "🚀 启动 Hertz 文件下载演示..."

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "❌ Go 未安装，请先安装 Go"
    exit 1
fi

# 安装依赖
echo "📦 安装依赖..."
go mod tidy

# 创建文件存储目录
mkdir -p files

# 创建更多测试文件
echo "📄 创建测试文件..."

# 创建一个较大的测试文件（用于测试流式下载和断点续传）
cat > files/large_sample.txt << 'EOF'
这是一个较大的测试文件，用于测试流式下载和断点续传功能。

重复内容开始：
EOF

# 添加重复内容使文件变大
for i in {1..100}; do
    echo "行 $i: 这是重复的测试内容，用于创建一个较大的文件来测试流式下载和断点续传功能。包含中英文内容 Line $i: This is repeated content for testing streaming download and resumable download features." >> files/large_sample.txt
done

# 创建一个二进制测试文件
echo "📋 创建二进制测试文件..."
dd if=/dev/zero of=files/binary_test.dat bs=1024 count=1024 2>/dev/null
echo "✅ 已创建 1MB 二进制测试文件"

# 创建JSON测试文件
cat > files/test_data.json << 'EOF'
{
  "name": "Hertz 文件下载测试",
  "version": "1.0.0",
  "features": [
    "基本文件下载",
    "流式文件下载", 
    "断点续传下载",
    "文件上传",
    "文件列表",
    "静态文件服务"
  ],
  "test_data": {
    "numbers": [1, 2, 3, 4, 5],
    "strings": ["hello", "world", "hertz", "cloudwego"],
    "boolean": true,
    "null_value": null
  }
}
EOF

echo "✅ 测试文件创建完成"

# 启动服务器
echo "🌐 启动服务器..."
echo "访问地址: http://localhost:8080"
echo "按 Ctrl+C 停止服务器"
echo ""

go run main.go