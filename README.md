# PDF 压缩工具

基于 Go 的 PDF 压缩桌面应用，支持 GUI 和 CLI 两种模式，旨在减小 PDF 文件体积同时保持可读性。

**当前版本：** `0.0.1`

---

## 项目简介

本工具提供：

- **GUI 模式**：基于 Wails 的桌面应用，支持拖拽上传、一键压缩、结果展示与下载
- **CLI 模式**：命令行工具，支持拖拽文件到 exe 或通过参数传入路径

压缩采用 **pdfcpu** 的 `Optimize`，以无损/近似无损方式优化 PDF 结构，适用于日常文档压缩场景。

---

## 项目架构

### 目录结构

```
pdf/
├── main.go              # 主入口：Wails 启动 + App 业务逻辑
├── go.mod
├── go.sum
├── README.md
├── frontend/            # 前端源码
│   ├── index.html       # 主页面结构
│   ├── style.css        # 样式（深色主题、布局）
│   ├── app.js           # 交互逻辑、与 Go 后端通信
│   └── dist/            # 构建输出（供 embed 使用）
│       ├── index.html
│       ├── style.css
│       └── app.js
├── pdf-compressor-gui.exe    # GUI 版本
└── pdf-compressor.exe        # CLI 版本（若保留）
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

- 前端通过 `window.go.main.App.Compress(base64, fileName)` 调用后端
- 后端解码 Base64 → 临时文件 → pdfcpu 优化 → 读回 Base64 返回
- 前端接收结果后触发下载

---

## 压缩原理

### 当前实现（pdfcpu Optimize）

本项目使用 **pdfcpu** 的 `OptimizeFile`，主要完成：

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

如需追求更高压缩率（如接近或超过 50%），可考虑以下方向。

### 方向一：图像重压缩（优先）

**思路**：提取 PDF 中图片 → 降分辨率或重压缩 → 替换回 PDF。

| 方法 | 实现方式 | 预期效果 | 画质影响 |
|------|----------|----------|----------|
| 降低 JPEG 质量 | 如 85 → 70 | 明显 | 轻微模糊 |
| 限制最大 DPI | 如 300 → 150 | 明显 | 低 |
| 转灰度 | 彩色 → 灰阶 | 中等 | 无彩色 |
| PNG→JPEG | 有损重编码 | 很大 | 取决于原图 |

**实现建议**：

- 使用 **UniDoc**（商用需授权）支持图像质量与 DPI 配置
- 或结合 **pdfcpu** 提取图片 → **image** 等库重压缩 → 用 pdfcpu 更新回 PDF

### 方向二：字体子集化

**思路**：只嵌入实际使用的字形。

- pdfcpu 已做部分相关工作
- 可结合字体解析库，对复杂文档做更细粒度的子集化，进一步减小字体体积

### 方向三：调用外部工具（Ghostscript）

**思路**：通过 `os/exec` 调用 Ghostscript 做更激进的压缩。

```go
// 示例：调用 gs 进行图像下采样与重压缩
// gs -sDEVICE=pdfwrite -dPDFSETTINGS=/ebook -dCompatibilityLevel=1.4 -o out.pdf in.pdf
```

- 优点：压缩率高，成熟稳定  
- 缺点：依赖 Ghostscript 安装，跨平台需分别处理

### 方向四：混合策略（推荐）

```
输入 PDF
    │
    ▼
┌───────────────┐
│ pdfcpu 优化   │  ← 结构性无损优化
└───────┬───────┘
        │
        ▼
┌───────────────┐
│ 可选：图像处理 │  ← 提取 → 重压缩 → 替换
└───────┬───────┘
        │
        ▼
┌───────────────┐
│ 可选：Ghostscript │  ← 对画质要求不高的场景
└───────┬───────┘
        │
        ▼
    输出 PDF
```

可设计“轻度 / 标准 / 高压缩”模式，对应不同的质量与压缩率平衡。

---

## 构建与运行

### 环境要求

- Go 1.20+
- Windows 10/11（依赖 WebView2，通常已预装）

### 构建

> **重要**：Wails GUI 版本必须使用 `-tags desktop,production` 构建，否则运行时会报错。

```powershell
cd D:\C\dev\caidb\pdf

# GUI 版本（必须带 build tags）
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o pdf-compressor-gui.exe

# 说明：
# -tags desktop,production  Wails 要求的构建标签，缺少会运行时弹错
# -ldflags "-w -s"         剥离调试信息，减小体积
# -H windowsgui            隐藏控制台窗口（可选）
```

若未安装 Wails CLI，也可使用 `wails build`（需先执行 `go install github.com/wailsapp/wails/v2/cmd/wails@latest`）。

### 前端资源

若修改了 `frontend/` 下的文件，需同步到 `frontend/dist/` 后再构建：

```powershell
Copy-Item frontend\index.html frontend\dist\
Copy-Item frontend\style.css frontend\dist\
Copy-Item frontend\app.js frontend\dist\
```

### 版本与 Git 标签

- 版本号定义在 `main.go` 的 `Version` 常量及根目录 `VERSION` 文件中，窗口标题会显示「PDF 压缩工具 v0.0.1」。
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

## 许可证

本项目使用 pdfcpu（Apache 2.0）和 Wails（MIT）等开源库，具体以各依赖的许可证为准。
