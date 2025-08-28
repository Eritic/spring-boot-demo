#!/bin/bash

# 文件下载功能测试脚本

SERVER_URL="http://localhost:8080"
TEST_DIR="download_test"

echo "🧪 Hertz 文件下载功能测试"
echo "================================"

# 创建测试目录
mkdir -p $TEST_DIR
cd $TEST_DIR

echo "📋 1. 测试文件列表接口..."
curl -s "$SERVER_URL/api/files/list" | jq '.' || echo "请安装 jq 以格式化 JSON 输出"
echo ""

echo "📥 2. 测试基本文件下载..."
curl -o "basic_download.txt" "$SERVER_URL/api/files/download/sample.txt"
if [ -f "basic_download.txt" ]; then
    echo "✅ 基本下载成功，文件大小: $(wc -c < basic_download.txt) 字节"
else
    echo "❌ 基本下载失败"
fi
echo ""

echo "🌊 3. 测试流式文件下载..."
curl -o "stream_download.txt" "$SERVER_URL/api/files/download-stream/sample.txt"
if [ -f "stream_download.txt" ]; then
    echo "✅ 流式下载成功，文件大小: $(wc -c < stream_download.txt) 字节"
else
    echo "❌ 流式下载失败"
fi
echo ""

echo "🔄 4. 测试断点续传下载..."
# 下载文件的前一半
curl -H "Range: bytes=0-49" -o "part1.txt" "$SERVER_URL/api/files/download-range/sample.txt"
# 下载文件的后一半
curl -H "Range: bytes=50-" -o "part2.txt" "$SERVER_URL/api/files/download-range/sample.txt"
# 合并文件
cat part1.txt part2.txt > "range_download.txt"

if [ -f "range_download.txt" ]; then
    echo "✅ 断点续传下载成功，文件大小: $(wc -c < range_download.txt) 字节"
    
    # 验证文件完整性
    if cmp -s "basic_download.txt" "range_download.txt"; then
        echo "✅ 断点续传文件完整性验证通过"
    else
        echo "❌ 断点续传文件完整性验证失败"
    fi
else
    echo "❌ 断点续传下载失败"
fi
echo ""

echo "📊 5. 测试大文件下载..."
if curl -s "$SERVER_URL/api/files/list" | grep -q "large_sample.txt"; then
    echo "开始下载大文件..."
    time curl -o "large_file_download.txt" "$SERVER_URL/api/files/download-stream/large_sample.txt"
    if [ -f "large_file_download.txt" ]; then
        echo "✅ 大文件下载成功，文件大小: $(wc -c < large_file_download.txt) 字节"
    else
        echo "❌ 大文件下载失败"
    fi
else
    echo "⚠️  大文件不存在，跳过测试"
fi
echo ""

echo "🧾 6. 测试不同文件类型..."
# 测试JSON文件
curl -o "json_download.json" "$SERVER_URL/api/files/download/test_data.json"
if [ -f "json_download.json" ]; then
    echo "✅ JSON 文件下载成功"
else
    echo "❌ JSON 文件下载失败"
fi

# 测试二进制文件
if curl -s "$SERVER_URL/api/files/list" | grep -q "binary_test.dat"; then
    curl -o "binary_download.dat" "$SERVER_URL/api/files/download/binary_test.dat"
    if [ -f "binary_download.dat" ]; then
        echo "✅ 二进制文件下载成功，文件大小: $(wc -c < binary_download.dat) 字节"
    else
        echo "❌ 二进制文件下载失败"
    fi
else
    echo "⚠️  二进制文件不存在，跳过测试"
fi
echo ""

echo "❌ 7. 测试错误处理..."
# 测试不存在的文件
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "$SERVER_URL/api/files/download/nonexistent.txt")
if [ "$HTTP_CODE" = "404" ]; then
    echo "✅ 不存在文件返回 404 错误码"
else
    echo "❌ 不存在文件错误处理异常，返回码: $HTTP_CODE"
fi

# 测试无效的 Range 请求
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -H "Range: bytes=invalid" "$SERVER_URL/api/files/download-range/sample.txt")
if [ "$HTTP_CODE" = "416" ]; then
    echo "✅ 无效 Range 请求返回 416 错误码"
else
    echo "❌ 无效 Range 请求错误处理异常，返回码: $HTTP_CODE"
fi
echo ""

echo "📈 8. 性能测试..."
echo "开始性能测试（下载同一文件10次）..."
start_time=$(date +%s.%N)
for i in {1..10}; do
    curl -s -o "perf_test_$i.txt" "$SERVER_URL/api/files/download/sample.txt"
done
end_time=$(date +%s.%N)
duration=$(echo "$end_time - $start_time" | bc -l)
echo "✅ 10次下载完成，总耗时: ${duration} 秒"
echo ""

echo "🧹 清理临时文件..."
rm -f part1.txt part2.txt perf_test_*.txt

echo "================================"
echo "✅ 测试完成！"
echo ""
echo "下载的测试文件："
ls -la *.txt *.json *.dat 2>/dev/null || echo "没有下载的文件"

cd ..