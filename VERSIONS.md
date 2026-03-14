# 版本记录

本文档记录各版本功能点及对应构建命令。

---

## v0.0.1

### 功能点
- GUI 模式：拖拽或选择单文件，一键压缩
- 压缩：仅 pdfcpu `Optimize`（结构优化，无损/近似无损）
- 结果展示：原大小、压缩后大小、减少比例
- 下载：压缩后的 PDF 可另存为

### 构建命令

```powershell
# GUI 版本（必须带 build tags）
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pdf-compressor-gui.exe

# 若无试用期限制，无需 TrialDays 参数
```

---

## v0.0.2

### 功能点
- 单文件压缩（保持 v0.0.1 逻辑）
- **多文件同时压缩**：选择多个 PDF 一并压缩，逐个下载
- **文件夹压缩**：选择目录，压缩该目录下所有 PDF
- **压缩级别**：标准（pdfcpu Optimize）/ 高压缩（pdfcpu + Ghostscript 图像重压）
- 批量结果：列表展示，每项可单独下载

### 构建命令

```powershell
# GUI 版本（无试用期）
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pdf-compressor-gui.exe

# 【推荐】高压缩开箱即用：运行 build-with-gs.ps1
# 自动下载 Ghostscript、打包到 dist/，分发给用户后高压缩无需安装
.\build-with-gs.ps1

# GUI 版本 + 15 天试用期（首次使用起计时）
go build -tags desktop,production -ldflags "-w -s -H windowsgui -X main.TrialDaysStr=15" -o pdf-compressor-gui.exe

# 自定义试用天数（例如 30 天）
go build -tags desktop,production -ldflags "-w -s -H windowsgui -X main.TrialDaysStr=30" -o pdf-compressor-gui.exe

# 说明：
# TrialDaysStr=0 或不传：无试用期限制
# TrialDaysStr=15：首次使用后 15 天内可用
# TrialDaysStr=N：首次使用后 N 天内可用
```

---

## 构建参数说明

| 参数 | 说明 |
|------|------|
| `-tags desktop,production` | Wails 要求，缺少会运行时报错 |
| `-ldflags "-w -s"` | 剥离调试信息，减小 exe 体积 |
| `-H windowsgui` | 不显示控制台窗口（可选） |
| `-X main.TrialDaysStr=N` | 试用天数，0 表示无限制 |

## build-with-gs.ps1 依赖

- **7-Zip**：用于解压 Ghostscript 安装包。查找顺序：
  1. PATH 中的 `7z`
  2. `C:\Program Files\7-Zip\7z.exe`
  3. `D:\P` 下递归搜索 `7z.exe`
- 若 7-Zip 未找到，可手动安装 Ghostscript 并将 `bin` 文件夹复制到 `dist/gs/`
