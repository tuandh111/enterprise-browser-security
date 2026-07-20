document.addEventListener('DOMContentLoaded', async () => {
  // Load device info
  chrome.runtime.sendMessage({ type: 'GET_DEVICE_INFO' }, (deviceInfo) => {
    if (deviceInfo) {
      document.getElementById('device-id').textContent = deviceInfo.deviceUUID;
      document.getElementById('hostname').textContent = deviceInfo.hostname;
      document.getElementById('username').textContent = deviceInfo.username;
      document.getElementById('os-version').textContent = deviceInfo.osVersion;
      document.getElementById('browser-version').textContent = deviceInfo.browserVersion;
    }
  });

  // Load policies
  chrome.runtime.sendMessage({ type: 'GET_POLICIES' }, (policies) => {
    document.getElementById('policy-count').textContent = policies ? policies.length : '0';
  });

  // Load last sync
  chrome.storage.local.get('offline_policy', (result) => {
    if (result.offline_policy && result.offline_policy.timestamp) {
      const date = new Date(result.offline_policy.timestamp);
      document.getElementById('last-sync').textContent = date.toLocaleString();
    }
  });
});

function saveSettings() {
  const serverUrl = document.getElementById('server-url').value;
  const syncInterval = document.getElementById('sync-interval').value;

  chrome.storage.local.set({
    server_url: serverUrl,
    sync_interval: parseInt(syncInterval) * 1000,
  }, () => {
    alert('Settings saved!');
  });
}
