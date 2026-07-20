export interface DeviceInfo {
  deviceUUID: string;
  hostname: string;
  username: string;
  adUsername: string;
  adGroups: string[];
  osVersion: string;
  browserVersion: string;
  extensionVersion: string;
}

export interface Policy {
  id: string;
  name: string;
  priority: number;
  isActive: boolean;
  urlRules: URLRule[];
  fileRules: FileRule[];
}

export interface URLRule {
  id: string;
  ruleType: 'blacklist' | 'whitelist' | 'category';
  pattern: string;
  action: 'block' | 'allow' | 'log' | 'warn';
  isRegex: boolean;
  isWildcard: boolean;
  blockMessage: string;
}

export interface FileRule {
  id: string;
  ruleType: 'upload' | 'download' | 'extension';
  action: 'block' | 'allow';
  fileExtensions: string[];
  mimeTypes: string[];
  maxFileSize: number;
  urlPattern: string;
  blockMessage: string;
}

export interface URLValidationResult {
  allowed: boolean;
  action: string;
  message?: string;
  category?: string;
}

export interface FileValidationResult {
  allowed: boolean;
  action: string;
  message?: string;
}

export interface ExtensionConfig {
  serverUrl: string;
  deviceUUID: string;
  syncInterval: number;
  offlineMode: boolean;
}
