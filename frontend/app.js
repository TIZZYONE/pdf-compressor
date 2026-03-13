let currentResult = null;

function show(el) {
  el.classList.remove('hidden');
}
function hide(el) {
  el.classList.add('hidden');
}

function showDropzone() {
  hide(resultPanel);
  hide(loadingPanel);
  hide(errorPanel);
  show(dropzone);
}

function showLoading() {
  hide(dropzone);
  hide(resultPanel);
  hide(errorPanel);
  show(loadingPanel);
}

function showResult(result) {
  currentResult = result;
  hide(dropzone);
  hide(loadingPanel);
  hide(errorPanel);
  show(resultPanel);

  originalSizeEl.textContent = formatSize(result.originalSize);
  compressedSizeEl.textContent = formatSize(result.compressedSize);
  savedPercentEl.textContent = result.savedPercent.toFixed(1) + '%';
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
  if (!window.go?.main?.App?.Compress) {
    showError('未能连接到后端服务，请重启应用');
    return;
  }

  showLoading();

  try {
    const base64 = await fileToBase64(file);
    const result = await window.go.main.App.Compress(base64, file.name);

    if (result.success) {
      showResult(result);
    } else {
      showError(result.error || '压缩失败');
    }
  } catch (err) {
    showError(err.message || '压缩过程出错');
  }
}

function downloadResult() {
  if (!currentResult?.base64Pdf) return;

  const byteChars = atob(currentResult.base64Pdf);
  const byteNumbers = new Array(byteChars.length);
  for (let i = 0; i < byteChars.length; i++) {
    byteNumbers[i] = byteChars.charCodeAt(i);
  }
  const bytes = new Uint8Array(byteNumbers);
  const blob = new Blob([bytes], { type: 'application/pdf' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = currentResult.fileName || 'compressed.pdf';
  a.click();
  URL.revokeObjectURL(url);
}

const dropzone = document.getElementById('dropzone');
const fileInput = document.getElementById('fileInput');
const selectBtn = document.getElementById('selectBtn');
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
  if (file?.name.toLowerCase().endsWith('.pdf')) {
    compressFile(file);
  }
  fileInput.value = '';
});

dropzone.addEventListener('click', () => fileInput.click());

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
  const file = e.dataTransfer.files?.[0];
  if (file?.name.toLowerCase().endsWith('.pdf')) {
    compressFile(file);
  } else {
    showError('请选择 PDF 文件');
  }
});

downloadBtn.addEventListener('click', downloadResult);
compressMoreBtn.addEventListener('click', showDropzone);
retryBtn.addEventListener('click', showDropzone);
