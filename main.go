package main

import (
	"context"
	"embed"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

const Version = "0.0.2"

// TrialDaysStr 试用天数，构建时通过 -X main.TrialDaysStr=15 传入；0 表示无限制
var TrialDaysStr = "0"

func main() {
	if !checkTrial() {
		os.Exit(0)
	}
	app := NewApp()
	err := wails.Run(&options.App{
		Title:  "PDF 压缩工具 v" + Version,
		Width:  560,
		Height: 580,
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
}

type CompressResult struct {
	Success        bool    `json:"success"`
	Error          string  `json:"error,omitempty"`
	Warning        string  `json:"warning,omitempty"` // 如：高压缩时未找到 Ghostscript
	Base64PDF      string  `json:"base64Pdf,omitempty"`
	FileName       string  `json:"fileName,omitempty"`
	OriginalSize   int64   `json:"originalSize"`
	CompressedSize int64   `json:"compressedSize"`
	SavedPercent   float64 `json:"savedPercent"`
}

// Compress 单文件压缩（标准模式，保持与 v0.0.1 一致）
func (a *App) Compress(base64Input string, fileName string) CompressResult {
	return a.CompressWithLevel(base64Input, fileName, CompressLevelStandard)
}

// CompressWithLevel 单文件压缩，level 为 "standard" 或 "high"（high 需 exe 同目录 gs/ 或系统已安装 Ghostscript）
func (a *App) CompressWithLevel(base64Input string, fileName string, level string) CompressResult {
	if base64Input == "" {
		return CompressResult{Success: false, Error: "未接收到文件数据"}
	}
	data, err := base64.StdEncoding.DecodeString(base64Input)
	if err != nil {
		return CompressResult{Success: false, Error: "文件解码失败: " + err.Error()}
	}
	if level != CompressLevelHigh {
		level = CompressLevelStandard
	}
	return compressFromData(data, fileName, level)
}

// CompressPaths 批量压缩：根据本地路径读取 PDF 并压缩，返回每个文件的结果
func (a *App) CompressPaths(paths []string, level string) []CompressResult {
	if len(paths) == 0 {
		return nil
	}
	if level != CompressLevelHigh {
		level = CompressLevelStandard
	}
	results := make([]CompressResult, 0, len(paths))
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			results = append(results, CompressResult{Success: false, Error: "读取失败: " + err.Error(), FileName: filepath.Base(p)})
			continue
		}
		results = append(results, compressFromData(data, filepath.Base(p), level))
	}
	return results
}

// CompressFolder 压缩目录下所有 PDF，返回每个文件的结果
func (a *App) CompressFolder(dir string, level string) []CompressResult {
	paths, err := a.ListPDFsInDir(dir)
	if err != nil || len(paths) == 0 {
		return nil
	}
	return a.CompressPaths(paths, level)
}

// ListPDFsInDir 返回目录下所有 .pdf 文件的完整路径（仅一层，不递归）
func (a *App) ListPDFsInDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.ToLower(filepath.Ext(e.Name())) == ".pdf" {
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}
	return paths, nil
}

// OpenMultipleFilesDialog 打开多选文件对话框，返回选中的文件路径列表
func (a *App) OpenMultipleFilesDialog() ([]string, error) {
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择多个 PDF 文件",
		Filters: []runtime.FileFilter{
			{DisplayName: "PDF 文件", Pattern: "*.pdf"},
		},
	})
}

// OpenDirectoryDialog 打开目录选择对话框，返回选中目录路径
func (a *App) OpenDirectoryDialog() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择包含 PDF 的文件夹",
	})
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

