import { hostState } from './hosts';
import { reactive } from 'vue';
import { secureStorage } from './storage';
import { apiFetch } from './apiFetch';
import { readApiError } from './authSession';

export function getSystemTheme() {
  if (typeof window === 'undefined') return 'dark';
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function normalizeThemePreference(value) {
  if (value === 'system') return 'auto';
  if (value === 'light' || value === 'dark' || value === 'auto') return value;
  return 'auto';
}

function isAutoTheme(preference) {
  return preference === 'auto' || preference === 'system';
}

function loadThemePreference() {
  const stored = secureStorage.getItem('theme');
  if (!stored) return 'auto';
  return normalizeThemePreference(stored);
}

export function resolveTheme(preference = loadThemePreference()) {
  if (isAutoTheme(preference)) return getSystemTheme();
  return preference;
}

const initialThemePreference = loadThemePreference();
const initialResolvedTheme = resolveTheme(initialThemePreference);

if (typeof document !== 'undefined') {
  document.documentElement.setAttribute('data-theme', initialResolvedTheme);
}

function parseStorageBool(val, defaultVal = false) {
  if (val === null || val === undefined) return defaultVal;
  if (typeof val === 'boolean') return val;
  if (val === 'true') return true;
  if (val === 'false') return false;
  return Boolean(val);
}

export const sharedState = reactive({
  currentUser: null,
  systemStats: { cpu: 0, usedMemGB: 0, memory: '0 / 0' },
  searchQuery: '',
  themePreference: initialThemePreference,
  theme: initialResolvedTheme,
  showPasswordModal: false,
  forcePasswordChange: false,
  dashboardSidebarOpen: typeof window !== 'undefined' ? window.innerWidth > 1024 : true,
  adminSidebarOpen: typeof window !== 'undefined' ? window.innerWidth > 1024 : true,
  toast: {
    visible: false,
    title: '',
    message: '',
    type: 'success',
    duration: 4000,
  },
  appVersion: '1.2.0',
  isAuthDisabled: false,
  configLoaded: false,
  envStartPermission: false,
  envStopPermission: false,
  envRestartPermission: false,
  envDeletePermission: false,
  envShellPermission: false,
  isBackendDisconnected: false,
  runtimeMode: 'docker',
  swarmActive: false,
  k8sNamespaces: [],
  k8sDefaultNs: 'default',
  dockerAvailable: false,
  k8sAvailable: false,
  k8sError: '',
  // Why the chosen host cannot be shown, if so.
  hostError: '',

  // Log display preferences (synced to settings/log.yaml and localStorage)
  logSettings: {
    fontSize: secureStorage.getItem('docklog_log_font_size') || 'small', // 'small' | 'medium' | 'large'
    compactMode: parseStorageBool(secureStorage.getItem('docklog_log_compact'), false),
    showTimestamps: parseStorageBool(secureStorage.getItem('docklog_log_timestamps'), true),
    softWrap: parseStorageBool(secureStorage.getItem('docklog_log_soft_wrap'), true),
    formatJson: parseStorageBool(secureStorage.getItem('docklog_log_format_json'), true),
    highlightErrors: parseStorageBool(secureStorage.getItem('docklog_log_highlight_errors'), true),
    timeFormat: secureStorage.getItem('docklog_log_time_format') || 'auto', // 'auto' | '12-hour' | '24-hour'
    dateFormat: secureStorage.getItem('docklog_log_date_format') || 'YYYY-MM-DD', // 'YYYY-MM-DD' | 'YYYY/MM/DD' | 'YYYY/DD/MM' | 'DD/MM/YYYY' | 'MM/DD/YYYY'
    showStreamLabels: parseStorageBool(secureStorage.getItem('docklog_stream_labels'), false),
    showLineNumbers: parseStorageBool(secureStorage.getItem('docklog_line_numbers'), false),
    autoScrollMode: secureStorage.getItem('docklog_autoscroll_mode') || 'always', // 'always' | 'smart' | 'manual'
    defaultTail: secureStorage.getItem('docklog_default_tail') || '100', // '50' | '100' | '250' | '500'
  },

  // General display preferences (synced to settings/general.yaml and localStorage)
  generalSettings: {
    language: secureStorage.getItem('docklog_language') || 'auto',
    followRecreated: secureStorage.getItem('docklog_follow_recreated') || 'delayed',
    searchIntercept: parseStorageBool(secureStorage.getItem('docklog_search_intercept'), true),
  },
});

// Preferences saved on the server are shared by every account, so only admins
// write them. For everyone else they are defaults: a value already saved in
// this browser wins.
const LOG_SETTING_KEYS = {
  font_size: ['fontSize', 'docklog_log_font_size'],
  compact_mode: ['compactMode', 'docklog_log_compact'],
  show_timestamps: ['showTimestamps', 'docklog_log_timestamps'],
  soft_wrap: ['softWrap', 'docklog_log_soft_wrap'],
  format_json: ['formatJson', 'docklog_log_format_json'],
  highlight_errors: ['highlightErrors', 'docklog_log_highlight_errors'],
  time_format: ['timeFormat', 'docklog_log_time_format'],
  date_format: ['dateFormat', 'docklog_log_date_format'],
  show_stream_labels: ['showStreamLabels', 'docklog_stream_labels'],
  show_line_numbers: ['showLineNumbers', 'docklog_line_numbers'],
  auto_scroll_mode: ['autoScrollMode', 'docklog_autoscroll_mode'],
  default_tail: ['defaultTail', 'docklog_default_tail'],
};
const GENERAL_SETTING_KEYS = {
  language: ['language', 'docklog_language'],
  follow_recreated: ['followRecreated', 'docklog_follow_recreated'],
  search_intercept: ['searchIntercept', 'docklog_search_intercept'],
};

function applyServerDefaults(target, data, keys) {
  for (const [field, [prop, storageKey]] of Object.entries(keys)) {
    const value = data[field];
    if (value === undefined || value === '') continue;
    if (secureStorage.getItem(storageKey) === null) target[prop] = value;
  }
}

export async function fetchLogcConfig() {
  try {
    const res = await apiFetch('/api/system/logc');
    if (res.ok) {
      const data = await res.json();
      if (!userIsAdmin(sharedState.currentUser)) {
        applyServerDefaults(sharedState.logSettings, data, LOG_SETTING_KEYS);
        return data;
      }
      if (data.font_size) sharedState.logSettings.fontSize = data.font_size;
      if (data.compact_mode !== undefined) sharedState.logSettings.compactMode = data.compact_mode;
      if (data.show_timestamps !== undefined) sharedState.logSettings.showTimestamps = data.show_timestamps;
      if (data.soft_wrap !== undefined) sharedState.logSettings.softWrap = data.soft_wrap;
      if (data.format_json !== undefined) sharedState.logSettings.formatJson = data.format_json;
      if (data.highlight_errors !== undefined) sharedState.logSettings.highlightErrors = data.highlight_errors;
      if (data.time_format) sharedState.logSettings.timeFormat = data.time_format;
      if (data.date_format) {
        sharedState.logSettings.dateFormat = data.date_format;
        secureStorage.setItem('docklog_log_date_format', data.date_format);
      }
      if (data.show_stream_labels !== undefined) {
        sharedState.logSettings.showStreamLabels = data.show_stream_labels;
        secureStorage.setItem('docklog_stream_labels', String(data.show_stream_labels));
      }
      if (data.show_line_numbers !== undefined) {
        sharedState.logSettings.showLineNumbers = data.show_line_numbers;
        secureStorage.setItem('docklog_line_numbers', String(data.show_line_numbers));
      }
      if (data.auto_scroll_mode) {
        sharedState.logSettings.autoScrollMode = data.auto_scroll_mode;
        secureStorage.setItem('docklog_autoscroll_mode', data.auto_scroll_mode);
      }
      if (data.default_tail) {
        sharedState.logSettings.defaultTail = data.default_tail;
        secureStorage.setItem('docklog_default_tail', data.default_tail);
      }

      // Sync to local storage
      secureStorage.setItem('docklog_log_font_size', sharedState.logSettings.fontSize);
      secureStorage.setItem('docklog_log_compact', String(sharedState.logSettings.compactMode));
      secureStorage.setItem('docklog_log_timestamps', String(sharedState.logSettings.showTimestamps));
      secureStorage.setItem('docklog_log_soft_wrap', String(sharedState.logSettings.softWrap));
      secureStorage.setItem('docklog_log_format_json', String(sharedState.logSettings.formatJson));
      secureStorage.setItem('docklog_log_highlight_errors', String(sharedState.logSettings.highlightErrors));
      secureStorage.setItem('docklog_log_time_format', sharedState.logSettings.timeFormat);
      return data;
    }
  } catch (err) {
    console.error('Failed to load logc.yaml config:', err);
  }
  return null;
}

export async function fetchGeneralConfig() {
  try {
    const res = await apiFetch('/api/system/general');
    if (res.ok) {
      const data = await res.json();
      if (!userIsAdmin(sharedState.currentUser)) {
        if (data.theme && secureStorage.getItem('theme') === null) applyTheme(data.theme, false);
        applyServerDefaults(sharedState.generalSettings, data, GENERAL_SETTING_KEYS);
        return data;
      }
      if (data.theme) {
        applyTheme(data.theme, false);
      }
      if (data.language) {
        sharedState.generalSettings.language = data.language;
        secureStorage.setItem('docklog_language', data.language);
      }
      if (data.follow_recreated) {
        sharedState.generalSettings.followRecreated = data.follow_recreated;
        secureStorage.setItem('docklog_follow_recreated', data.follow_recreated);
      }
      if (data.search_intercept !== undefined) {
        sharedState.generalSettings.searchIntercept = data.search_intercept;
        secureStorage.setItem('docklog_search_intercept', String(data.search_intercept));
      }
      return data;
    }
  } catch (err) {
    console.error('Failed to load general.yaml config:', err);
  }
  return null;
}

export async function saveGeneralConfig(prefs) {
  if (prefs.language) {
    sharedState.generalSettings.language = prefs.language;
    secureStorage.setItem('docklog_language', prefs.language);
  }
  if (prefs.followRecreated) {
    sharedState.generalSettings.followRecreated = prefs.followRecreated;
    secureStorage.setItem('docklog_follow_recreated', prefs.followRecreated);
  }
  if (prefs.searchIntercept !== undefined) {
    sharedState.generalSettings.searchIntercept = prefs.searchIntercept;
    secureStorage.setItem('docklog_search_intercept', String(prefs.searchIntercept));
  }

  if (!userIsAdmin(sharedState.currentUser)) return;

  try {
    const payload = {
      theme: sharedState.themePreference,
      language: prefs.language || secureStorage.getItem('docklog_language') || 'en-US',
      follow_recreated: prefs.followRecreated || secureStorage.getItem('docklog_follow_recreated') || 'delayed',
      search_intercept: prefs.searchIntercept !== undefined ? prefs.searchIntercept : secureStorage.getItem('docklog_search_intercept') !== 'false',
    };
    await apiFetch('/api/system/general', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
  } catch (e) {
    console.error('Failed to persist general.yaml to server:', e);
  }
}

export async function saveLogSettings(newSettings) {
  Object.assign(sharedState.logSettings, newSettings);
  secureStorage.setItem('docklog_log_font_size', sharedState.logSettings.fontSize);
  secureStorage.setItem('docklog_log_compact', String(sharedState.logSettings.compactMode));
  secureStorage.setItem('docklog_log_timestamps', String(sharedState.logSettings.showTimestamps));
  secureStorage.setItem('docklog_log_soft_wrap', String(sharedState.logSettings.softWrap));
  secureStorage.setItem('docklog_log_format_json', String(sharedState.logSettings.formatJson));
  secureStorage.setItem('docklog_log_highlight_errors', String(sharedState.logSettings.highlightErrors));
  secureStorage.setItem('docklog_log_time_format', sharedState.logSettings.timeFormat);
  if (newSettings.dateFormat !== undefined) {
    secureStorage.setItem('docklog_log_date_format', newSettings.dateFormat);
  }
  if (newSettings.showStreamLabels !== undefined) {
    secureStorage.setItem('docklog_stream_labels', String(newSettings.showStreamLabels));
  }
  if (newSettings.showLineNumbers !== undefined) {
    secureStorage.setItem('docklog_line_numbers', String(newSettings.showLineNumbers));
  }
  if (newSettings.autoScrollMode !== undefined) {
    secureStorage.setItem('docklog_autoscroll_mode', newSettings.autoScrollMode);
  }
  if (newSettings.defaultTail !== undefined) {
    secureStorage.setItem('docklog_default_tail', newSettings.defaultTail);
  }

  if (!userIsAdmin(sharedState.currentUser)) return;

  // Persist to backend settings/logc.yaml
  try {
    const payload = {
      font_size: sharedState.logSettings.fontSize,
      compact_mode: sharedState.logSettings.compactMode,
      show_timestamps: sharedState.logSettings.showTimestamps,
      soft_wrap: sharedState.logSettings.softWrap,
      format_json: sharedState.logSettings.formatJson,
      highlight_errors: sharedState.logSettings.highlightErrors,
      time_format: sharedState.logSettings.timeFormat,
      date_format: sharedState.logSettings.dateFormat,
      show_stream_labels: sharedState.logSettings.showStreamLabels,
      show_line_numbers: sharedState.logSettings.showLineNumbers,
      auto_scroll_mode: sharedState.logSettings.autoScrollMode,
      default_tail: sharedState.logSettings.defaultTail,
    };
    await apiFetch('/api/system/logc', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
  } catch (e) {
    console.error('Failed to persist logc.yaml to server:', e);
  }
}

export function dockerEnabled() {
  return sharedState.runtimeMode === 'docker' || sharedState.runtimeMode === 'both';
}

export function swarmEnabled() {
  return dockerEnabled() && sharedState.swarmActive === true;
}

export function kubernetesEnabled() {
  return sharedState.runtimeMode === 'kubernetes' || sharedState.runtimeMode === 'both';
}

export function applyTheme(preference, persistToServer = true) {
  const normalized = normalizeThemePreference(preference);
  sharedState.themePreference = normalized;
  sharedState.theme = resolveTheme(normalized);
  secureStorage.setItem('theme', normalized);
  document.documentElement.setAttribute('data-theme', sharedState.theme);

  if (persistToServer) {
    saveGeneralConfig({ theme: normalized });
  }
}

export function toggleTheme() {
  applyTheme(sharedState.theme === 'dark' ? 'light' : 'dark');
}

export function initThemeListener() {
  if (typeof window === 'undefined') return () => {};

  const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
  const handleChange = () => {
    if (!isAutoTheme(sharedState.themePreference)) return;
    sharedState.theme = getSystemTheme();
    document.documentElement.setAttribute('data-theme', sharedState.theme);
  };

  mediaQuery.addEventListener('change', handleChange);
  return () => mediaQuery.removeEventListener('change', handleChange);
}

let toastTimer = null;

/** Forgets who is signed in. The caller then opens the login page. */
export const clearSession = () => {
  secureStorage.removeItem('token');
  secureStorage.removeItem('user');
  sharedState.currentUser = null;
  sharedState.showPasswordModal = false;
  sharedState.forcePasswordChange = false;
};

export const showToast = (title, message, type = 'success', duration = 3500) => {
  if (toastTimer) {
    clearTimeout(toastTimer);
    toastTimer = null;
  }
  sharedState.toast.title = title;
  sharedState.toast.message = message;
  sharedState.toast.type = type;
  sharedState.toast.duration = duration;
  sharedState.toast.visible = true;
  toastTimer = setTimeout(() => {
    sharedState.toast.visible = false;
    toastTimer = null;
  }, duration);
};

export const fetchCurrentUser = async () => {
  if (sharedState.isAuthDisabled) {
    sharedState.currentUser = {
      id: 1,
      username: "admin",
      is_admin: true,
      can_view_system: true,
      can_start: sharedState.envStartPermission,
      can_stop: sharedState.envStopPermission,
      can_restart: sharedState.envRestartPermission,
      can_delete: sharedState.envDeletePermission,
      can_shell: sharedState.envShellPermission,
      is_active: true
    };
    return { status: 'ok', user: sharedState.currentUser };
  }
  const token = secureStorage.getItem('token');
  if (!token) return { status: 'missing', user: null };
  try {
    const res = await apiFetch('/api/user/me', {
      headers: { Authorization: `Bearer ${token}` }
    });
    if (res.ok) {
      sharedState.currentUser = await res.json();
      return { status: 'ok', user: sharedState.currentUser };
    }
    if (res.status === 403) {
      const err = await readApiError(res, 'Access denied');
      if (err.code === 'ACCOUNT_DEACTIVATED') {
        sharedState.currentUser = null;
        secureStorage.removeItem('token');
        secureStorage.removeItem('user');
        return { status: 'forbidden', user: null };
      }
      return { status: 'error', user: sharedState.currentUser, error: err.message, code: err.code };
    }
  } catch (e) {
    console.error('Failed to fetch user:', e);
  }
  return { status: 'error', user: null };
};

export const fetchSystemStats = async () => {
  const token = secureStorage.getItem('token');
  if (!token) return;
  try {
    const res = await apiFetch('/api/system/stats', {
      headers: { Authorization: `Bearer ${token}` }
    });
    if (res.ok) {
      if (sharedState.isBackendDisconnected) {
        sharedState.isBackendDisconnected = false;
        showToast("Backend Reconnected", "Connection to the server has been restored", "success");
      }
      const data = await res.json();
      sharedState.systemStats = {
        cpu: data.cpu,
        cores: data.cores || 1,
        memory: data.memory,
        total_memory: data.total_memory,
        disk_percent: data.disk_percent || 0,
      };
    } else {
      handleBackendError();
    }
  } catch (e) {
    handleBackendError();
    console.error('Failed to fetch system stats:', e);
  }
};

const handleBackendError = () => {
  if (!sharedState.isBackendDisconnected) {
    sharedState.isBackendDisconnected = true;
    showToast("Server Unreachable", "Cannot connect to the backend server. Please check if it is running.", "error");
  }
};

export function userIsAdmin(user) {
  return user?.is_admin === true;
}

// Host-level data: System Health, Docker storage, Swarm nodes, instance details.
export function userCanViewSystem(user) {
  return userIsAdmin(user) || user?.can_view_system === true;
}

// Command lines can hold secrets, so they follow the Shell permission.
export function userCanSeeCommands(user) {
  return userIsAdmin(user) || user?.can_shell === true;
}

export function userCanManageStorage(user) {
  return userCanViewSystem(user) && userCanDelete(user);
}

export function userCanPullImage(user) {
  return userCanStart(user);
}

export function userCanRecreate(user) {
  return userCanStart(user) && userCanDelete(user);
}

// The settings of the host where the action happens decide, not those of the
// host that the page shows.
function hostAllows(action, onThisHost, host) {
  if (!host || host === hostState.active) return onThisHost;
  return hostState.allowed[host]?.[action] === true;
}

export function userCanStart(user, host) {
  return hostAllows('start', sharedState.envStartPermission, host) && user?.can_start === true;
}

export function userCanStop(user, host) {
  return hostAllows('stop', sharedState.envStopPermission, host) && user?.can_stop === true;
}

export function userCanRestart(user, host) {
  return hostAllows('restart', sharedState.envRestartPermission, host) && user?.can_restart === true;
}

export function userCanDelete(user, host) {
  return hostAllows('delete', sharedState.envDeletePermission, host) && user?.can_delete === true;
}

export function userCanShell(user, host) {
  return hostAllows('shell', sharedState.envShellPermission, host) && user?.can_shell === true;
}

export function formatBytes(bytes) {
  const num = Number(bytes);
  if (!Number.isFinite(num) || num <= 0) return '0B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(sizes.length - 1, Math.floor(Math.log(num) / Math.log(k)));
  return parseFloat((num / Math.pow(k, i)).toFixed(2)) + sizes[i];
}

export function normalizeContainerStats(data = {}) {
  return {
    cpu: Number(data.cpu) || 0,
    memory: Number(data.memory) || 0,
    memoryLimit: Number(data.memoryLimit ?? data.memory_limit ?? data.mem_limit ?? 0),
    netRx: Number(data.netRx ?? data.net_rx ?? 0),
    netTx: Number(data.netTx ?? data.net_tx ?? 0),
    netRxRate: Number(data.netRxRate ?? data.net_rx_rate ?? 0),
    netTxRate: Number(data.netTxRate ?? data.net_tx_rate ?? 0),
    blkRead: Number(data.blkRead ?? data.blk_read ?? 0),
    blkWrite: Number(data.blkWrite ?? data.blk_write ?? 0),
    blkReadRate: Number(data.blkReadRate ?? data.blk_read_rate ?? 0),
    blkWriteRate: Number(data.blkWriteRate ?? data.blk_write_rate ?? 0),
  };
}

export function formatCompactBytesSpace(bytes) {
  const b = Number(bytes) || 0;
  if (b <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const idx = Math.min(units.length - 1, Math.floor(Math.log(b) / Math.log(1024)));
  const val = b / Math.pow(1024, idx);
  return `${val >= 100 || idx === 0 ? val.toFixed(0) : val.toFixed(val >= 10 ? 1 : 2)} ${units[idx]}`;
}

export function formatShortUptime(statusStr, state = '') {
  const st = String(state || '').toLowerCase();
  if (st && st !== 'running') {
    return '';
  }
  const raw = String(statusStr || '').trim();
  if (!raw) return '';
  const m = raw.match(/Up\s+(?:About\s+)?(?:an?|(\d+))\s+(second|minute|hour|day|week|month|year)s?/i);
  if (m) {
    const num = m[1] ? Number(m[1]) : 1;
    const unit = m[2].toLowerCase();
    if (unit === 'hour' && num >= 24) {
      const d = Math.floor(num / 24);
      const h = num % 24;
      return h > 0 ? `${d}d ${h}h` : `${d}d`;
    }
    if (unit === 'minute' && num >= 60) {
      const h = Math.floor(num / 60);
      const min = num % 60;
      return min > 0 ? `${h}h ${min}m` : `${h}h`;
    }
    if (unit === 'second' && num >= 60) {
      const min = Math.floor(num / 60);
      const s = num % 60;
      return s > 0 ? `${min}m ${s}s` : `${min}m`;
    }
    const unitMap = {
      second: 's',
      minute: 'm',
      hour: 'h',
      day: 'd',
      week: 'w',
      month: 'mo',
      year: 'y',
    };
    return `${num}${unitMap[unit] || ''}`;
  }
  if (/less than a second/i.test(raw)) return '<1s';
  return '';
}

export function splitImageRef(fullImage) {
  const clean = String(fullImage || '').split('@')[0].trim();
  if (!clean) return { repo: 'unknown', tag: '' };
  // Docker reports only the id once a newer pull has taken the image's name.
  if (/^sha256:[0-9a-f]{64}$/.test(clean)) return { repo: 'sha256', tag: clean.slice(7, 19) };
  const lastSlash = clean.lastIndexOf('/');
  const lastColon = clean.lastIndexOf(':');
  if (lastColon > lastSlash) {
    return { repo: clean.slice(0, lastColon), tag: clean.slice(lastColon + 1) || 'latest' };
  }
  return { repo: clean, tag: 'latest' };
}

export function formatCpuMetric(val) {
  const n = Number(val) || 0;
  return `${n.toFixed(2)}%`;
}

export function buildPaginationPages(currentPage, totalPages) {
  if (totalPages <= 7) {
    return Array.from({ length: totalPages }, (_, i) => i + 1);
  }
  const pages = [1];
  const left = Math.max(2, currentPage - 1);
  const right = Math.min(totalPages - 1, currentPage + 1);
  if (left > 2) pages.push('...');
  for (let i = left; i <= right; i++) pages.push(i);
  if (right < totalPages - 1) pages.push('...');
  pages.push(totalPages);
  return pages;
}
