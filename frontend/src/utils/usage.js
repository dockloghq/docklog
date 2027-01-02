import { formatBytes } from "./sharedState";

// How full something is: "warning" from 75%, "danger" from 90%.
export function usageLevel(percent) {
  if (percent >= 90) return "danger";
  if (percent >= 75) return "warning";
  return "normal";
}

// "5.17 of 11.56 GB", or "512 MB of 11.56 GB" when the units differ.
export function usedOfTotal(used, total) {
  const split = (bytes) => /^([\d.]+)\s*(.*)$/.exec(formatBytes(bytes))?.slice(1) ?? ["0", "B"];
  const [usedNumber, usedUnit] = split(used);
  const [totalNumber, totalUnit] = split(total);
  const start = usedUnit === totalUnit ? usedNumber : `${usedNumber} ${usedUnit}`;
  return `${start} of ${totalNumber} ${totalUnit}`;
}
