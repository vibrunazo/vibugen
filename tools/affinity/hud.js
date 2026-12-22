// canvas: 1920 1440
// pixels per unit: 6
// digit step: 14
// marker step: -9
// name outline: 0.67
// The arena's display: bars, timer, round markers and round words, each where it stands on a 320x240 screen.
// A top-level layer is one picture. Player 2's side is player 1's mirrored, so only player 1's is drawn, and the light
// comes from straight above to suit both. The digits lie on top of each other at the tens' place, and the words on top
// of each other. `name` is no picture: the game writes the fighters' names itself, and this one shows where, how big and
// in which font. `_scene` is a fight to judge the rest against; a layer whose name starts with an underscore is not part of
// the display.
const LIGHT = '#f4f6f8';
const INK = '#0c1015'; // around everything light, so that a bright stage cannot wash it out
const FONT = 'Permanent Marker', STYLE = 'Regular'; // Apache License 2.0
const NAME_FONT = 'Protest Riot'; // SIL Open Font License 1.1; the game has to ship this one
const CAPITAL = 0.73;  // the height of its capitals and digits, as a share of its size
const MIDDLE = 160;

// What fills a bar: its light, its middle and its shaded tone
const LIFE = ['#ffffff', '#e9eef2', '#a3b2c0'];
const LOST = ['#d2ab8c', '#b78d6d', '#80604a']; // the life the last blows took
const POWER = ['#cfdeec', '#a5bbd0', '#647d97'];

// The bars, clockwise from the top left corner. They grow towards the timer.
const LIFE_BAR = [[14, 10], [142, 10], [138, 22], [17, 18.5]];
const POWER_BAR = [[18.6, 21.6], [94, 23.8], [92.2, 29.2], [20.2, 27.1]];
const LIFE_BED = 1.7, POWER_BED = 1.4; // how far inside a bar's edge the fill lies

const top = (points) => Math.min(...points.map(([, y]) => y));
const bottom = (points) => Math.max(...points.map(([, y]) => y));
const lower = (points, by) => points.map(([x, y]) => [x, y + by]);

/** The frame: ink, heavier below, then a rim that catches the light, then a sunken bed. */
function frame(name, bar, deep) {
  layer(name);
  const [from, to] = [top(bar), bottom(bar)];
  halo(slab('ink', lower(inset(bar, -0.9), 0.4), 1.6, solid(INK)), 1.8, INK, 0.55, 0.2);
  slab('rim', bar, 1.2, downward([[from, '#ffffff'], [mix(from, to, 0.4), '#9aa7b3'], [to, '#4c5863']]));
  slab('bed', inset(bar, deep - 0.7), 0.8, downward([[from, '#04070a'], [mix(from, to, 0.5), '#121920'], [to, '#2c3843']]));
}

/** A fill, shaded in two tones with a line of gloss. Any upright cut through it leaves a good end. */
function filling(name, bar, deep, [light, middle, shade]) {
  layer(name);
  const inner = inset(bar, deep), [from, to] = [top(inner), bottom(inner)];
  slab('fill', inner, 0.6, downward([[from, light], [mix(from, to, 0.55), middle], [to, middle]]));
  slab('shade', band(inner, 0.58, 1), 0.5, downward([[from, shade, 0.55], [to, shade, 1]]));
  slab('gloss', band(inset(inner, 0.5), 0.02, 0.2), 0.3, solid('#ffffff', 0.75));
}

/** A round marker: a socket, with a lit ball in it once the round is won. */
function marker(name, [x, y], won) {
  layer(name);
  const disc = (part, r, fill, dy = 0) => bar(part, x - r, y - r + dy, 2 * r, 2 * r, r, fill);
  halo(disc('ink', 4.1, solid(INK), 0.3), 1.8, INK, 0.55, 0.2);
  disc('rim', 3.4, downward([[y - 3.4, '#ffffff'], [y - 0.7, '#9aa7b3'], [y + 3.4, '#4c5863']]));
  disc('bed', 2.6, downward([[y - 2.6, '#04070a'], [y + 2.6, '#2c3843']]));
  if (won) disc('ball', 2.6, radial([[0, '#ffffff', 1], [1.6, '#f1f4f7', 1], [3.4, '#b4c1cd', 1], [4.6, '#7d8e9e', 1]], 1, 0, [x, y - 1.2]));
}

/** Light lettering with a soft edge of ink, `height` tall, centered on x and y. */
function lettering(name, words, x, y, height) {
  layer(name);
  halo(text('text', words, x, y + height / 2, height / CAPITAL, FONT, STYLE, solid(LIGHT)), 2.4, INK, 0.95, 0.5);
}

design('digit_9 word_final_round', () => {
  layer('_scene');
  bar('stage', 0, 0, 320, 240, 0, solid('#284838'));
  bar('floor', 0, 200, 320, 40, 0, solid('#213c2f'));
  for (const [side, x, tone] of [['left', 112, '#8d9ba6'], ['right', 208, '#5b6973']]) {
    bar(`${side}_body`, x - 13, 158, 26, 42, 13, solid(tone));
    bar(`${side}_head`, x - 9, 138, 18, 18, 9, solid(tone));
  }

  frame('life_frame', LIFE_BAR, LIFE_BED);
  filling('life_lost', LIFE_BAR, LIFE_BED, LOST);
  filling('life_fill', LIFE_BAR, LIFE_BED, LIFE);
  frame('power_frame', POWER_BAR, POWER_BED);
  filling('power_fill', POWER_BAR, POWER_BED, POWER);
  marker('round_open', [132, 28.5], false);
  marker('round_won', [132, 28.5], true);
  layer('name');
  halo(text('text', 'Bola', 21, 37.6, 23 / 3, NAME_FONT, 'Regular', solid(LIGHT), 0), NAME_OUTLINE, INK, 1, 1);

  for (let n = 0; n < 10; n++) lettering(`digit_${n}`, `${n}`, MIDDLE - DIGIT_STEP / 2, 19, 16);
  for (const [name, words, height] of [['round_1', 'Round 1', 20], ['round_2', 'Round 2', 20],
    ['final_round', 'Final Round', 20], ['fight', 'Fight', 26], ['ko', 'KO', 34]])
    lettering(`word_${name}`, words, MIDDLE, 82, height);
});
