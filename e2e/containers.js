import { execFileSync } from "node:child_process";

const image = process.env.DOCKLOG_E2E_IMAGE || "alpine:3.21";
const names = ["docklog-e2e-web", "docklog-e2e-worker"];
const docker = (...args) => execFileSync("docker", args, { stdio: ["ignore", "pipe", "inherit"] }).toString();
const remove = () => {
  const old = docker("ps", "-aq", "--filter", "label=docklog-e2e").split("\n").filter(Boolean);
  if (old.length) docker("rm", "-f", ...old);
};

// Two containers that DockLog can show. They write one plain and one JSON line a second.
export default function setup() {
  remove();
  for (const name of names) {
    const lines = `i=0; while true; do i=$((i+1)); echo "${name} request $i"; echo '{"level":"error","msg":"payment failed","order":"A-17"}'; sleep 1; done`;
    docker("run", "-d", "--init", "--name", name, "--label", "docklog-e2e", image, "sh", "-c", lines);
  }
  return remove;
}
