import { groupByProject, groupKey } from "./composeGroups";

const fileName = (path) => path.split("/").pop();

// One entry per Compose project and host, with the stacks that were made in
// DockLog but have no container yet. own: { host: [project names] }.
export function buildStacks(containers, own = {}) {
  const stacks = groupByProject(containers).map((group) => {
    const first = group.containers.find((c) => c.compose_dir) || group.containers[0];
    return {
      ...group,
      key: group.project ? group.key : "standalone",
      title: group.project || "Standalone Containers",
      standalone: !group.project,
      own: (own[group.host] || []).includes(group.project),
      workingDir: group.project ? first.compose_dir || "" : "",
      configFile: group.project ? (first.compose_files || "").split(",").filter(Boolean).map(fileName).join(", ") : "",
      containers: [...group.containers].sort((a, b) =>
        (a.compose_service || a.name).localeCompare(b.compose_service || b.name)),
    };
  });
  for (const [host, projects] of Object.entries(own)) {
    for (const project of projects) {
      const key = groupKey({ compose_project: project, host });
      if (stacks.some((s) => s.key === key)) continue;
      stacks.push({
        key, project, host, title: project, standalone: false, own: true,
        workingDir: "", configFile: "docker-compose.yml", containers: [], running: 0, cpu: 0, memory: 0,
      });
    }
  }
  for (const stack of stacks) stack.shown = stack.containers;
  return stacks.sort((a, b) => a.standalone - b.standalone || a.key.localeCompare(b.key));
}

// Keeps all containers of a stack in "containers", because its buttons act on
// all of them, and puts those that match the search in "shown".
export function searchStacks(stacks, text) {
  const q = text.trim().toLowerCase();
  if (!q) return stacks;
  return stacks.flatMap((stack) => {
    if (stack.title.toLowerCase().includes(q)) return [stack];
    const shown = stack.containers.filter((c) =>
      [c.name, c.compose_service, c.image, c.id].some((value) => value?.toLowerCase().includes(q)));
    return shown.length ? [{ ...stack, shown }] : [];
  });
}
