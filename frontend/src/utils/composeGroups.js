// Turns containers into one entry per Compose project, sorted by name.
// Containers started without Compose come last, under an empty project.
export function groupByProject(containers) {
  const groups = new Map();
  for (const c of containers) {
    const project = c.compose_project || "";
    if (!groups.has(project)) groups.set(project, []);
    groups.get(project).push(c);
  }
  return [...groups.entries()]
    .sort(([a], [b]) => (a === "") - (b === "") || a.localeCompare(b))
    .map(([project, members]) => ({
      project,
      containers: members,
      running: members.filter((c) => c.state === "running").length,
      cpu: members.reduce((sum, c) => sum + (c.state === "running" ? Number(c.cpu) || 0 : 0), 0),
      memory: members.reduce((sum, c) => sum + (c.state === "running" ? Number(c.memory) || 0 : 0), 0),
    }));
}
