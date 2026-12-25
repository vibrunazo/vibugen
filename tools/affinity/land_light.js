// canvas: 512
// ticks: 1 1 1 1 1 2 2 1
// blend: mix
// A small puff on the left and a lower one that slides farther to the right.
spark(3, (k, i) => {
  const alpha = [0.62, 0.6, 0.57, 0.52, 0.45, 0.33, 0.19, 0.08][i];
  landing(k, 0.5, 1.25, alpha, (side) => {
    const left = side('left', -53, 21, 6.8, 0.56);
    left('tail', 0, 0.59, 0.47);
    left('outer', 0.38, 1, 1);

    const right = side('right', 57, 24, 5.9, 0.65);
    right('tail', 0, 0.66, 0.4);
    right('outer', 0.48, 1, 1);
  });
});
