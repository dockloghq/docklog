import { showToast } from "../../utils/sharedState";

export async function copyId(id, label = 'ID') {
  try {
    await navigator.clipboard.writeText(id.substring(0, 12));
    showToast('Copied', `${label} copied to clipboard`, 'info');
  } catch {
    showToast('Copy failed', 'Clipboard unavailable', 'warning');
  }
}
