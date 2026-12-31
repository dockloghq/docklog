const ANSI_COLORS = /\u001b\[[0-9;]*m/g;

// Longer words come first so that "Failed" is coloured as a whole.
const LEVELS = /(error|err|failed|fail)|(warning|warn)|(info|ok|success)/gi;
const LEVEL_CLASSES = ["text-error", "text-warning", "text-success"];

const HTML_ENTITIES = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" };

export const escapeHtml = (value) =>
  String(value ?? "").replace(/[&<>"']/g, (char) => HTML_ENTITIES[char]);

const levelRanges = (text) =>
  [...text.matchAll(LEVELS)].map((match) => ({
    start: match.index,
    end: match.index + match[0].length,
    className: LEVEL_CLASSES[match.slice(1).findIndex(Boolean)],
  }));

const searchRanges = (text, query) => {
  if (!query || query.length < 2) return [];
  const pattern = new RegExp(query.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), "gi");
  return [...text.matchAll(pattern)].map((match) => ({
    start: match.index,
    end: match.index + match[0].length,
  }));
};

const rangeAt = (ranges, position) =>
  ranges.find((range) => range.start <= position && position < range.end);

/**
 * Turns a log message into HTML with coloured levels and marked search hits.
 * Both are found in the plain text, so a search never matches the added tags.
 */
export const highlightLog = (message, query = "") => {
  const text = String(message ?? "").replace(ANSI_COLORS, "");
  const levels = levelRanges(text);
  const hits = searchRanges(text, query);
  const edges = new Set([0, text.length]);
  for (const range of [...levels, ...hits]) {
    edges.add(range.start);
    edges.add(range.end);
  }
  const points = [...edges].sort((a, b) => a - b);

  let html = "";
  for (let i = 0; i < points.length - 1; i++) {
    let part = escapeHtml(text.slice(points[i], points[i + 1]));
    const level = rangeAt(levels, points[i]);
    if (level) part = `<span class="${level.className}">${part}</span>`;
    if (rangeAt(hits, points[i])) part = `<mark class="log-highlight">${part}</mark>`;
    html += part;
  }
  return html;
};
