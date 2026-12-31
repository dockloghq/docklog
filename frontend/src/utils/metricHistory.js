export const parseTime = (ts) => {
  if (!ts) return new Date();
  if (typeof ts === "string" && !ts.endsWith("Z") && !ts.includes("+")) {
    return new Date(ts.replace(" ", "T") + "Z");
  }
  return new Date(ts);
};

// Stored points are averages that also carry the peak; samples are their own peak.
export const peakOf = (point, key) => point[`${key}_max`] ?? point[key];

// History mixes points seconds, a minute and an hour apart, so each one counts
// for the time until the next. A gap of over an hour means nothing was recorded.
const longestStep = 60 * 60 * 1000;

export const averageOverTime = (points, key) => {
  if (points.length === 0) return 0;
  if (points.length === 1) return points[0][key];
  const times = points.map((p) => parseTime(p.timestamp).getTime());
  let sum = 0;
  let total = 0;
  for (let i = 1; i < points.length; i++) {
    const step = Math.min(Math.max(times[i] - times[i - 1], 1), longestStep);
    sum += points[i][key] * step;
    total += step;
  }
  return sum / total;
};
