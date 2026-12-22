// canvas: 320
// ticks: 1 1 2 2 2 2 2
// blend: add
// A glancing hit that folds onto a falling diagonal.
// Glow radii, ray length scale, ray width scale, opacity.
const POSES = [
  [20, 20, 1.04, 1, 1],
  [20, 19, 0.99, 0.95, 0.95],
  [20, 17, 0.98, 0.84, 0.86],
  [21, 14, 0.97, 0.72, 0.7],
  [23, 10, 0.95, 0.57, 0.5],
  [24, 5, 0.93, 0.39, 0.28],
  [24, 2, 0.9, 0.24, 0.08],
];

spark(0, (_, i) => {
  const [w, h, reach, width, alpha] = POSES[i];
  body(w, h, 15);
  ray('ray_left', -37 * reach, -9 * reach, 15 * width, 0.87);
  ray('ray_right', 28 * reach, 9 * reach, 12 * width, 0.72);
  if (i < 4) {
    ray('ray_up', 12 * width, -19 * width, 10 * width, 0.48);
    ray('ray_down', -2 * width, 24 * width, 13 * width, 0.6);
  }
  opacity(parent, alpha);
});
