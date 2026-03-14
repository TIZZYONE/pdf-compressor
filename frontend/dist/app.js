let currentResult = null;
let currentBatchResults = null;

function show(el) {
  el.classList.remove('hidden');
}
function hide(el) {
  el.classList.add('hidden');
}

function getCompressLevel() {
  return document.getElementById('compressLevel').value || 'standard';
}

function showDropzone() {
  hide(resultPanel);
  hide(loadingPanel);
  hide(errorPanel);
  show(dropzone);
}

function showLoading(msg) {
  hide(dropzone);
  hide(resultPanel);
  hide(errorPanel);
  show(loadingPanel);
  const p = loadingPanel.querySelector('p');
  if (p) p.textContent = msg || '正在压缩，请稍候...';
}

function showResult(result) {
  currentResult = result;
  currentBatchResults = null;
  hide(dropzone);
  hide(loadingPanel);
  hide(errorPanel);
  show(resultPanel);
  document.getElementById('resultTitle').textContent = '压缩完成';
  document.getElementById('singleResultStats').classList.remove('hidden');
  document.getElementById('batchResults').classList.add('hidden');
  document.getElementById('downloadBtn').classList.remove('hidden');

  originalSizeEl.textContent = formatSize(result.originalSize);
  compressedSizeEl.textContent = formatSize(result.compressedSize);
  savedPercentEl.textContent = result.savedPercent.toFixed(1) + '%';
  const warningEl = document.getElementById('resultWarning');
  if (result.warning) {
    warningEl.textContent = result.warning;
    warningEl.classList.remove('hidden');
  } else {
    warningEl.textContent = '';
    warningEl.classList.add('hidden');
  }
}

function showBatchResults(results) {
  currentResult = null;
  currentBatchResults = results;
  hide(dropzone);
  hide(loadingPanel);
  hide(errorPanel);
  show(resultPanel);
  document.getElementById('resultTitle').textContent = '批量压缩完成（' + results.length + ' 个文件）';
  document.getElementById('singleResultStats').classList.add('hidden');
  document.getElementById('resultWarning').classList.add('hidden');
  const batchEl = document.getElementById('batchResults');
  batchEl.classList.remove('hidden');
  batchEl.innerHTML = results.map((r, i) => {
    const name = r.fileName || ('文件' + (i + 1));
    if (r.success) {
      const warn = r.warning ? ('<div class="batch-warning">' + r.warning + '</div>') : '';
      return (
        '<div class="batch-item">' +
        '<span class="batch-name" title="' + name + '">' + name + '</span>' +
        '<span class="batch-stat">' + formatSize(r.originalSize) + ' → ' + formatSize(r.compressedSize) + ' <span class="saved">-' + r.savedPercent.toFixed(1) + '%</span></span>' +
        '<button type="button" class="btn btn-small" data-index="' + i + '">下载</button>' +
        warn +
        '</div>'
      );
    }
    return (
      '<div class="batch-item batch-item-error">' +
      '<span class="batch-name" title="' + name + '">' + name + '</span>' +
      '<span class="batch-error">' + (r.error || '失败') + '</span>' +
      '</div>'
    );
  }).join('');
  document.getElementById('downloadBtn').classList.add('hidden');
  batchEl.querySelectorAll('.btn-small').forEach(btn => {
    btn.addEventListener('click', () => {
      const idx = parseInt(btn.getAttribute('data-index'), 10);
      if (currentBatchResults[idx]?.base64Pdf) downloadOne(currentBatchResults[idx]);
    });
  });
}

function showError(msg) {
  hide(dropzone);
  hide(loadingPanel);
  show(errorPanel);
  errorMsgEl.textContent = msg;
}

function formatSize(bytes) {
  if (bytes < 1024) return bytes + ' B';
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
}

async function fileToBase64(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => {
      const base64 = reader.result.split(',')[1];
      resolve(base64);
    };
    reader.onerror = reject;
    reader.readAsDataURL(file);
  });
}

async function compressFile(file) {
  if (!window.go?.main?.App?.CompressWithLevel) {
    showError('未能连接到后端服务，请重启应用');
    return;
  }
  showLoading('正在压缩，请稍候...');
  try {
    const base64 = await fileToBase64(file);
    const result = await window.go.main.App.CompressWithLevel(base64, file.name, getCompressLevel());
    if (result.success) showResult(result);
    else showError(result.error || '压缩失败');
  } catch (err) {
    showError(err.message || '压缩过程出错');
  }
}

async function compressPaths(paths) {
  if (!window.go?.main?.App?.CompressPaths) {
    showError('未能连接到后端服务，请重启应用');
    return;
  }
  showLoading('正在压缩 ' + paths.length + ' 个文件…');
  try {
    const results = await window.go.main.App.CompressPaths(paths, getCompressLevel());
    if (results && results.length) showBatchResults(results);
    else showError('没有可压缩的文件');
  } catch (err) {
    showError(err.message || '批量压缩出错');
  }
}

async function compressFolder(dir) {
  if (!window.go?.main?.App?.CompressFolder) {
    showError('未能连接到后端服务，请重启应用');
    return;
  }
  try {
    const results = await window.go.main.App.CompressFolder(dir, getCompressLevel());
    if (results && results.length) showBatchResults(results);
    else showError('该文件夹内没有 PDF 文件');
  } catch (err) {
    showError(err.message || '压缩出错');
  }
}

function downloadOne(result) {
  if (!result?.base64Pdf) return;
  const byteChars = atob(result.base64Pdf);
  const byteNumbers = new Array(byteChars.length);
  for (let i = 0; i < byteChars.length; i++) byteNumbers[i] = byteChars.charCodeAt(i);
  const bytes = new Uint8Array(byteNumbers);
  const blob = new Blob([bytes], { type: 'application/pdf' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = result.fileName || 'compressed.pdf';
  a.click();
  URL.revokeObjectURL(url);
}

function downloadResult() {
  if (currentResult?.base64Pdf) downloadOne(currentResult);
}

const dropzone = document.getElementById('dropzone');
const fileInput = document.getElementById('fileInput');
const selectBtn = document.getElementById('selectBtn');
const selectMultipleBtn = document.getElementById('selectMultipleBtn');
const selectFolderBtn = document.getElementById('selectFolderBtn');
const resultPanel = document.getElementById('resultPanel');
const loadingPanel = document.getElementById('loadingPanel');
const errorPanel = document.getElementById('errorPanel');
const originalSizeEl = document.getElementById('originalSize');
const compressedSizeEl = document.getElementById('compressedSize');
const savedPercentEl = document.getElementById('savedPercent');
const downloadBtn = document.getElementById('downloadBtn');
const compressMoreBtn = document.getElementById('compressMore');
const errorMsgEl = document.getElementById('errorMsg');
const retryBtn = document.getElementById('retryBtn');

selectBtn.addEventListener('click', (e) => {
  e.stopPropagation();
  fileInput.click();
});

fileInput.addEventListener('change', (e) => {
  const file = e.target.files?.[0];
  if (file?.name.toLowerCase().endsWith('.pdf')) compressFile(file);
  fileInput.value = '';
});

selectMultipleBtn.addEventListener('click', async (e) => {
  e.stopPropagation();
  if (!window.go?.main?.App?.OpenMultipleFilesDialog) return showError('不支持多选');
  try {
    const paths = await window.go.main.App.OpenMultipleFilesDialog();
    if (paths && paths.length) compressPaths(paths);
  } catch (err) {
    showError(err.message || '选择文件失败');
  }
});

selectFolderBtn.addEventListener('click', async (e) => {
  e.stopPropagation();
  if (!window.go?.main?.App?.OpenDirectoryDialog) return showError('不支持选择文件夹');
  try {
    const dir = await window.go.main.App.OpenDirectoryDialog();
    if (dir) {
      showLoading('正在压缩文件夹内 PDF…');
      await compressFolder(dir);
    }
  } catch (err) {
    showError(err.message || '选择文件夹失败');
  }
});

dropzone.addEventListener('click', (e) => {
  if (!e.target.closest('.btn')) fileInput.click();
});

dropzone.addEventListener('dragover', (e) => {
  e.preventDefault();
  dropzone.classList.add('dragover');
});

dropzone.addEventListener('dragleave', () => {
  dropzone.classList.remove('dragover');
});

dropzone.addEventListener('drop', (e) => {
  e.preventDefault();
  dropzone.classList.remove('dragover');
  const files = e.dataTransfer.files;
  if (!files?.length) return;
  const file = files.length === 1 ? files[0] : null;
  if (file?.name.toLowerCase().endsWith('.pdf')) {
    compressFile(file);
  } else if (files.length > 1) {
    const pdfs = Array.from(files).filter(f => f.name.toLowerCase().endsWith('.pdf'));
    if (pdfs.length) {
      showError('请使用「选择多个文件」批量压缩多个 PDF');
    } else {
      showError('请选择 PDF 文件');
    }
  } else {
    showError('请选择 PDF 文件');
  }
});

downloadBtn.addEventListener('click', downloadResult);
compressMoreBtn.addEventListener('click', showDropzone);
retryBtn.addEventListener('click', showDropzone);
