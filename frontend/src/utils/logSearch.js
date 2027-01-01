// Splits "2026-01-01T00:00:00.123456789Z text" into its time and the text.
function splitLine(line) {
  const space = line.indexOf(" ");
  const at = new Date(line.slice(0, space));
  return Number.isNaN(at.getTime()) ? { at: null, message: line } : { at, message: line.slice(space + 1) };
}

/**
 * Joins the answers of several hosts into one result, oldest line first.
 * An answer is { host, lines: [{ container, line }], matched, scanned, partial, counts, failed } or { host, error }.
 */
export function mergeResults(answers, severalHosts) {
  const result = { lines: [], matched: 0, scanned: 0, partial: false, counts: {}, problems: [] };
  for (const answer of answers) {
    const on = severalHosts ? ` on ${answer.host}` : "";
    if (answer.error) {
      result.problems.push(`${answer.host} (${answer.error})`);
      continue;
    }
    result.matched += answer.matched;
    result.scanned += answer.scanned;
    result.partial ||= answer.partial;
    for (const [name, count] of Object.entries(answer.counts)) result.counts[`${answer.host}/${name}`] = count;
    for (const name of answer.failed) result.problems.push(name + on);
    for (const { container, line } of answer.lines) result.lines.push({ host: answer.host, container, ...splitLine(line) });
  }
  result.lines.sort((a, b) => (a.at || 0) - (b.at || 0));
  return result;
}
