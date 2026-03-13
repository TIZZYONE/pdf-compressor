package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const uploadPort = "22322"

// 从环境变量 UPLOAD_TOKEN 读取鉴权 token，未设置时使用默认值（仅开发用）
func getUploadToken() string {
	if t := os.Getenv("UPLOAD_TOKEN"); t != "" {
		return t
	}
	return "dev-token-change-in-production"
}

// 校验请求鉴权
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		token := getUploadToken()
		// 支持 "Bearer <token>" 或直接传 token
		var got string
		if strings.HasPrefix(auth, "Bearer ") {
			got = strings.TrimPrefix(auth, "Bearer ")
		} else {
			got = auth
		}
		if got != token {
			http.Error(w, `{"error":"未授权"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// 上传目录的根路径：当前工作目录下的 uploads
func uploadRoot() string {
	wd, _ := os.Getwd()
	return filepath.Join(wd, "uploads")
}

// 处理上传：POST /upload?dir=子目录名，表单字段 file
func handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"仅支持 POST"}`, http.StatusMethodNotAllowed)
		return
	}

	subdir := r.URL.Query().Get("dir")
	// 限制子目录名，防止路径穿越
	subdir = filepath.Clean(subdir)
	if subdir == ".." || strings.Contains(subdir, "..") {
		http.Error(w, `{"error":"非法子目录"}`, http.StatusBadRequest)
		return
	}
	if subdir == "" {
		subdir = "default"
	}

	// 只允许单文件，表单字段名为 file
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"缺少 file 字段或无效表单"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	root := uploadRoot()
	dir := filepath.Join(root, subdir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		http.Error(w, `{"error":"创建目录失败"}`, http.StatusInternalServerError)
		return
	}

	// 安全文件名
	name := filepath.Base(header.Filename)
	if name == "" || name == "." {
		name = "upload"
	}
	dstPath := filepath.Join(dir, name)
	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, `{"error":"创建文件失败"}`, http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		os.Remove(dstPath)
		http.Error(w, `{"error":"写入文件失败"}`, http.StatusInternalServerError)
		return
	}

	relPath := filepath.Join(subdir, name)
	relPath = strings.ReplaceAll(relPath, "\\", "/")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"ok":true,"path":"` + relPath + `"}`))
}

// StartUploadServer 在端口 22322 启动鉴权上传服务（在 goroutine 中调用）
func StartUploadServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/upload", authMiddleware(handleUpload))
	addr := ":" + uploadPort
	go func() {
		_ = http.ListenAndServe(addr, mux)
	}()
}
