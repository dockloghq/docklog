import { apiFetch } from "./apiFetch";
import { userCanDelete, userCanRestart, userCanStart, userCanStop } from "./sharedState";

const running = (c) => c.state === "running";

export const BULK_ACTIONS = [
  { key: "start", label: "Start", allowed: userCanStart, fits: (c) => !running(c) },
  { key: "stop", label: "Stop", allowed: userCanStop, fits: running },
  { key: "restart", label: "Restart", allowed: userCanRestart, fits: running },
  { key: "remove", label: "Delete", allowed: userCanDelete, fits: () => true },
];

/** The actions that make sense for the selection, each with its containers. */
export function bulkChoices(selected, user) {
  return BULK_ACTIONS.map((action) => ({
    ...action,
    containers: selected.filter((c) => action.fits(c) && action.allowed(user, c.host)),
  })).filter((action) => action.containers.length);
}

async function act(container, action) {
  const body = new FormData();
  body.append("action", action);
  const res = await apiFetch(`/api/containers/${container.id}/action`, { method: "POST", host: container.host, body });
  if (res.ok) return;
  const answer = await res.json().catch(() => ({}));
  throw new Error(answer.error || "The action failed.");
}

/**
 * Runs the action on all containers, a few at a time. Returns those that
 * failed, each with the reason.
 */
export async function runBulk(containers, action, onProgress = () => {}, run = act) {
  const waiting = [...containers];
  const failed = [];
  let done = 0;
  const worker = async () => {
    while (waiting.length) {
      const container = waiting.shift();
      try {
        await run(container, action);
      } catch (err) {
        failed.push({ container, reason: err.message });
      }
      onProgress(++done);
    }
  };
  await Promise.all([worker(), worker(), worker(), worker()]);
  return failed;
}
