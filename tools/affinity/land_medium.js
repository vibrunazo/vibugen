// canvas: 576
// ticks: 1 1 1 1 1 2 2 1
// blend: mix
// The longer left roll sits low. The right curls up over a short shoulder.
spark(3, (k, i) => {
  const alpha = [0.69, 0.65, 0.59, 0.52, 0.43, 0.32, 0.19, 0.08][i];
  landing(k, 0.44, 1.7, alpha, (side) => {
    const left = side('left', -63, 32, 10, 0.63);
    left('tail', 0, 0.44, 0.38);
    left('middle', 0.21, 0.67, 0.72);
    left('outer', 0.54, 1, 1);

    const right = side('right', 59, 29, 11.2, 0.55);
    right('tail', 0, 0.44, 0.29);
    right('middle', 0.24, 0.68, 0.61);
    right('outer', 0.49, 1, 1);
  });
});
