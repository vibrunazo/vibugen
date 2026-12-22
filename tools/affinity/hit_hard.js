// canvas: 576
// ticks: 1 1 1 1 1 2 2 2 2
// blend: add
// Two long rays lead the blow. The upper one recedes as the sides draw level.
// Glow radii, side reach, side slope, upright scale, ray width scale, opacity.
const POSES = [
  [37, 37, 1, 0.32, 1, 1, 1],
  [37, 35, 0.99, 0.27, 0.96, 0.96, 0.96],
  [37, 33, 0.98, 0.2, 0.9, 0.92, 0.91],
  [37, 30, 0.97, 0.13, 0.81, 0.86, 0.84],
  [38, 26, 0.96, 0.07, 0.71, 0.78, 0.77],
  [40, 20, 0.94, 0.02, 0.55, 0.64, 0.63],
  [41, 14, 0.91, 0, 0.35, 0.49, 0.33],
  [42, 7, 0.87, 0, 0, 0.33, 0.21],
  [43, 3, 0.82, 0, 0, 0.21, 0.08],
];

spark(0, (_, i) => {
  const [w, h, reach, slope, upright, width, alpha] = POSES[i];
  body(w, h, -slope * 48, 0.72);
  ray('ray_left', -52 * reach, 58 * slope, 15 * width, 0.58);
  ray('ray_right', 69 * reach, -40 * slope, 18 * width, 0.76);
  if (upright) {
    ray('ray_up', 6 * upright, -62 * upright, 17 * upright, 0.68);
    ray('ray_down', 11 * upright, 39 * upright, 12 * upright, 0.42);
  }
  opacity(parent, alpha);
});
