import { showToast } from "../../utils/sharedState";

export function copyText(text, label) {
  if (!navigator.clipboard?.writeText) {
    showToast("Copy Failed", "Clipboard is unavailable in this browser context", "error");
    return;
  }
  navigator.clipboard.writeText(text).then(() => {
    showToast("Copied", "Copied to clipboard", "info");
  }).catch(() => {
    showToast("Copy Failed", "Unable to write to clipboard", "error");
  });
}
