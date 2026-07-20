import { DeviceInfo, Policy, URLRule, FileRule, URLValidationResult, FileValidationResult } from './types';

const CONFIG = {
  SERVER_URL: 'https://api.enterprise.local/api/v1',
  SYNC_INTERVAL: 30000, // 30 seconds
  HEARTBEAT_INTERVAL: 60000, // 60 seconds
  OFFLINE_CACHE_KEY: 'offline_policy',
  DEVICE_INFO_KEY: 'device_info',
};

class EnterpriseSecurityExtension {
  private policies: Policy[] = [];
  private deviceInfo: DeviceInfo | null = null;
  private ws: WebSocket | null = null;

  constructor() {
    this.init();
  }

  async init() {
    await this.loadDeviceInfo();
    await this.registerDevice();
    await this.syncPolicies();
    this.setupWebSocket();
    this.setupListeners();
    this.setupHeartbeat();
  }

  async loadDeviceInfo(): Promise<void> {
    const stored = await chrome.storage.local.get(CONFIG.DEVICE_INFO_KEY);
    if (stored[CONFIG.DEVICE_INFO_KEY]) {
      this.deviceInfo = stored[CONFIG.DEVICE_INFO_KEY];
    } else {
      this.deviceInfo = await this.generateDeviceInfo();
      await chrome.storage.local.set({ [CONFIG.DEVICE_INFO_KEY]: this.deviceInfo });
    }
  }

  async generateDeviceInfo(): Promise<DeviceInfo> {
    const platform = navigator.platform;
    const userAgent = navigator.userAgent;

    // Get Windows username (simplified - in production use native messaging)
    const username = await this.getWindowsUsername();

    return {
      deviceUUID: this.generateUUID(),
      hostname: platform,
      username: username,
      adUsername: username,
      adGroups: [],
      osVersion: platform,
      browserVersion: userAgent,
      extensionVersion: chrome.runtime.getManifest().version,
    };
  }

  async getWindowsUsername(): Promise<string> {
    // In production, use native messaging to get actual Windows username
    // For now, return a placeholder
    return 'unknown';
  }

  generateUUID(): string {
    return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
      const r = Math.random() * 16 | 0;
      const v = c === 'x' ? r : (r & 0x3 | 0x8);
      return v.toString(16);
    });
  }

  async registerDevice(): Promise<void> {
    if (!this.deviceInfo) return;

    try {
      const response = await fetch(`${CONFIG.SERVER_URL}/extension/register`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(this.deviceInfo),
      });

      if (!response.ok) {
        console.warn('Device registration failed, using offline mode');
      }
    } catch (error) {
      console.warn('Server unreachable, using offline mode');
    }
  }

  async syncPolicies(): Promise<void> {
    if (!this.deviceInfo) return;

    try {
      const response = await fetch(`${CONFIG.SERVER_URL}/extension/policy/${this.deviceInfo.deviceUUID}`);
      if (response.ok) {
        const data = await response.json();
        this.policies = data.policies || [];
        await this.cachePolicies();
      }
    } catch (error) {
      console.warn('Policy sync failed, loading cached policies');
      await this.loadCachedPolicies();
    }
  }

  async cachePolicies(): Promise<void> {
    await chrome.storage.local.set({
      [CONFIG.OFFLINE_CACHE_KEY]: {
        policies: this.policies,
        timestamp: Date.now(),
      },
    });
  }

  async loadCachedPolicies(): Promise<void> {
    const cached = await chrome.storage.local.get(CONFIG.OFFLINE_CACHE_KEY);
    if (cached[CONFIG.OFFLINE_CACHE_KEY]) {
      const cache = cached[CONFIG.OFFLINE_CACHE_KEY];
      // Check if cache is not expired (24 hours)
      if (Date.now() - cache.timestamp < 24 * 60 * 60 * 1000) {
        this.policies = cache.policies || [];
      }
    }
  }

  setupWebSocket(): void {
    try {
      this.ws = new WebSocket(`${CONFIG.SERVER_URL.replace('https', 'wss').replace('http', 'ws')}/ws`);

      this.ws.onopen = () => {
        console.log('WebSocket connected');
      };

      this.ws.onmessage = (event) => {
        const message = JSON.parse(event.data);
        if (message.type === 'policy_update') {
          this.syncPolicies();
        }
      };

      this.ws.onclose = () => {
        console.log('WebSocket disconnected, reconnecting in 30s');
        setTimeout(() => this.setupWebSocket(), 30000);
      };
    } catch (error) {
      console.error('WebSocket setup failed:', error);
    }
  }

  setupHeartbeat(): void {
    chrome.alarms.create('heartbeat', { periodInMinutes: 1 });
    chrome.alarms.onAlarm.addListener((alarm) => {
      if (alarm.name === 'heartbeat') {
        this.sendHeartbeat();
      }
    });
  }

  async sendHeartbeat(): Promise<void> {
    if (!this.deviceInfo) return;

    try {
      await fetch(`${CONFIG.SERVER_URL}/extension/heartbeat`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ device_uuid: this.deviceInfo.deviceUUID }),
      });
    } catch (error) {
      console.warn('Heartbeat failed');
    }
  }

  setupListeners(): void {
    // URL filtering on navigation
    chrome.webNavigation.onBeforeNavigate.addListener(
      (details) => this.handleNavigation(details),
      { url: [{ schemes: ['http', 'https'] }] }
    );

    // File download monitoring
    chrome.downloads.onDeterminingFilename.addListener(
      (item, suggest) => this.handleDownload(item, suggest)
    );

    // Tab updates for content script communication
    chrome.tabs.onUpdated.addListener((tabId, changeInfo, tab) => {
      if (changeInfo.status === 'loading' && tab.url) {
        this.validateURL(tab.url).then((result) => {
          if (!result.allowed) {
            chrome.tabs.update(tabId, { url: chrome.runtime.getURL('blocked.html') });
          }
        });
      }
    });
  }

  async handleNavigation(details: chrome.webNavigation.WebNavigationParentedCallbackDetails): Promise<void> {
    if (details.frameId !== 0) return; // Only main frame

    const result = await this.validateURL(details.url);
    if (!result.allowed) {
      chrome.tabs.update(details.tabId, { url: chrome.runtime.getURL('blocked.html') });
      this.logEvent('url_blocked', details.url, result);
    }
  }

  async handleDownload(
    item: chrome.downloads.DownloadItem,
    suggest: (suggestion?: chrome.downloads.DownloadFilenameSuggestion) => void
  ): Promise<void> {
    const result = await this.validateFile(item.url, item.filename, item.fileSize || 0, 'download');

    if (!result.allowed) {
      chrome.downloads.cancel(item.id);
      this.logEvent('file_download_blocked', item.url, result);

      // Show notification
      chrome.notifications.create({
        type: 'basic',
        iconUrl: 'icons/icon48.png',
        title: 'Download Blocked',
        message: result.message || 'This download is blocked by company policy',
      });
    }

    suggest({ filename: item.filename });
  }

  async validateURL(url: string): Promise<URLValidationResult> {
    // Check against local policies first
    for (const policy of this.policies) {
      if (!policy.isActive) continue;

      for (const rule of policy.urlRules) {
        if (!rule.isActive) continue;

        const matched = this.matchPattern(url, rule.pattern, rule.isRegex, rule.isWildcard);
        if (matched) {
          return {
            allowed: rule.action === 'allow',
            action: rule.action,
            message: rule.blockMessage,
            category: rule.ruleType,
          };
        }
      }
    }

    // Fallback to server validation
    try {
      const response = await fetch(`${CONFIG.SERVER_URL}/extension/validate-url`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          device_uuid: this.deviceInfo?.deviceUUID,
          url: url,
        }),
      });

      if (response.ok) {
        return await response.json();
      }
    } catch (error) {
      console.warn('Server validation failed, using local policy');
    }

    return { allowed: true, action: 'allow' };
  }

  async validateFile(url: string, fileName: string, fileSize: number, operation: string): Promise<FileValidationResult> {
    for (const policy of this.policies) {
      if (!policy.isActive) continue;

      for (const rule of policy.fileRules) {
        if (!rule.isActive) continue;
        if (rule.ruleType !== operation && rule.ruleType !== 'extension') continue;

        const ext = fileName.split('.').pop()?.toLowerCase() || '';

        if (rule.fileExtensions.length > 0 && !rule.fileExtensions.includes(ext)) {
          continue;
        }

        if (rule.maxFileSize > 0 && fileSize > rule.maxFileSize) {
          return {
            allowed: false,
            action: 'block',
            message: `File size exceeds ${rule.maxFileSize} bytes`,
          };
        }

        return {
          allowed: rule.action === 'allow',
          action: rule.action,
          message: rule.blockMessage,
        };
      }
    }

    return { allowed: true, action: 'allow' };
  }

  matchPattern(url: string, pattern: string, isRegex: boolean, isWildcard: boolean): boolean {
    if (isRegex) {
      try {
        const regex = new RegExp(pattern);
        return regex.test(url);
      } catch {
        return false;
      }
    }

    if (isWildcard) {
      const regexPattern = pattern
        .replace(/\./g, '\.')
        .replace(/\*/g, '.*')
        .replace(/\?/g, '.');
      try {
        const regex = new RegExp(regexPattern);
        return regex.test(url);
      } catch {
        return false;
      }
    }

    return url.includes(pattern) || url === pattern;
  }

  async logEvent(eventType: string, url: string, result: URLValidationResult | FileValidationResult): Promise<void> {
    try {
      await fetch(`${CONFIG.SERVER_URL}/extension/audit`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          device_uuid: this.deviceInfo?.deviceUUID,
          event_type: eventType,
          url: url,
          action: result.action,
          result: result.allowed ? 'allowed' : 'blocked',
          details: result.message,
        }),
      });
    } catch (error) {
      // Store locally for later sync
      const logs = await chrome.storage.local.get('pending_logs') || { pending_logs: [] };
      logs.pending_logs.push({
        event_type: eventType,
        url,
        action: result.action,
        timestamp: Date.now(),
      });
      await chrome.storage.local.set(logs);
    }
  }
}

// Initialize extension
const extension = new EnterpriseSecurityExtension();

// Export for content script communication
chrome.runtime.onMessage.addListener((request, sender, sendResponse) => {
  if (request.type === 'VALIDATE_URL') {
    extension.validateURL(request.url).then(sendResponse);
    return true;
  }
  if (request.type === 'VALIDATE_FILE') {
    extension.validateFile(request.url, request.fileName, request.fileSize, request.operation).then(sendResponse);
    return true;
  }
  if (request.type === 'GET_DEVICE_INFO') {
    sendResponse(extension.deviceInfo);
  }
  if (request.type === 'GET_POLICIES') {
    sendResponse(extension.policies);
  }
});
