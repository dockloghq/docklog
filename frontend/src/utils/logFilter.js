import { readJsonLog } from "./jsonLog";

// The level words match logLevel in server/log_search.go.
const ERROR = /\b(?:error|err|fatal|panic|critical|crit|emerg|fail|failed|failure)\b|exception\b/i;
const WARN = /\b(?:warn|warning)\b/i;
const DEBUG = /\b(?:debug|trace)\b/i;
const ANSI = /\u001b\[[0-9;?]*[A-Za-z]/g;

export const LEVELS = ["error", "warn", "info", "debug"];

export const RANGES = [
  { value: "", label: "Any time" },
  { value: "15m", label: "Last 15 minutes", minutes: 15 },
  { value: "1h", label: "Last hour", minutes: 60 },
  { value: "24h", label: "Last 24 hours", minutes: 1440 },
  { value: "7d", label: "Last 7 days", minutes: 10080 },
];

export const emptyFilter = () => ({ text: "", regex: false, caseSensitive: false, level: "", range: "" });

export const hasFilter = (filter) => !!(filter.text || filter.level || filter.range);

export const stripColors = (text) => String(text ?? "").replace(ANSI, "");

export const logLevel = (message) => {
  const level = readJsonLog(message)?.level;
  if (level) return level;
  if (ERROR.test(message)) return "error";
  if (WARN.test(message)) return "warn";
  if (DEBUG.test(message)) return "debug";
  return "info";
};

export const rangeStart = (range, now = Date.now()) => {
  const minutes = RANGES.find((item) => item.value === range)?.minutes;
  return minutes ? new Date(now - minutes * 60_000) : null;
};

/** Builds the pattern for a filter. Returns null without text, and throws on an invalid expression. */
export const filterPattern = ({ text, regex, caseSensitive }, flags = "") => {
  if (!text) return null;
  const source = regex ? text : text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  return new RegExp(source, flags + (caseSensitive ? "" : "i"));
};

/** Returns a test for one parsed line ({ timestamp, message }). */
export const lineMatcher = (filter, now = Date.now()) => {
  let pattern;
  try {
    pattern = filterPattern(filter);
  } catch {
    return () => false;
  }
  const start = rangeStart(filter.range, now);
  return ({ timestamp, message }) => {
    if (start && timestamp && timestamp < start) return false;
    const text = stripColors(message);
    if (pattern && !pattern.test(text)) return false;
    return !filter.level || logLevel(text) === filter.level;
  };
};

export const searchParams = (filter, now = Date.now()) => {
  const params = new URLSearchParams();
  if (filter.text) params.set("q", filter.text);
  if (filter.regex) params.set("regex", "true");
  if (filter.caseSensitive) params.set("case", "true");
  if (filter.level) params.set("level", filter.level);
  const start = rangeStart(filter.range, now);
  if (start) params.set("since", start.toISOString());
  return params;
};
