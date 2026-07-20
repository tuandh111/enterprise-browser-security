import { URLValidationResult } from '../types';

// Monitor file uploads
function monitorFileUploads(): void {
  const fileInputs = document.querySelectorAll('input[type="file"]');

  fileInputs.forEach((input) => {
    input.addEventListener('change', async (event) => {
      const target = event.target as HTMLInputElement;
      const files = target.files;

      if (!files || files.length === 0) return;

      for (const file of files) {
        const result = await validateFileUpload(file, window.location.href);

        if (!result.allowed) {
          target.value = ''; // Clear the input
          showBlockNotification(result.message || 'File upload blocked by policy');
          break;
        }
      }
    });
  });
}

// Monitor drag and drop
function monitorDragAndDrop(): void {
  document.addEventListener('drop', async (event) => {
    const files = event.dataTransfer?.files;
    if (!files) return;

    for (const file of files) {
      const result = await validateFileUpload(file, window.location.href);
      if (!result.allowed) {
        event.preventDefault();
        showBlockNotification(result.message || 'File upload blocked by policy');
        break;
      }
    }
  });
}

// Monitor forms with file uploads
function monitorForms(): void {
  const forms = document.querySelectorAll('form');

  forms.forEach((form) => {
    const hasFileInput = form.querySelector('input[type="file"]');
    if (hasFileInput) {
      form.addEventListener('submit', async (event) => {
        const fileInput = form.querySelector('input[type="file"]') as HTMLInputElement;
        if (fileInput.files && fileInput.files.length > 0) {
          for (const file of fileInput.files) {
            const result = await validateFileUpload(file, window.location.href);
            if (!result.allowed) {
              event.preventDefault();
              showBlockNotification(result.message || 'File upload blocked by policy');
              return;
            }
          }
        }
      });
    }
  });
}

async function validateFileUpload(file: File, url: string): Promise<URLValidationResult> {
  return new Promise((resolve) => {
    chrome.runtime.sendMessage({
      type: 'VALIDATE_FILE',
      url: url,
      fileName: file.name,
      fileSize: file.size,
      operation: 'upload',
    }, (response) => {
      resolve(response || { allowed: true, action: 'allow' });
    });
  });
}

function showBlockNotification(message: string): void {
  // Create a notification element
  const notification = document.createElement('div');
  notification.style.cssText = `
    position: fixed;
    top: 20px;
    right: 20px;
    background: #dc2626;
    color: white;
    padding: 16px 24px;
    border-radius: 8px;
    font-family: system-ui, -apple-system, sans-serif;
    font-size: 14px;
    z-index: 999999;
    box-shadow: 0 4px 12px rgba(0,0,0,0.15);
    max-width: 400px;
    animation: slideIn 0.3s ease-out;
  `;
  notification.textContent = `🔒 ${message}`;

  // Add animation styles
  const style = document.createElement('style');
  style.textContent = `
    @keyframes slideIn {
      from { transform: translateX(100%); opacity: 0; }
      to { transform: translateX(0); opacity: 1; }
    }
  `;
  document.head.appendChild(style);

  document.body.appendChild(notification);

  setTimeout(() => {
    notification.style.animation = 'slideIn 0.3s ease-out reverse';
    setTimeout(() => notification.remove(), 300);
  }, 5000);
}

// Initialize content script
function init(): void {
  monitorFileUploads();
  monitorDragAndDrop();
  monitorForms();

  // Re-monitor when DOM changes (for SPAs)
  const observer = new MutationObserver(() => {
    monitorFileUploads();
    monitorForms();
  });

  observer.observe(document.body, {
    childList: true,
    subtree: true,
  });
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', init);
} else {
  init();
}
