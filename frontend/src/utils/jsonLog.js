// Reads log lines that are one JSON object, as many apps write them.

const LEVEL_KEYS = ["level", "severity", "lvl", "levelname", "loglevel", "log.level"];
const MESSAGE_KEYS = ["msg", "message", "event"];
// Docker's own time is shown already.
const TIME_KEYS = ["time", "timestamp", "ts", "@timestamp", "datetime"];

const MAX_LENGTH = 32_000;
const CACHE_SIZE = 4000;
const cache = new Map();

const asText = (value) => (typeof value === "string" ? value : JSON.stringify(value));

// { user: { id: 7 } } becomes "user.id" = 7.
function flatten(object, prefix = "", depth = 0, fields = []) {
  for (const [key, value] of Object.entries(object)) {
    const name = prefix + key;
    if (value && typeof value === "object" && !Array.isArray(value) && depth < 3 && Object.keys(value).length) {
      flatten(value, `${name}.`, depth + 1, fields);
    } else {
      fields.push([name, value]);
    }
  }
  return fields;
}

/** The level that a field names, or "" if it is none that we know. Numbers are those of pino and bunyan. */
function levelOf(value) {
  if (typeof value === "number") return value >= 50 ? "error" : value >= 40 ? "warn" : value >= 30 ? "info" : "debug";
  const word = String(value ?? "").toLowerCase();
  if (/^(err|fatal|panic|crit|emerg|alert|fail)/.test(word)) return "error";
  if (word.startsWith("warn")) return "warn";
  if (/^(debug|trace|verbose)/.test(word)) return "debug";
  return /^(info|notice)/.test(word) ? "info" : "";
}

function parse(text) {
  let object;
  try {
    object = JSON.parse(text);
  } catch {
    return null;
  }
  const all = flatten(object);
  if (!all.length) return null;
  const take = (keys) => all.find(([name, value]) => keys.includes(name.toLowerCase()) && value !== null && value !== "");
  const message = take(MESSAGE_KEYS);
  const level = take(LEVEL_KEYS);
  const known = level ? levelOf(level[1]) : "";
  return {
    level: known,
    message: message ? asText(message[1]) : "",
    fields: all
      .filter((field) => field !== message && !(field === level && known) && !TIME_KEYS.includes(field[0].toLowerCase()))
      .map(([name, value]) => [name, asText(value)]),
    pretty: JSON.stringify(object, null, 2),
  };
}

/** Returns { level, message, fields, pretty } for a line with a JSON object, or null for any other line. */
export function readJsonLog(text) {
  const line = String(text ?? "").trim();
  if (line[0] !== "{" || line.at(-1) !== "}" || line.length > MAX_LENGTH) return null;
  if (!cache.has(line)) {
    if (cache.size >= CACHE_SIZE) cache.clear();
    cache.set(line, parse(line));
  }
  return cache.get(line);
}
