// canvas: 576
// ticks: 1 1 1 1 1 1 1 1 2
// blend: add
// Four ray ends slip free while the glow goes out.
// Glow radii, ray width scale, opacity.
const POSES = [
  [33, 33, 1, 1],
  [33, 30, 0.91, 0.94],
  [33, 25, 0.78, 0.84],
  [29, 14, 0.66, 0.73],
  [24, 6, 0.58, 0.56],
  [0, 0, 0.51, 0.45],
  [0, 0, 0.44, 0.33],
  [0, 0, 0.37, 0.2],
  [0, 0, 0.3, 0.095],
];

function release(name, x, y, width, light, i) {
  if (i < 3) {
    const scale = 1 - i * 0.07;
    ray(name, x * scale, y * scale, width, light);
    return;
  }
  // The root catches up with the tip. Fade both ends along the length of the streak.
  const start = [0.12, 0.36, 0.51, 0.62, 0.71, 0.78][i - 3];
  const end = 0.84 + (i - 3) * 0.026;
  const reach = Math.hypot(x, y);
  const p = (t, side) => {
    const at = mix(start, end, t);
    return [x * at - y / reach * side * width, y * at + x / reach * side * width];
  };
  const fill = radial([
    [0, WHITE, 0], [reach * start, WHITE, 0], [reach * mix(start, end, 0.46), WHITE, light],
    [reach * mix(start, end, 0.72), CREAM, 0.72 * light], [reach * end, CREAM, 0],
  ]);
  curve(name, p(0, -0.065), [
    [p(0.32, -0.07), p(0.74, -0.055), p(1, 0)],
    [p(0.74, 0.055), p(0.32, 0.07), p(0, 0.065)],
  ], fill, Math.min(0.46, width * 0.06));
}

spark(0, (_, i) => {
  const [w, h, width, alpha] = POSES[i];
  if (w) body(w, h, -25);
  release('ray_right', 59, -32, 21 * width, 0.92, i);
  release('ray_left', -46, 13, 16 * width, 0.62, i);
  release('ray_up', -28, -33, 13 * width, 0.53, i);
  release('ray_down', 17, 54, 18 * width, 0.78, i);
  opacity(parent, alpha);
});
