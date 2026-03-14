// 一次性分析脚本：解释某 PDF 在 v0.0.1 下压缩率为 0 的原因。
// 用法：go run ./cmd/analyze-pdf [pdf路径]
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func main() {
	pdfPath := "samples/10430196.pdf"
	if len(os.Args) > 1 {
		pdfPath = os.Args[1]
	}
	if _, err := os.Stat(pdfPath); err != nil {
		fmt.Printf("文件不存在: %s\n", pdfPath)
		os.Exit(1)
	}

	absPath, _ := filepath.Abs(pdfPath)
	fmt.Printf("分析: %s\n\n", absPath)

	// 1) 原始大小
	info, err := os.Stat(pdfPath)
	if err != nil {
		fmt.Println("读取文件失败:", err)
		os.Exit(1)
	}
	originalSize := info.Size()
	fmt.Printf("原始大小: %d 字节 (%.2f MB)\n", originalSize, float64(originalSize)/(1024*1024))

	// 2) pdfcpu Optimize 后大小
	tmpOut := filepath.Join(os.TempDir(), "analyze_optimized.pdf")
	defer os.Remove(tmpOut)
	if err := api.OptimizeFile(pdfPath, tmpOut, nil); err != nil {
		fmt.Println("Optimize 失败:", err)
		os.Exit(1)
	}
	optInfo, _ := os.Stat(tmpOut)
	optSize := optInfo.Size()
	saved := (1 - float64(optSize)/float64(originalSize)) * 100
	fmt.Printf("Optimize 后大小: %d 字节 (%.2f MB)\n", optSize, float64(optSize)/(1024*1024))
	fmt.Printf("v0.0.1 压缩率: %.1f%%\n\n", saved)

	// 3) 列出图片信息（用 Optimize 后的文件，结构更清晰）
	ctx, err := api.ReadContextFile(tmpOut)
	if err != nil {
		fmt.Println("ReadContext 失败:", err)
		os.Exit(1)
	}
	pageCount := ctx.PageCount
	fmt.Printf("页数: %d\n", pageCount)

	f, _ := os.Open(tmpOut)
	defer f.Close()
	images, err := api.Images(f, nil, nil)
	if err != nil {
		fmt.Println("Images 失败:", err)
		os.Exit(1)
	}
	totalImages := 0
	for _, pageImages := range images {
		totalImages += len(pageImages)
	}
	fmt.Printf("嵌入图片数: %d\n\n", totalImages)

	// 4) 结论
	fmt.Println("--- 为何 v0.0.1 压缩率为 0？---")
	fmt.Println("pdfcpu Optimize 只做「结构性优化」：合并重复对象、压缩流、删未引用资源。")
	fmt.Println("它不会对已嵌入的图片做像素级重压缩（不降 JPEG 质量、不降分辨率）。")
	if originalSize == optSize || saved < 0.5 {
		fmt.Println("该 PDF 很可能：")
		fmt.Println("  - 已是线性化/优化过的结构，或")
		fmt.Println("  - 体积主要来自图片，Optimize 几乎不减小图片体积。")
		fmt.Println("建议：使用 v0.0.2 的「图像重压缩」（降低 JPEG 质量/限制 DPI）可进一步缩小体积。")
	}
}
