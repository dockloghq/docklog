// Turns containers into one entry per Compose project, sorted by name.
// Containers started without Compose come last, under an empty project.
export function groupByProject(containers) {
  const groups = new Map();
  for (const c of containers) {
    const key = groupKey(c);
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(c);
  }
  return [...groups.entries()]
    .map(([key, members]) => ({
      key,
      project: members[0].compose_project || "",
      host: members[0].host,
      containers: members,
      running: members.filter((c) => c.state === "running").length,
      cpu: members.reduce((sum, c) => sum + (c.state === "running" ? Number(c.cpu) || 0 : 0), 0),
      memory: members.reduce((sum, c) => sum + (c.state === "running" ? Number(c.memory) || 0 : 0), 0),
    }))
    .sort((a, b) => (a.project === "") - (b.project === "") || a.key.localeCompare(b.key));
}

// Two hosts can each have a project with the same name.
export const groupKey = (c) => (c.compose_project ? `${c.compose_project} ${c.host || ""}` : "");
