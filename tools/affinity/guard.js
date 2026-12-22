// canvas: 384
// ticks: 1 1 1 2 2 2 2 2
// blend: mix
// A blocked hit: a thin upright sliver of cool light that grows taller while it fades. It bows towards the attacker, on
// the left.
const PALE = '#e3e8f0';

// Strands of the sliver: [to the right, down, share of the height, width, bow]
const STRANDS = [[-1, 0, 1, 4.6, 5], [1.6, -3, 0.72, 2.6, 4], [-3.2, 4, 0.55, 1.8, 3.4], [3.4, 5, 0.46, 1.4, 2.6]];

function strand([x, y, share, width, bow], half, k) {
  const side = (way) => Array.from({ length: 11 }, (_, i) => {
    const s = i / 5 - 1;
    return [x + bow * share * s * s + way * width / 2 * (1 - s * s) * (1 - 0.35 * k), y * half / 40 + s * half * share];
  });
  return [...side(-1), ...side(1).reverse().slice(1, -1)];
}

spark(3, (k) => {
  const half = mix(15, 41, 1 - (1 - k) ** 1.8);
  const fill = radial([[0, WHITE, 1], [half * 0.4, WHITE, 0.95], [half * 0.75, PALE, 0.6], [half * 1.05, PALE, 0]]);
  shape('sliver', [strand(STRANDS[0], half, k)], fill, BLUR);
  shape('strands', STRANDS.slice(1).map((one) => strand(one, half, k)), fill, BLUR);
  opacity(parent, along([[0, 1], [0.3, 0.85], [0.5, 0.52], [0.62, 0.32], [0.95, 0.06]], k));
});
