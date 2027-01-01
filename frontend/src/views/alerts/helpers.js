export function formatSourceType(source) {
  const map = {
    logs: 'Logs',
    events: 'Events',
    metrics: 'Metrics',
    k8s_events: 'Kubernetes',
    host: 'Host',
    log: 'Logs',
    metric: 'Metrics',
    event: 'Events',
  };
  return map[source] || source || 'Unknown';
}

export function sourceClass(source) {
  const key = (source || '').replace(/s$/, '');
  if (key === 'log') return 'logs';
  if (key === 'metric') return 'metrics';
  if (key === 'event') return 'events';
  if (source === 'k8s_events') return 'k8s_events';
  return source || 'logs';
}
