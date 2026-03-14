package main

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// CompressLevel 压缩级别："standard" 仅 pdfcpu 优化；"high" 在优化后再用 Ghostscript 重压
const (
	CompressLevelStandard = "standard"
	CompressLevelHigh     = "high"
)

// compressOne 对已写入 tmpInput 的 PDF 做压缩，结果写入 tmpOutput。
// level 为 high 时：pdfcpu 优化后依次尝试 GS /ebook、/screen，与 pdfcpu 结果三者取最小，以实现对「已优化 PDF」也能压下去。
func compressOne(tmpInput, tmpOutput string, level string) (compressedSize int64, err error) {
	if level == CompressLevelHigh && gsPath() != "" {
		tmpGS := tmpOutput + ".opt.pdf"
		defer os.Remove(tmpGS)
		if err := api.OptimizeFile(tmpInput, tmpGS, nil); err != nil {
			return 0, err
		}
		bestPath, bestSize := tmpGS, fileSize(tmpGS)
		tmpEbook := tmpOutput + ".ebook.pdf"
		tmpScreen := tmpOutput + ".screen.pdf"
		defer os.Remove(tmpEbook)
		defer os.Remove(tmpScreen)
		if runGhostscriptPreset(tmpGS, tmpEbook, "ebook") == nil {
			if s := fileSize(tmpEbook); s > 0 && s < bestSize {
				bestPath, bestSize = tmpEbook, s
			}
		}
		if runGhostscriptPreset(tmpGS, tmpScreen, "screen") == nil {
			if s := fileSize(tmpScreen); s > 0 && s < bestSize {
				bestPath, bestSize = tmpScreen, s
			}
		}
		_ = copyFile(bestPath, tmpOutput)
	} else {
		if err := api.OptimizeFile(tmpInput, tmpOutput, nil); err != nil {
			return 0, err
		}
	}
	info, err := os.Stat(tmpOutput)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func fileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

// gsPath 返回 Ghostscript 可执行文件路径，优先使用 exe 同目录下的 gs，其次 PATH。
// 空字符串表示未找到。
func gsPath() string {
	exe, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exe)
		if runtime.GOOS == "windows" {
			for _, name := range []string{
				filepath.Join(exeDir, "gs", "gswin64c.exe"),
				filepath.Join(exeDir, "gs", "gswin32c.exe"),
				filepath.Join(exeDir, "gswin64c.exe"),
				filepath.Join(exeDir, "gswin32c.exe"),
			} {
				if _, err := os.Stat(name); err == nil {
					return name
				}
			}
		} else {
			p := filepath.Join(exeDir, "gs", "gs")
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	if p, err := exec.LookPath("gswin64c"); err == nil {
		return p
	}
	if p, err := exec.LookPath("gswin32c"); err == nil {
		return p
	}
	if p, err := exec.LookPath("gs"); err == nil {
		return p
	}
	return ""
}

// runGhostscriptPreset 用 Ghostscript 按预设重压 PDF。preset 为 "ebook"（约 150 dpi）或 "screen"（72 dpi，更小体积）。
func runGhostscriptPreset(inPDF, outPDF, preset string) error {
	path := gsPath()
	if path == "" {
		return exec.ErrNotFound
	}
	if preset != "ebook" && preset != "screen" {
		preset = "ebook"
	}
	cmd := exec.Command(path,
		"-sDEVICE=pdfwrite",
		"-dPDFSETTINGS=/"+preset,
		"-dCompatibilityLevel=1.4",
		"-dNOPAUSE", "-dBATCH", "-dQUIET",
		"-sOutputFile="+outPDF,
		inPDF,
	)
	return cmd.Run()
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0644)
}

// compressFromData 对内存中的 PDF 数据做压缩，返回结果（含 base64）。
func compressFromData(data []byte, fileName string, level string) CompressResult {
	originalSize := int64(len(data))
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
		return CompressResult{Success: false, Error: "写入临时文件失败: " + err.Error(), OriginalSize: originalSize}
	}

	compressedSize, err := compressOne(tmpInput, tmpOutput, level)
	if err != nil {
		return CompressResult{Success: false, Error: "压缩失败: " + err.Error(), OriginalSize: originalSize}
	}

	compressedData, err := os.ReadFile(tmpOutput)
	if err != nil {
		return CompressResult{Success: false, Error: "读取压缩结果失败: " + err.Error(), OriginalSize: originalSize}
	}
	saved := (1 - float64(compressedSize)/float64(originalSize)) * 100
	outName := strings.TrimSuffix(fileName, ".pdf") + "_compressed.pdf"
	res := CompressResult{
		Success:        true,
		Base64PDF:      base64.StdEncoding.EncodeToString(compressedData),
		FileName:       outName,
		OriginalSize:   originalSize,
		CompressedSize: compressedSize,
		SavedPercent:   saved,
	}
	// 选了高压缩但未找到 Ghostscript 时提示用户
	if level == CompressLevelHigh && gsPath() == "" {
		res.Warning = "未检测到 Ghostscript，本次仅使用标准优化。请将 gs 文件夹与程序放在同一目录。"
	}
	return res
}
