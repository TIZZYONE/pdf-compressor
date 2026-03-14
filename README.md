# PDF 压缩工具

基于 Go 的 PDF 压缩桌面应用，旨在减小 PDF 文件体积同时保持可读性。

**当前版本：** `0.0.2`

---

## 项目简介

本工具提供：

- **GUI 模式**：基于 Wails 的桌面应用，支持**单文件 / 多文件 / 整个文件夹**压缩，可选「标准」与「高压缩」级别
- **压缩**：标准模式用 **pdfcpu** `Optimize`；高压缩模式在优化后再用 **Ghostscript** 做图像下采样与重压，压缩率更高
- **开箱即用**：使用 `build-with-gs.ps1` 构建后，将 `dist/` 打包分发给用户，高压缩无需额外安装

---

## 项目架构

### 目录结构

```
pdf/
├── main.go              # 主入口：Wails 启动 + App 业务逻辑
├── compress.go          # 压缩逻辑（pdfcpu + 可选 Ghostscript）
├── trial.go             # 试用期检查（可构建时传入 TrialDaysStr）
├── build-with-gs.ps1    # 一键构建：下载 GS、打包到 dist/，高压缩开箱即用
├── go.mod
├── go.sum
├── README.md
├── VERSIONS.md          # 版本功能与构建命令记录
├── deploy-upload-server.sh
├── cmd/analyze-pdf/     # 分析脚本：某 PDF 为何标准模式压缩率低
├── docs/
│   └── UPLOAD_SERVER_AND_GUI.md
├── frontend/
│   ├── index.html
│   ├── style.css
│   ├── app.js
│   └── dist/            # 构建输出（供 embed 使用）
├── samples/             # 示例 PDF（如 10430196.pdf，供分析脚本等使用）
├── upload-server/       # 鉴权文件上传服务（端口 22322，独立部署）
├── dist/                # build-with-gs.ps1 输出：exe + gs/ 文件夹（建议构建输出到此目录）
│   ├── pdf-compressor-gui.exe
│   └── gs/              # Ghostscript，高压缩无需额外安装
```

### 技术栈

| 层级 | 技术 | 说明 |
|------|------|------|
| 界面 | Wails v2 | 桌面应用框架，Go + WebView2 |
| 前端 | HTML / CSS / vanilla JS | 静态页面，无构建依赖 |
| 后端 | Go 1.24+ | 业务逻辑与 PDF 处理 |
| PDF 压缩 | pdfcpu | 优化 PDF 结构与流 |

### 数据流

```
┌─────────────────┐     Base64      ┌─────────────┐     api.OptimizeFile()    ┌─────────────┐
│  前端 (WebView) │ ──────────────▶ │  Go 后端    │ ──────────────────────▶ │  临时文件   │
│  文件选择/拖拽  │                  │  App.Compress│                          │  tmp/pdf_*  │
└─────────────────┘                  └─────────────┘     ◀──────────────────   └─────────────┘
        ▲                                     │
        │            CompressResult           │
        │         (Base64 + 元数据)            │
        └─────────────────────────────────────┘
```

- 单文件：`Compress` / `CompressWithLevel(base64, fileName, "standard"|"high")`
- 多文件/文件夹：`OpenMultipleFilesDialog` / `OpenDirectoryDialog` → `CompressPaths` / `CompressFolder`，后端从路径读取并批量压缩
- **高压缩开箱即用**：使用 `build-with-gs.ps1` 构建，会将 Ghostscript 打包进 `dist/gs/`，用户无需额外安装

---

## 压缩原理

### v0.0.2 实现

| 模式 | 说明 |
|------|------|
| **标准** | 仅 **pdfcpu** `OptimizeFile`：结构优化，不改变图像像素 |
| **高压缩** | 先 pdfcpu 优化，再依次用 Ghostscript **/ebook**（约 150 dpi）、**/screen**（72 dpi）重压，三者取**体积最小**的结果输出，使已优化 PDF（如 10430196.pdf）也能通过 /screen 实现压缩 |

### pdfcpu Optimize（标准模式）

使用 **pdfcpu** 的 `OptimizeFile`，主要完成：

| 操作 | 说明 | 效果 |
|------|------|------|
| 合并重复对象 | 去除冗余的字体、图片、流等 | 减少重复数据 |
| 压缩对象流 | 使用 Flate 等压缩流 | 提高压缩率 |
| 优化对象结构 | 精简交叉引用和对象编排 | 减小元数据开销 |
| 移除未使用资源 | 删除未被引用的字体、图片等 | 减少无效内容 |

特点：

- **无损或近似无损**：不改变文字和图像内容
- **结构性优化**：主要针对对象与流，而非像素级重压
- **压缩率**：通常可减少 20%–40%，视 PDF 结构和内容而定

### PDF 体积构成

```
PDF 文件体积
├── 图片（通常占 70–90%）     ← 压缩潜力最大
│   ├── 嵌入位图（PNG/JPEG）
│   └── 分辨率、色彩模式
├── 字体
│   ├── 完整嵌入 vs 子集
│   └── 未使用字形
├── 元数据、注释、表单等
└── 流压缩与对象结构
```

---

## 进一步压缩的方向

当前实现与后续可扩展方向如下。

### 已实现

| 方向 | 说明 |
|------|------|
| **pdfcpu 优化** | 标准模式：结构优化，不改变图像像素。 |
| **Ghostscript 图像重压** | 高压缩模式：先 pdfcpu 优化，再调用 GS 做图像下采样与重压缩。使用 `build-with-gs.ps1` 可将 `gs/` 与 exe 同目录分发，开箱即用。 |
| **多级 GS 预设** | 高压缩时同时尝试 **/ebook**（约 150 dpi）与 **/screen**（72 dpi）；/screen 更激进、体积更小、画质略降，适合已优化或以图为主的 PDF。 |
| **智能取小** | 在「pdfcpu 结果、/ebook 结果、/screen 结果」中取体积最小者输出，保证高压缩不会反而变大，且对示例 10430196.pdf 等可通过 /screen 实现实际压缩。 |
| **混合流程** | 当前为「标准 / 高压缩」两档，高压缩 = pdfcpu + 双档 GS 取最小。 |

### 未实现（后续可做）

**方向一：图像重压缩（优先）**

思路：提取 PDF 中图片 → 降分辨率或重压缩 → 替换回 PDF。

| 方法 | 预期效果 | 画质影响 |
|------|----------|----------|
| 降低 JPEG 质量（如 85→70） | 明显 | 轻微模糊 |
| 限制最大 DPI（如 300→150） | 明显 | 低 |
| 转灰度、PNG→JPEG 等 | 中等～很大 | 取决于原图 |

实现建议：UniDoc（商用需授权）或 pdfcpu 提取图片 + image 库重压后塞回。

**方向二：字体子集化**

只嵌入实际使用的字形；pdfcpu 已有部分支持，可再结合字体解析库做更细子集化。

**方向三：更多档位**

可扩展为「轻度 / 标准 / 高压缩」等多档，对应不同画质与压缩率平衡（如 GS 使用 `/screen`、`/ebook`、`/printer` 等）。

---

## 为何某些 PDF 在「标准」下压缩率为 0？（示例：10430196.pdf）

对 `10430196.pdf`（约 6.5 MB、14 页、11 张嵌入图）运行 **仅 pdfcpu Optimize** 时，体积几乎不变（压缩率 ≈ 0%）。

**原因简要**：

- **pdfcpu Optimize** 只做结构性优化：合并重复对象、压缩流、删未引用资源，**不会**对已嵌入的图片做像素级重压（不降 JPEG 质量、不降分辨率）。
- 该 PDF 很可能：
  - 已是线性化/优化过的结构，或
  - 体积主要来自图片，而 Optimize 几乎不减小图片体积。

**优化方向**：

1. **使用本工具「高压缩」模式**：在已安装 Ghostscript 的前提下，选择「高压缩」会依次尝试 /ebook、/screen 两种重压，并与 pdfcpu 结果比较，**取三者中体积最小**的输出。对 10430196.pdf 等已优化 PDF，/ebook 可能变大，但 **/screen**（72 dpi）通常能实现实际压缩，画质会略降、适合屏幕阅读。
2. **本地分析**：项目内提供分析脚本，可查看某 PDF 的页数、嵌入图片数及 Optimize 前后大小：
   ```bash
   go run ./cmd/analyze-pdf/ [PDF路径]
   # 示例：go run ./cmd/analyze-pdf/ samples/10430196.pdf
   ```

---

## 构建与运行

### 环境要求

- Go 1.20+
- Windows 10/11（依赖 WebView2，通常已预装）

### 构建

> **重要**：Wails GUI 版本必须使用 `-tags desktop,production` 构建，否则运行时会报错。

#### 方式一：高压缩开箱即用（推荐）

```powershell
.\build-with-gs.ps1
```

- 自动下载 Ghostscript、用 7-Zip 解压、打包到 `dist/`
- 输出：`dist/pdf-compressor-gui.exe` + `dist/gs/`
- 将 `dist/` 文件夹打包分发给用户，高压缩无需额外安装
- **依赖**：需安装 [7-Zip](https://www.7-zip.org/)（或 PATH 中有 `7z`，或 `C:\Program Files\7-Zip\7z.exe`，或 `D:\P` 下存在 7z.exe）

#### 方式二：仅构建 exe（高压缩需用户自装 Ghostscript）

```powershell

# 无试用期
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pdf-compressor-gui.exe

# 带试用期（首次使用起 15 天）
go build -tags desktop,production -ldflags "-w -s -H windowsgui -X main.TrialDaysStr=15" -o pdf-compressor-gui.exe
```

**参数说明**：
- `-tags desktop,production`：Wails 要求，缺少会运行时报错
- `-ldflags "-w -s"`：剥离调试信息，减小 exe 体积
- `-H windowsgui`：隐藏控制台窗口（可选）
- `-X main.TrialDaysStr=N`：试用天数，0 或不传表示无限制

建议将 exe 输出到 `dist/`，例如 `-o dist\pdf-compressor-gui.exe`，避免根目录堆积构建产物。

**版本功能与构建命令详见 [VERSIONS.md](VERSIONS.md)**

### 前端资源

若修改了 `frontend/` 下的文件，需同步到 `frontend/dist/` 后再构建：

```powershell
Copy-Item frontend\index.html frontend\dist\
Copy-Item frontend\style.css frontend\dist\
Copy-Item frontend\app.js frontend\dist\
```

### 版本与 Git 标签

- 版本号定义在 `main.go` 的 `Version` 常量，窗口标题会显示「PDF 压缩工具 v0.0.2」。
- 使用 Git 保存当前可构建状态，便于日后随时回到此版本构建：
  - 首次：在项目根目录执行 `git init`，然后提交并打标签：
    ```powershell
    git add .
    git commit -m "v0.0.1 稳定版"
    git tag v0.0.1
    ```
  - 以后要构建 0.0.1 版本时：`git checkout v0.0.1`，再执行上面的构建命令即可。

后续升级功能时，只需在新提交上改版本号并打新 tag（如 `v0.0.2`），即可保留多个可构建版本。

---

## 文件上传服务（独立部署）

项目内提供鉴权上传服务，端口 **22322**，可部署到服务器供 GUI 或其它客户端上传文件。**当前未做到 GUI，仅服务端与部署脚本。**

- **服务代码**：`upload-server/`，见 `upload-server/README.md`
- **Ubuntu 一键部署**：在项目根目录执行（需先设置 `UPLOAD_AUTH_TOKEN`）：
  ```bash
  export UPLOAD_AUTH_TOKEN=你的密钥
  ./deploy-upload-server.sh
  ```
  脚本会在本机编译 Linux 二进制、安装到 `/opt/upload-server` 并配置 systemd。
- **GUI 与服务器地址**：后续在 GUI 做上传时，**不要写死服务器地址**，应做成可配置（设置页或本地配置文件），这样服务器到期或更换后用户只需改地址即可继续使用。详见 `docs/UPLOAD_SERVER_AND_GUI.md`。

---

## 许可证

本项目使用 pdfcpu（Apache 2.0）和 Wails（MIT）等开源库，具体以各依赖的许可证为准。
