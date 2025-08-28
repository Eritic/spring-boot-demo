package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

const (
	// 文件存储目录
	fileStorageDir = "./files"
	// 默认端口
	defaultPort = ":8080"
)

func main() {
	// 创建文件存储目录
	if err := os.MkdirAll(fileStorageDir, 0755); err != nil {
		log.Fatalf("Failed to create storage directory: %v", err)
	}

	// 创建 Hertz 服务器
	h := server.Default()

	// 注册路由
	registerRoutes(h)

	// 启动服务器
	fmt.Printf("Server starting on %s\n", defaultPort)
	fmt.Printf("File storage directory: %s\n", fileStorageDir)
	h.Spin()
}

func registerRoutes(h *server.Hertz) {
	// 文件下载相关路由
	fileGroup := h.Group("/api/files")
	{
		fileGroup.GET("/download/:filename", downloadFile)
		fileGroup.GET("/download-stream/:filename", downloadFileWithStream)
		fileGroup.GET("/download-range/:filename", downloadFileWithRange)
		fileGroup.GET("/list", listFiles)
		fileGroup.POST("/upload", uploadFile)
	}

	// 静态文件服务
	h.Static("/static", fileStorageDir)

	// 首页
	h.GET("/", func(c context.Context, ctx *app.RequestContext) {
		ctx.HTML(consts.StatusOK, "text/html; charset=utf-8", getIndexHTML())
	})
}

// downloadFile 基本文件下载
func downloadFile(c context.Context, ctx *app.RequestContext) {
	filename := ctx.Param("filename")
	if filename == "" {
		ctx.JSON(consts.StatusBadRequest, utils.H{
			"error": "filename is required",
		})
		return
	}

	// 构建文件路径
	filePath := filepath.Join(fileStorageDir, filename)

	// 检查文件是否存在
	fileInfo, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		ctx.JSON(consts.StatusNotFound, utils.H{
			"error": "file not found",
		})
		return
	}
	if err != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.H{
			"error": "failed to get file info",
		})
		return
	}

	// 设置响应头
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	ctx.Header("Content-Type", getContentType(filename))
	ctx.Header("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))

	// 发送文件
	ctx.File(filePath)
}

// downloadFileWithStream 流式文件下载（适合大文件）
func downloadFileWithStream(c context.Context, ctx *app.RequestContext) {
	filename := ctx.Param("filename")
	if filename == "" {
		ctx.JSON(consts.StatusBadRequest, utils.H{
			"error": "filename is required",
		})
		return
	}

	filePath := filepath.Join(fileStorageDir, filename)

	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			ctx.JSON(consts.StatusNotFound, utils.H{
				"error": "file not found",
			})
		} else {
			ctx.JSON(consts.StatusInternalServerError, utils.H{
				"error": "failed to open file",
			})
		}
		return
	}
	defer file.Close()

	// 获取文件信息
	fileInfo, err := file.Stat()
	if err != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.H{
			"error": "failed to get file info",
		})
		return
	}

	// 设置响应头
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	ctx.Header("Content-Type", getContentType(filename))
	ctx.Header("Content-Length", strconv.FormatInt(fileInfo.Size(), 10))

	// 流式传输文件
	ctx.SetStatusCode(consts.StatusOK)
	_, err = io.Copy(ctx, file)
	if err != nil {
		log.Printf("Error streaming file: %v", err)
	}
}

// downloadFileWithRange 支持断点续传的文件下载
func downloadFileWithRange(c context.Context, ctx *app.RequestContext) {
	filename := ctx.Param("filename")
	if filename == "" {
		ctx.JSON(consts.StatusBadRequest, utils.H{
			"error": "filename is required",
		})
		return
	}

	filePath := filepath.Join(fileStorageDir, filename)

	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			ctx.JSON(consts.StatusNotFound, utils.H{
				"error": "file not found",
			})
		} else {
			ctx.JSON(consts.StatusInternalServerError, utils.H{
				"error": "failed to open file",
			})
		}
		return
	}
	defer file.Close()

	// 获取文件信息
	fileInfo, err := file.Stat()
	if err != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.H{
			"error": "failed to get file info",
		})
		return
	}

	fileSize := fileInfo.Size()
	
	// 处理 Range 头
	rangeHeader := string(ctx.GetHeader("Range"))
	if rangeHeader == "" {
		// 没有 Range 头，返回整个文件
		ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
		ctx.Header("Content-Type", getContentType(filename))
		ctx.Header("Content-Length", strconv.FormatInt(fileSize, 10))
		ctx.Header("Accept-Ranges", "bytes")
		
		ctx.SetStatusCode(consts.StatusOK)
		io.Copy(ctx, file)
		return
	}

	// 解析 Range 头
	start, end, err := parseRange(rangeHeader, fileSize)
	if err != nil {
		ctx.SetStatusCode(consts.StatusRequestedRangeNotSatisfiable)
		ctx.Header("Content-Range", fmt.Sprintf("bytes */%d", fileSize))
		return
	}

	// 设置文件指针位置
	_, err = file.Seek(start, 0)
	if err != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.H{
			"error": "failed to seek file",
		})
		return
	}

	// 设置响应头
	contentLength := end - start + 1
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	ctx.Header("Content-Type", getContentType(filename))
	ctx.Header("Content-Length", strconv.FormatInt(contentLength, 10))
	ctx.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
	ctx.Header("Accept-Ranges", "bytes")

	// 返回部分内容
	ctx.SetStatusCode(consts.StatusPartialContent)
	
	// 限制读取长度
	limitReader := io.LimitReader(file, contentLength)
	io.Copy(ctx, limitReader)
}

// uploadFile 文件上传（用于测试）
func uploadFile(c context.Context, ctx *app.RequestContext) {
	file, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(consts.StatusBadRequest, utils.H{
			"error": "failed to get file from form",
		})
		return
	}

	// 保存文件
	dst := filepath.Join(fileStorageDir, file.Filename)
	err = ctx.SaveUploadedFile(file, dst)
	if err != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.H{
			"error": "failed to save file",
		})
		return
	}

	ctx.JSON(consts.StatusOK, utils.H{
		"message": "file uploaded successfully",
		"filename": file.Filename,
		"size": file.Size,
	})
}

// listFiles 列出所有文件
func listFiles(c context.Context, ctx *app.RequestContext) {
	files, err := os.ReadDir(fileStorageDir)
	if err != nil {
		ctx.JSON(consts.StatusInternalServerError, utils.H{
			"error": "failed to read directory",
		})
		return
	}

	var fileList []map[string]interface{}
	for _, file := range files {
		if !file.IsDir() {
			info, err := file.Info()
			if err != nil {
				continue
			}
			fileList = append(fileList, map[string]interface{}{
				"name": file.Name(),
				"size": info.Size(),
				"modified": info.ModTime(),
			})
		}
	}

	ctx.JSON(consts.StatusOK, utils.H{
		"files": fileList,
	})
}

// getContentType 根据文件扩展名获取 Content-Type
func getContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return contentType
}

// parseRange 解析 Range 头
func parseRange(rangeHeader string, fileSize int64) (start, end int64, err error) {
	// Range 格式: "bytes=start-end"
	if !strings.HasPrefix(rangeHeader, "bytes=") {
		return 0, 0, fmt.Errorf("invalid range header")
	}

	ranges := strings.TrimPrefix(rangeHeader, "bytes=")
	parts := strings.Split(ranges, "-")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid range format")
	}

	// 解析起始位置
	if parts[0] != "" {
		start, err = strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid start range")
		}
	}

	// 解析结束位置
	if parts[1] != "" {
		end, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid end range")
		}
	} else {
		end = fileSize - 1
	}

	// 验证范围
	if start < 0 || end >= fileSize || start > end {
		return 0, 0, fmt.Errorf("invalid range values")
	}

	return start, end, nil
}

// getIndexHTML 返回一个简单的 HTML 页面用于测试
func getIndexHTML() string {
	return `<!DOCTYPE html>
<html>
<head>
    <title>Hertz File Download Demo</title>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .container { max-width: 800px; margin: 0 auto; }
        .section { margin: 20px 0; padding: 20px; border: 1px solid #ddd; border-radius: 5px; }
        button { padding: 10px 20px; margin: 5px; background: #007cba; color: white; border: none; border-radius: 3px; cursor: pointer; }
        button:hover { background: #005a8a; }
        input[type="file"] { margin: 10px 0; }
        .file-list { margin-top: 10px; }
        .file-item { padding: 5px; border-bottom: 1px solid #eee; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Hertz 文件下载演示</h1>
        
        <div class="section">
            <h2>文件上传</h2>
            <form id="uploadForm" enctype="multipart/form-data">
                <input type="file" id="fileInput" name="file" required>
                <button type="submit">上传文件</button>
            </form>
        </div>

        <div class="section">
            <h2>文件列表</h2>
            <button onclick="loadFiles()">刷新文件列表</button>
            <div id="fileList" class="file-list"></div>
        </div>

        <div class="section">
            <h2>API 接口说明</h2>
            <ul>
                <li><strong>GET /api/files/download/:filename</strong> - 基本文件下载</li>
                <li><strong>GET /api/files/download-stream/:filename</strong> - 流式文件下载</li>
                <li><strong>GET /api/files/download-range/:filename</strong> - 支持断点续传的下载</li>
                <li><strong>GET /api/files/list</strong> - 获取文件列表</li>
                <li><strong>POST /api/files/upload</strong> - 文件上传</li>
                <li><strong>GET /static/:filename</strong> - 静态文件服务</li>
            </ul>
        </div>
    </div>

    <script>
        // 文件上传
        document.getElementById('uploadForm').addEventListener('submit', async (e) => {
            e.preventDefault();
            const formData = new FormData();
            const fileInput = document.getElementById('fileInput');
            formData.append('file', fileInput.files[0]);

            try {
                const response = await fetch('/api/files/upload', {
                    method: 'POST',
                    body: formData
                });
                const result = await response.json();
                alert(result.message || result.error);
                loadFiles();
            } catch (error) {
                alert('上传失败: ' + error.message);
            }
        });

        // 加载文件列表
        async function loadFiles() {
            try {
                const response = await fetch('/api/files/list');
                const result = await response.json();
                const fileList = document.getElementById('fileList');
                
                if (result.files && result.files.length > 0) {
                    fileList.innerHTML = result.files.map(file => 
                        '<div class="file-item">' +
                        '<strong>' + file.name + '</strong> (' + formatBytes(file.size) + ') ' +
                        '<button onclick="downloadFile(\'' + file.name + '\')">普通下载</button>' +
                        '<button onclick="downloadFileStream(\'' + file.name + '\')">流式下载</button>' +
                        '<button onclick="downloadFileRange(\'' + file.name + '\')">断点下载</button>' +
                        '</div>'
                    ).join('');
                } else {
                    fileList.innerHTML = '<p>暂无文件</p>';
                }
            } catch (error) {
                console.error('加载文件列表失败:', error);
            }
        }

        // 下载文件
        function downloadFile(filename) {
            window.open('/api/files/download/' + encodeURIComponent(filename));
        }

        function downloadFileStream(filename) {
            window.open('/api/files/download-stream/' + encodeURIComponent(filename));
        }

        function downloadFileRange(filename) {
            window.open('/api/files/download-range/' + encodeURIComponent(filename));
        }

        // 格式化文件大小
        function formatBytes(bytes) {
            if (bytes === 0) return '0 Bytes';
            const k = 1024;
            const sizes = ['Bytes', 'KB', 'MB', 'GB'];
            const i = Math.floor(Math.log(bytes) / Math.log(k));
            return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
        }

        // 页面加载时获取文件列表
        loadFiles();
    </script>
</body>
</html>`
}