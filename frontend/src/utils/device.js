// Touch screens report a tap as a hover, so a card that opens on hover would
// cover what was tapped.
export const canHover = () => window.matchMedia("(hover: hover)").matches;
