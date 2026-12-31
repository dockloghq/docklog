// A slot is one channel in the editor. The API can return several channels of a
// type and none of another; every type shows at least one, blank if need be.
// `type` is the slot's own key, `kind` the real channel type.
export function buildChannelSlots(channelTypes, channels) {
  return (channelTypes || []).flatMap((info) => {
    const stored = (channels || []).filter((c) => c.type === info.type);
    if (stored.length === 0) return [newChannelSlot(info, info.type)];
    return stored.map((channel, index) => ({
      ...info,
      // The first keeps the plain key, so links such as ?channel=slack still work.
      type: index === 0 ? info.type : `${info.type}-${channel.id}`,
      kind: info.type,
      kindLabel: info.label,
      label: channel.name || info.label,
      stored: channel,
    }));
  });
}

export function newChannelSlot(info, key) {
  return { ...info, type: key, kind: info.type, kindLabel: info.label, label: info.label, stored: null };
}
