# Hertz 文件下载功能演示

这个项目演示了如何使用 CloudWeGo Hertz 框架实现完整的文件下载功能，包括基本下载、流式下载和断点续传。

## 功能特性

- ✅ **基本文件下载** - 简单的文件下载功能
- ✅ **流式文件下载** - 适合大文件的流式传输
- ✅ **断点续传下载** - 支持 HTTP Range 请求的断点续传
- ✅ **文件上传** - 用于测试的文件上传功能
- ✅ **文件列表** - 查看可下载文件列表
- ✅ **静态文件服务** - 直接访问文件的静态服务
- ✅ **Web 界面** - 简单的 Web 测试界面

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 运行服务器

```bash
go run main.go
```

服务器将在 `http://localhost:8080` 启动。

### 3. 访问 Web 界面

打开浏览器访问 `http://localhost:8080`，你将看到一个简单的测试界面。

## API 接口

### 文件下载接口

#### 1. 基本文件下载
```
GET /api/files/download/:filename
```
- 简单的文件下载，一次性返回整个文件
- 适合小文件下载

示例：
```bash
curl -O http://localhost:8080/api/files/download/sample.txt
```

#### 2. 流式文件下载
```
GET /api/files/download-stream/:filename
```
- 使用流式传输，适合大文件
- 内存占用更少

示例：
```bash
curl -O http://localhost:8080/api/files/download-stream/sample.txt
```

#### 3. 断点续传下载
```
GET /api/files/download-range/:filename
```
- 支持 HTTP Range 请求
- 可以实现断点续传功能

示例：
```bash
# 下载文件的前100字节
curl -H "Range: bytes=0-99" http://localhost:8080/api/files/download-range/sample.txt

# 从第100字节开始下载
curl -H "Range: bytes=100-" http://localhost:8080/api/files/download-range/sample.txt
```

### 其他接口

#### 4. 文件列表
```
GET /api/files/list
```
返回可下载文件的列表及其信息。

#### 5. 文件上传
```
POST /api/files/upload
```
上传文件到服务器（用于测试）。

#### 6. 静态文件服务
```
GET /static/:filename
```
直接访问文件，浏览器会根据文件类型决定是显示还是下载。

## 使用示例

### 使用 curl 测试

```bash
# 1. 上传测试文件
curl -X POST -F "file=@/path/to/your/file.txt" http://localhost:8080/api/files/upload

# 2. 获取文件列表
curl http://localhost:8080/api/files/list

# 3. 下载文件
curl -O http://localhost:8080/api/files/download/file.txt

# 4. 断点续传测试
curl -H "Range: bytes=0-1023" -o part1.txt http://localhost:8080/api/files/download-range/file.txt
curl -H "Range: bytes=1024-" -o part2.txt http://localhost:8080/api/files/download-range/file.txt
cat part1.txt part2.txt > complete.txt
```

### 使用 wget 测试断点续传

```bash
# wget 支持自动断点续传
wget -c http://localhost:8080/api/files/download-range/large_file.zip
```

## 实现细节

### 1. 基本下载 (`downloadFile`)
- 使用 `ctx.File()` 方法直接发送文件
- 设置适当的 Content-Type 和 Content-Disposition 头
- 适合小文件，简单高效

### 2. 流式下载 (`downloadFileWithStream`)
- 使用 `io.Copy()` 进行流式传输
- 逐块读取和发送文件内容
- 内存占用恒定，适合大文件

### 3. 断点续传 (`downloadFileWithRange`)
- 解析 HTTP Range 头
- 使用 `file.Seek()` 定位到指定位置
- 返回 206 Partial Content 状态码
- 设置 Content-Range 头信息

### 安全考虑

- ✅ 文件路径验证，防止目录遍历攻击
- ✅ 文件存在性检查
- ✅ 错误处理和适当的HTTP状态码
- ✅ Content-Type 自动检测

### 性能优化

- ✅ 流式传输减少内存占用
- ✅ 断点续传减少重复传输
- ✅ 适当的缓冲区大小
- ✅ 静态文件服务支持浏览器缓存

## 项目结构

```
.
├── main.go          # 主程序文件
├── go.mod           # Go 模块文件
├── files/           # 文件存储目录
│   └── sample.txt   # 示例文件
└── README.md        # 项目说明
```

## 依赖

- [CloudWeGo Hertz](https://github.com/cloudwego/hertz) - 高性能 HTTP 框架

## 扩展功能

可以进一步扩展的功能：

1. **认证授权** - 添加用户认证和文件访问权限控制
2. **文件压缩** - 支持文件压缩传输
3. **断点续传优化** - 支持多线程下载
4. **文件缓存** - 添加文件缓存机制
5. **进度监控** - 实时下载进度反馈
6. **文件版本管理** - 支持文件版本控制
7. **CDN 集成** - 与 CDN 服务集成

## 许可证

MIT License