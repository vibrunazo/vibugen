// canvas: 160
// ticks: 3 3 3 3 3 3 3 3 3
// blend: mix
// All four lobes share the same light from above. Keep their overlaps inside the puff.
function lobe(name, x, y, w, h, fill, blur) {
  const p = (u, v) => [x + u * w, y + v * h];
  curve('lobe_' + name, p(-1, 0), [
    [p(-1, -0.53), p(-0.51, -1), p(0, -1)],
    [p(0.6, -1), p(1, -0.49), p(1, 0)],
    [p(1, 0.62), p(0.52, 1), p(0, 1)],
    [p(-0.6, 1), p(-1, 0.49), p(-1, 0)],
  ], fill, blur);
}

spark(3, (_, i) => {
  const k = i / 8;
  const swell = 1 - (1 - k) ** 1.9;
  const size = mix(0.46, 1, swell);
  const spread = mix(0.36, 1, swell);
  const x = -k, y = -3.1 - 2.6 * k;
  const blur = mix(0.52, 1.55, k);
  const fill = downward([
    [y - 7 * size, '#fafafa'], [y - size, '#e9e9e9'], [y + 6 * size, '#cbcbcb'],
  ]);
  const puff = (name, u, v, w, h) =>
    lobe(name, x + u * spread, y + v * spread, w * size, h * size, fill, blur);
  puff('left', -4.8, 0.7, 4, 3.7);
  puff('base', 0.6, 1.9, 5.6, 4.5);
  puff('right', 4.5, -0.6, 4.2, 4);
  puff('top', -1.8, -2.2, 5, 4.9);
  opacity(parent, [0.79, 0.75, 0.69, 0.61, 0.51, 0.4, 0.29, 0.18, 0.085][i]);
});
