package main

import (
	"context"
	"embed"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

// Version 程序版本号，发布时请与 tag 保持一致
const Version = "0.0.1"

func main() {
	app := NewApp()
	err := wails.Run(&options.App{
		Title:  "PDF 压缩工具 v" + Version,
		Width:  560,
		Height: 520,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.startup,
		Bind:      []interface{}{app},
	})
	if err != nil {
		fmt.Println("启动失败:", err)
		os.Exit(1)
	}
}

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	StartUploadServer()
}

type CompressResult struct {
	Success        bool    `json:"success"`
	Error          string  `json:"error,omitempty"`
	Base64PDF      string  `json:"base64Pdf,omitempty"`
	FileName       string  `json:"fileName,omitempty"`
	OriginalSize   int64   `json:"originalSize"`
	CompressedSize int64   `json:"compressedSize"`
	SavedPercent   float64 `json:"savedPercent"`
}

func (a *App) Compress(base64Input string, fileName string) CompressResult {
	if base64Input == "" {
		return CompressResult{Success: false, Error: "未接收到文件数据"}
	}

	data, err := base64.StdEncoding.DecodeString(base64Input)
	if err != nil {
		return CompressResult{Success: false, Error: "文件解码失败: " + err.Error()}
	}

	tmpDir := os.TempDir()
	safeName := strings.TrimSuffix(filepath.Base(fileName), ".pdf")
	if safeName == "" {
		safeName = "document"
	}
	tmpInput := filepath.Join(tmpDir, "pdf_in_"+safeName+".pdf")
	tmpOutput := filepath.Join(tmpDir, "pdf_out_"+safeName+".pdf")

	defer os.Remove(tmpInput)
	defer os.Remove(tmpOutput)

	if err := os.WriteFile(tmpInput, data, 0644); err != nil {
		return CompressResult{Success: false, Error: "写入临时文件失败: " + err.Error()}
	}

	originalSize := int64(len(data))

	if err := api.OptimizeFile(tmpInput, tmpOutput, nil); err != nil {
		return CompressResult{Success: false, Error: "压缩失败: " + err.Error(), OriginalSize: originalSize}
	}

	compressedData, err := os.ReadFile(tmpOutput)
	if err != nil {
		return CompressResult{Success: false, Error: "读取压缩结果失败: " + err.Error(), OriginalSize: originalSize}
	}

	compressedSize := int64(len(compressedData))
	saved := (1 - float64(compressedSize)/float64(originalSize)) * 100
	base64Output := base64.StdEncoding.EncodeToString(compressedData)

	outName := strings.TrimSuffix(fileName, ".pdf") + "_compressed.pdf"

	return CompressResult{
		Success:        true,
		Base64PDF:      base64Output,
		FileName:       outName,
		OriginalSize:   originalSize,
		CompressedSize: compressedSize,
		SavedPercent:   saved,
	}
}

func (a *App) SaveFileDialog(defaultName string) string {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "PDF 文件", Pattern: "*.pdf"},
		},
	})
	if err != nil {
		return ""
	}
	return path
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
