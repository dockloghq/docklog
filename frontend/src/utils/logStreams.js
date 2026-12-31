const MARKS = { "\x01": "STDOUT", "\x02": "STDERR" };
const keyOf = (line) => String(line).trimEnd();

/**
 * Remembers which stream each line came from. The server puts it in front of
 * the line as one control character (see Source.Mark in dockerutil/logs.go).
 */
export const createStreamLabels = () => {
  const labels = new Map();
  return {
    /** Takes the mark off a received line and returns the line. */
    read(line) {
      const label = MARKS[String(line)[0]];
      if (!label) return line;
      const text = line.slice(1);
      labels.set(keyOf(text), label);
      return text;
    },
    get: (line) => labels.get(keyOf(line)),
    clear: () => labels.clear(),
    /** Forgets old lines, but only once enough of them have piled up. */
    keepOnly(lines) {
      if (labels.size < lines.length * 2) return;
      const kept = new Set(lines.map(keyOf));
      for (const key of labels.keys()) if (!kept.has(key)) labels.delete(key);
    },
  };
};
