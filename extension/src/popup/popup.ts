document.addEventListener('DOMContentLoaded', async () => {
  // Get device info
  chrome.runtime.sendMessage({ type: 'GET_DEVICE_INFO' }, (deviceInfo) => {
    if (deviceInfo) {
      document.getElementById('device-name').textContent = deviceInfo.hostname || 'Unknown';
      document.getElementById('user-name').textContent = deviceInfo.username || 'Unknown';
    }
  });

  // Get policies
  chrome.runtime.sendMessage({ type: 'GET_POLICIES' }, (policies) => {
    document.getElementById('policy-count').textContent = policies ? policies.length : '0';
  });

  // Last sync time
  chrome.storage.local.get('offline_policy', (result) => {
    if (result.offline_policy && result.offline_policy.timestamp) {
      const date = new Date(result.offline_policy.timestamp);
      document.getElementById('last-sync').textContent = date.toLocaleTimeString();
    } else {
      document.getElementById('last-sync').textContent = 'Never';
    }
  });
});
