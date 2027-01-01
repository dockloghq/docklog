export const AGENT_ACTIONS = ["start", "stop", "restart", "delete", "shell"];

export function newSecret() {
  const bytes = crypto.getRandomValues(new Uint8Array(32));
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
}

// The agent listens on the port of the address. Behind HTTPS a proxy does, and
// passes requests on to the usual port.
export function agentPort(address) {
  try {
    const url = new URL(address.trim());
    return url.protocol === "http:" ? url.port || "80" : "8000";
  } catch {
    return "8000";
  }
}

// The small image, which has no Docker Compose. Beta versions are published only
// under the beta tag.
export const agentImage = (version) => `aimldev/docklog:${/beta/i.test(version || "") ? "beta" : "latest"}-agent`;

// What to run on the other server, as a Compose file and as one command.
export function agentSetup({ address = "", secret, version = "", allowed = [] }) {
  const port = `${agentPort(address)}:8000`;
  const environment = [
    `DOCKLOG_AGENT_SECRET=${secret}`,
    ...AGENT_ACTIONS.filter((action) => allowed.includes(action)).map((action) => `ALLOW_${action.toUpperCase()}=true`),
  ];
  const volumes = ["/var/run/docker.sock:/var/run/docker.sock", "/proc:/host/proc:ro"];
  return {
    compose: [
      "services:",
      "  docklog:",
      `    image: ${agentImage(version)}`,
      "    container_name: docklog-agent",
      '    command: ["docklog", "agent-only"]',
      "    restart: unless-stopped",
      "    environment:",
      ...environment.map((entry) => `      - ${entry}`),
      "    ports:",
      `      - "${port}"`,
      "    volumes:",
      ...[...volumes, "./data:/app/data"].map((entry) => `      - ${entry}`),
      "",
    ].join("\n"),
    command: [
      "docker run -d --name docklog-agent --restart unless-stopped",
      `-p ${port}`,
      ...environment.map((entry) => `-e ${entry}`),
      ...[...volumes, "docklog-agent-data:/app/data"].map((entry) => `-v ${entry}`),
      `${agentImage(version)} docklog agent-only`,
    ].join(" \\\n  "),
  };
}
