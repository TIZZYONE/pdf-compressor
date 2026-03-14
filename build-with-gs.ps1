# 构建 PDF 压缩工具，并自动下载、打包 Ghostscript，使「高压缩」开箱即用。
# 用法：.\build-with-gs.ps1
# 输出：dist\ 目录，内含 pdf-compressor-gui.exe 与 gs\ 文件夹，一起分发给用户即可。

$ErrorActionPreference = "Stop"
$gsVersion = "10.06.0"
$gsTag = "gs10060"
$gsUrl = "https://github.com/ArtifexSoftware/ghostpdl-downloads/releases/download/$gsTag/${gsTag}w64.exe"
$outDir = "dist"
$gsDir = "$outDir\gs"

Write-Host "=== PDF Compressor - Build with Ghostscript ===" -ForegroundColor Cyan
New-Item -ItemType Directory -Force -Path $outDir | Out-Null

# 1. 下载 Ghostscript 安装包
$installer = "$outDir\gs-installer.exe"
if (-not (Test-Path $installer)) {
    Write-Host "Downloading Ghostscript $gsVersion ..." -ForegroundColor Yellow
    $ProgressPreference = "SilentlyContinue"
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    Invoke-WebRequest -Uri $gsUrl -OutFile $installer -UseBasicParsing -UserAgent "Mozilla/5.0"
}
else {
    Write-Host "Using cached Ghostscript installer" -ForegroundColor Gray
}

# 2. 用 7-Zip 解压安装包（Ghostscript 10.01+ 已不支持静默安装）
$installDir = Join-Path (Resolve-Path $outDir).Path "gs-extract"
$existing = Get-ChildItem -Path $installDir -Recurse -Filter "gswin64c.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
$needExtract = (-not $existing)
if ($needExtract) {
    $sevenZ = $null
    if (Get-Command 7z -ErrorAction SilentlyContinue) { $sevenZ = "7z" }
    elseif (Test-Path "C:\Program Files\7-Zip\7z.exe") { $sevenZ = "C:\Program Files\7-Zip\7z.exe" }
    else {
        $found = Get-ChildItem -Path "D:\P" -Recurse -Filter "7z.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
        if ($found) { $sevenZ = $found.FullName }
    }
    if ($sevenZ) {
        Write-Host "Extracting Ghostscript with 7-Zip ..." -ForegroundColor Yellow
        Remove-Item -Recurse -Force $installDir -ErrorAction SilentlyContinue
        & $sevenZ x $installer "-o$installDir" -y | Out-Null
    }
    else {
        Write-Host "Error: 7-Zip not found. Install 7-Zip and retry, or manually install Ghostscript and copy bin to $outDir\gs\" -ForegroundColor Red
        exit 1
    }
}
else {
    Write-Host "Ghostscript already extracted" -ForegroundColor Gray
}

# 3. 查找 gswin64c.exe 并复制到 gs 文件夹（递归搜索 + 常见路径）
$gsExe = $null
$found = Get-ChildItem -Path $installDir -Recurse -Filter "gswin64c.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
if ($found) { $gsExe = $found.FullName }
else {
    foreach ($c in @("$installDir\gs\$gsVersion\bin\gswin64c.exe", "$installDir\bin\gswin64c.exe", "$installDir\gswin64c.exe")) {
        if (Test-Path $c) { $gsExe = $c; break }
    }
}

if (-not $gsExe) {
    Write-Host "Error: gswin64c.exe not found in $installDir" -ForegroundColor Red
    exit 1
}

$gsBinDir = Split-Path $gsExe -Parent
Write-Host "Copying Ghostscript to $gsDir ..." -ForegroundColor Yellow
Remove-Item -Recurse -Force $gsDir -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path $gsDir | Out-Null
Copy-Item -Path "$gsBinDir\*" -Destination $gsDir -Recurse -Force
$gsExeFinal = Join-Path $gsDir "gswin64c.exe"
if (-not (Test-Path $gsExeFinal)) {
    Write-Host "Error: gswin64c.exe not found in $gsDir after copy" -ForegroundColor Red
    exit 1
}
Write-Host "  OK: $gsExeFinal" -ForegroundColor Gray

# 4. 构建 Go 应用
Write-Host "Building pdf-compressor-gui.exe ..." -ForegroundColor Yellow
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o "$outDir\pdf-compressor-gui.exe" .

# 5. 同步前端
Write-Host "Syncing frontend ..." -ForegroundColor Yellow
Copy-Item frontend\index.html frontend\dist\ -Force
Copy-Item frontend\style.css frontend\dist\ -Force
Copy-Item frontend\app.js frontend\dist\ -Force

Write-Host ""
Write-Host "=== Build complete ===" -ForegroundColor Green
Write-Host "Output: $outDir" -ForegroundColor Gray
Write-Host "  - pdf-compressor-gui.exe" -ForegroundColor Gray
Write-Host "  - gs\ (Ghostscript, high compression ready)" -ForegroundColor Gray
Write-Host ""
$msg1 = "Important: distribute the entire $outDir folder (exe and gs in same dir), or high compression will not work."
$msg2 = "Zip the $outDir folder and distribute to users. High compression works without extra install."
Write-Host $msg1 -ForegroundColor Yellow
Write-Host $msg2 -ForegroundColor Cyan
