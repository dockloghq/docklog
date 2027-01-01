export const formatCpuPercent = (val) => {
  const num = Number(val || 0);
  if (Math.abs(Number(num.toFixed(1))) === 0) {
    return num.toFixed(2);
  }
  return num.toFixed(1);
};

export const formatBytesCompact = (bytes) => {
  const b = Number(bytes) || 0;
  if (b <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  const idx = Math.min(units.length - 1, Math.floor(Math.log(b) / Math.log(1024)));
  const val = b / Math.pow(1024, idx);
  return `${val >= 100 || idx === 0 ? val.toFixed(0) : val.toFixed(val >= 10 ? 1 : 2)} ${units[idx]}`;
};
