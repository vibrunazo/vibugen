// canvas: 448
// ticks: 1 1 1 1 2 2 2
// blend: add
// A rightward sweep with a short kick up and back.
// Glow radii, ray length scale, ray width scale, opacity.
const POSES = [
  [28, 28, 1, 1, 1],
  [28, 26, 0.99, 0.95, 0.94],
  [28, 23, 0.98, 0.86, 0.83],
  [29, 19, 0.97, 0.76, 0.7],
  [31, 13, 0.96, 0.58, 0.51],
  [32, 7, 0.93, 0.42, 0.3],
  [32, 3, 0.9, 0.25, 0.08],
];

spark(0, (_, i) => {
  const [w, h, reach, width, alpha] = POSES[i];
  body(w, h, -4);
  ray('ray_right', 54 * reach, -4 * reach, 20 * width, 0.92);
  ray('ray_left', -42 * reach, 2 * reach, 15 * width, 0.77);
  if (i < 4) {
    ray('ray_up', -15 * width, -30 * width, 17 * width, 0.61);
    ray('ray_down', 7 * width, 28 * width, 13 * width, 0.5);
  }
  opacity(parent, alpha);
});
