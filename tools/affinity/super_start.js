// canvas: 576
// ticks: 3 2 3 2 3 2 3 2 3 2 2 3
// blend: add
// Each streak comes in on its own line. The thin end reaches the axis first.
// Name, first frame, frames in flight, angle, reach, width at the broad end, light.
const STREAKS = [
  ['low_left', -2, 4, 154, 51, 3.6, 0.8],
  ['right', -1, 4, 9, 49, 3.8, 0.79],
  ['high_right', 0, 4, -58, 58, 5.6, 1],
  ['left', 1, 4, -153, 55, 4.9, 0.96],
  ['below', 2, 4, 78, 46, 4.1, 0.84],
  ['above', 3, 3, -81, 44, 3.2, 0.74],
  ['upper_left', 4, 4, -119, 55, 5.4, 1],
  ['across', 5, 4, -9, 56, 3.7, 0.82],
  ['back', 6, 4, 145, 50, 4.8, 1],
  ['low_right', 7, 3, 31, 44, 4.1, 0.9],
];

function drawStreak([name, first, count, degrees, reach, width, light], i) {
  if (i < first || i >= first + count) return;
  const age = (i - first) / count;
  const outer = reach * (1 - age ** 1.5);
  const inner = reach * 0.17 * (1 - clamp(age * 3)) ** 2;
  const angle = degrees * Math.PI / 180;
  const c = Math.cos(angle), s = Math.sin(angle);
  const point = (t, side) => {
    const r = mix(inner, outer, t), offset = width * side * (1 - 0.46 * age);
    return [c * r - s * offset, s * r + c * offset];
  };
  const ice = '#e2f3ff';
  const fill = radial([
    [inner, WHITE, 0.36 * light], [mix(inner, outer, 0.36), WHITE, 0.68 * light],
    [mix(inner, outer, 0.65), WHITE, light], [outer * 0.83, ice, 0.75 * light], [outer, ice, 0],
  ]);
  curve('streak_' + name, point(0, 0), [
    [point(0.45, -0.12), point(0.82, -0.27), point(1, -0.52)],
    [point(0.96, -0.14), point(0.94, 0.22), point(0.92, 0.5)],
    [point(0.7, 0.25), point(0.34, 0.1), point(0, 0)],
  ], fill, 0.61);
}

spark(0, (_, i) => {
  for (const streak of STREAKS) drawStreak(streak, i);
  if (i >= 9) {
    const r = [3.9, 3.2, 2.1][i - 9];
    curve('glint', [-r, 0.32 * r], [
      [[-0.5, -0.88], [0, -0.82], [r, -0.32 * r]],
      [[0.4, 0.9], [0, 1], [-r, 0.32 * r]],
    ], radial([[0, WHITE, 1], [r, WHITE, 0]]), 0.26);
  }
  opacity(parent, along([[0, 1], [5, 1], [7, 0.76], [8, 0.59], [9, 0.54], [10, 0.31], [11, 0.095]], i));
});
