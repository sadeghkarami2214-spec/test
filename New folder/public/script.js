function simulateUpload() {
  const status = document.getElementById('uploadStatus');
  status.style.color = '#27ae60';
  status.textContent = 'فایل با موفقیت آپلود شد';
  
  setTimeout(() => status.textContent = '', 2500);
}

function simulateDownload() {
  const filename = document.getElementById('filename').value.trim();
  const status = document.getElementById('downloadStatus');
  
  if (!filename) {
    status.style.color = '#e74c3c';
    status.textContent = 'لطفاً نام فایل را وارد کنید';
    return;
  }

  status.style.color = '#27ae60';
  status.textContent = `در حال آماده‌سازی دانلود ${filename} ...`;
  
  setTimeout(() => {
    status.textContent = 'دانلود شروع شد';
  }, 1000);
}