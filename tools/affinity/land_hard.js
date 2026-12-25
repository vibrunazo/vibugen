// canvas: 608
// ticks: 1 1 1 2 2 2 2 2 2 2
// blend: mix
// The left side rolls out in a long fold. A small lip runs ahead on the right.
spark(4, (k, i) => {
  const alpha = [0.75, 0.7, 0.65, 0.59, 0.51, 0.42, 0.33, 0.25, 0.16, 0.07][i];
  landing(k, 0.28, 2.6, alpha, (side) => {
    const left = side('left', -68, 40, 16, 0.59);
    left('tail', 0, 0.37, 0.21);
    left('middle', 0.19, 0.54, 0.46);
    left('shoulder', 0.38, 0.8, 0.8);
    left('outer', 0.57, 1, 1);

    const right = side('right', 63, 36, 17.6, 0.55);
    right('tail', 0, 0.42, 0.25);
    right('middle', 0.2, 0.61, 0.59);
    right('outer', 0.42, 0.91, 1);
    right('lip', 0.74, 1, 0.42);
  });
});
