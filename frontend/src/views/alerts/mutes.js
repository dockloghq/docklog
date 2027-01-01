const seconds = (date) => Math.floor(new Date(date).getTime() / 1000);

/** Start and end of a mute in Unix seconds. An end of 0 means until removed. */
export function muteTimes(period, from, to, now = Date.now()) {
  if (period === "custom") return { starts_at: seconds(from), ends_at: seconds(to) };
  return { starts_at: 0, ends_at: period ? Math.floor(now / 1000) + period * 60 : 0 };
}

const show = (unix) =>
  new Date(unix * 1000).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" });

export function describeMute({ starts_at, ends_at }, now = Date.now()) {
  const start = starts_at * 1000 > now ? `from ${show(starts_at)} ` : "";
  return `Muted ${start}${ends_at ? `until ${show(ends_at)}` : "until you unmute it"}`;
}
