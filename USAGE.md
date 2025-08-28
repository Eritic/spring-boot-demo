# 快速使用指南

## 1. 启动服务器

```bash
# 方式一：使用运行脚本（推荐）
./run.sh

# 方式二：直接运行
go mod tidy
go run main.go
```

服务器启动后访问：http://localhost:8080

## 2. 使用 Web 界面

打开浏览器访问 http://localhost:8080，可以：
- 上传测试文件
- 查看文件列表
- 测试不同的下载方式

## 3. API 测试

```bash
# 获取文件列表
curl http://localhost:8080/api/files/list

# 上传文件
curl -X POST -F "file=@your_file.txt" http://localhost:8080/api/files/upload

# 下载文件（三种方式）
curl -O http://localhost:8080/api/files/download/sample.txt
curl -O http://localhost:8080/api/files/download-stream/sample.txt
curl -O http://localhost:8080/api/files/download-range/sample.txt

# 断点续传示例
curl -H "Range: bytes=0-99" http://localhost:8080/api/files/download-range/sample.txt
```

## 4. 自动化测试

运行完整的功能测试：

```bash
# 先启动服务器（在另一个终端）
./run.sh

# 然后运行测试（在新终端）
./test_download.sh
```

## 5. 文件结构

- `main.go` - 主程序
- `files/` - 文件存储目录
- `run.sh` - 启动脚本
- `test_download.sh` - 测试脚本