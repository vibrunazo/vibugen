// Drawing helpers shared by the scripts in this folder. build.py puts this file in front of each script and runs both
// inside Affinity through its MCP server, after a line that sets:
//   WORK    the working folder on the Desktop, the only place Affinity scripts may read and write
//   NAME    the design
//   CANVAS  the width and height of the canvas, in pixels
//   ORIGIN  the pixel, across and down, that positions are measured from
//   UNIT    canvas pixels for each pixel of a 320x240 screen
//   TICKS   how many ticks each frame shows, at 60 ticks a second (none for the display)
//   LAYERS  the names its top-level layers have to have
//
// Every length is in pixels of a 320x240 screen. A spark's positions are measured from the axis, the point where the hit
// happened, which is the middle of its square canvas; the display's from the screen's top left corner. y points down.
// Angles are in degrees, 0 to the right, clockwise.
'use strict';
const { Document, FileExportArea, FileExportOptions, NewDocumentOptions } = require('/document.js');
const { UnitType } = require('/units.js');
const { RasterFormat } = require('/rasterobject.js');
const { CurveBuilder, PolyCurve, Rectangle, Transform, WindingOrder } = require('/geometry.js');
const { ShapeCornerType, ShapeRectangle } = require('/shapes.js');
const { ArtTextNodeDefinition, ContainerNodeDefinition, PolyCurveNodeDefinition, ShapeNodeDefinition } = require('/nodes.js');
const { BlendMode, FillDescriptor, GradientFill, GradientFillType, SolidFill } = require('/fills.js');
const { ColourStop, Gradient, RGBA8 } = require('/colours.js');
const { LineStyleDescriptor } = require('/linestyle.js');
const { AddChildNodesCommandBuilder, DocumentCommand } = require('/commands.js');
const { Selection } = require('/selections.js');
const { GaussianBlurLayerEffect, OuterShadowLayerEffect } = require('/layereffects.js');
const { FontFamily } = require('/fonts.js');
const { StoryBuilder } = require('/storybuilder.js');

let doc = null;
let parent = null; // the frame being drawn

// ---------------------------------------------------------------- numbers

const clamp = (v, low = 0, high = 1) => Math.min(high, Math.max(low, v));
const mix = (a, b, k) => a + (b - a) * k;

/** Follows a line through [position, value] points. */
function along(points, at) {
  const next = points.findIndex(([position]) => position > at);
  if (next < 0) return points[points.length - 1][1];
  if (next === 0) return points[0][1];
  const [[from, a], [to, b]] = [points[next - 1], points[next]];
  return mix(a, b, (at - from) / (to - from));
}

// ---------------------------------------------------------------- Affinity

const colour = (hex, alpha = 1) => {
  const v = parseInt(hex.slice(1), 16);
  return RGBA8((v >> 16) & 255, (v >> 8) & 255, v & 255, Math.round(clamp(alpha) * 255));
};
const px = (v) => v * UNIT + ORIGIN;
const run = (command) => { doc.executeCommand(command); return command; };
const only = (node) => Selection.create(doc, [node]);
const show = (node, visible) => run(DocumentCommand.createSetVisibility(only(node), visible));
const frames = () => doc.currentSpread.children.toArray();
const labelOf = (node) => node.userDescription || node.defaultDescription;

/** Stops are [distance from `at`, colour, alpha]. Stretch vertically by aspect, then rotate in radians. */
function radial(stops, aspect = 1, angle = 0, at = [0, 0]) {
  const reach = stops[stops.length - 1][0];
  const list = stops.map(([distance, hex, alpha]) => new ColourStop(colour(hex, alpha), distance / reach, 0.5, 0));
  const place = Transform.createTranslate(px(at[0]), px(at[1]))
    .multiply(Transform.createRotate(angle)).multiply(Transform.createScale(reach * UNIT, reach * UNIT * aspect));
  return FillDescriptor.create(GradientFill.create(Gradient.create(list), GradientFillType.Elliptical), false, place, BlendMode.Normal, true);
}

function add(definition, name, target) {
  const builder = AddChildNodesCommandBuilder.create();
  builder.setInsertionTarget(target); // always given: without one, Affinity draws into the last active layer
  definition.userDescription = name;
  builder.addNode(definition);
  return run(builder.createCommand(false)).newNodes[0];
}

const opacity = (node, value) => run(DocumentCommand.createSetOpacity(only(node), clamp(value)));

/** Softens a layer with a live Gaussian blur. */
function soften(node, radius) {
  if (!radius) return;
  const effect = GaussianBlurLayerEffect.create();
  effect.radius = radius * UNIT;
  effect.enabled = true;
  run(DocumentCommand.createSetGaussianBlurLayerEffect(only(node), effect));
}

function addCurves(name, curves, fill, blur) {
  const definition = PolyCurveNodeDefinition.create(curves, fill, FillDescriptor.createNone(), LineStyleDescriptor.createDefault(0));
  const node = add(definition, name, parent);
  run(DocumentCommand.createSetWindingMode(only(node), WindingOrder.NonZero)); // overlaps add up instead of cutting holes
  soften(node, blur);
  return node;
}

/** Adds one named shape made of closed polygons, softened by `blur`. */
function shape(name, polygons, fill, blur) {
  if (!polygons.length) return;
  const curves = PolyCurve.create();
  for (const polygon of polygons) {
    const builder = CurveBuilder.create();
    builder.beginXY(px(polygon[0][0]), px(polygon[0][1]));
    for (const [x, y] of polygon.slice(1)) builder.lineToXY(px(x), px(y));
    builder.close();
    curves.addCurve(builder.createCurve());
  }
  addCurves(name, curves, fill, blur);
}

// ---------------------------------------------------------------- the display's parts

const solid = (hex, alpha = 1) => FillDescriptor.create(SolidFill.create(colour(hex, alpha)), false, Transform.createIdentity(), BlendMode.Normal, true);

/** Light from above: stops are [height on the screen, colour, alpha], from the top down. */
function downward(stops) {
  const top = stops[0][0], reach = stops[stops.length - 1][0] - top;
  const list = stops.map(([y, hex, alpha = 1]) => new ColourStop(colour(hex, alpha), (y - top) / reach, 0.5, 0));
  const place = Transform.createTranslate(px(0), px(top))
    .multiply(Transform.createRotate(Math.PI / 2)).multiply(Transform.createScale(reach * UNIT, reach * UNIT));
  return FillDescriptor.create(GradientFill.create(Gradient.create(list), GradientFillType.Linear), false, place, BlendMode.Normal, true);
}

/** Moves the sides of a convex shape, given clockwise, inwards by `by`, or outwards when it is negative. */
function inset(points, by) {
  const sides = points.map(([x, y], i) => {
    const [x2, y2] = points[(i + 1) % points.length], long = Math.hypot(x2 - x, y2 - y);
    const [dx, dy] = [(x2 - x) / long, (y2 - y) / long];
    return { x: x - dy * by, y: y + dx * by, dx, dy };
  });
  return sides.map((b, i) => {
    const a = sides[(i + sides.length - 1) % sides.length];
    const t = ((b.x - a.x) * b.dy - (b.y - a.y) * b.dx) / (a.dx * b.dy - a.dy * b.dx);
    return [a.x + a.dx * t, a.y + a.dy * t];
  });
}

/** The part of a four-sided shape, given clockwise from its top left, between two shares of its height. */
function band([a, b, c, d], from, to) {
  const at = ([x, y], [x2, y2], k) => [mix(x, x2, k), mix(y, y2, k)];
  return [at(a, d, from), at(b, c, from), at(b, c, to), at(a, d, to)];
}

/** Adds a named shape with straight sides and rounded corners. */
function slab(name, points, radius, fill, blur = 0) {
  const toward = ([x, y], [x2, y2], by) => {
    const k = Math.min(0.5, by / Math.hypot(x2 - x, y2 - y));
    return [mix(x, x2, k), mix(y, y2, k)];
  };
  const builder = CurveBuilder.create();
  points.forEach((point, i) => {
    const start = toward(point, points[(i + points.length - 1) % points.length], radius), end = toward(point, points[(i + 1) % points.length], radius);
    if (i) builder.lineToXY(...start.map(px)); else builder.beginXY(...start.map(px));
    builder.addBezierXY(...[toward(start, point, 0.55 * radius), toward(end, point, 0.55 * radius), end].flat().map(px));
  });
  builder.close();
  const curves = PolyCurve.create();
  curves.addCurve(builder.createCurve());
  return addCurves(name, curves, fill, blur);
}

/** Adds a top-level layer that the shapes after it go into. */
function layer(name) {
  parent = add(ContainerNodeDefinition.create(name), name, doc.currentSpread);
  return parent;
}

/** A rectangle with rounded corners that stays one in Affinity: its sides and its corner radius can be edited there. */
function bar(name, x, y, w, h, radius, fill) {
  const shape = ShapeRectangle.create();
  const [across, down] = [w * UNIT, h * UNIT];
  shape.setAbsoluteSizes(true, across, down);
  for (const corner of [shape.topLeft, shape.topRight, shape.bottomLeft, shape.bottomRight])
    corner.assign({ cornerType: ShapeCornerType.Round, radius: radius * UNIT }, across, down);
  const box = new Rectangle(px(x), px(y), across, down);
  return add(ShapeNodeDefinition.create(shape, box, fill, FillDescriptor.createNone(), LineStyleDescriptor.createDefault(0), null), name, parent);
}

/**
 * A font's face by its name, such as Bold. Asked for one it does not have, Affinity draws another and says nothing, and
 * the faces of a variable font all give the same weight.
 */
function face(family, style) {
  const found = FontFamily.all.find((one) => one.name === family)?.fonts.find((one) => one.traitsName === style);
  if (!found) throw new Error(`the font ${family} ${style} is not installed`);
  return found;
}

/**
 * Live text with its baseline at y. `size` is the font's em, in screen pixels. `anchor` is the share of its ink that lies
 * to the left of x: 0.5 centers it there, 0 starts it there.
 */
function text(name, words, x, y, size, family, style, fill, anchor = 0.5) {
  const builder = StoryBuilder.create();
  builder.setToArtisticTextDefaultStyle(96, RasterFormat.RGBA8);
  const look = builder.glyphAtts;
  look.font = face(family, style);
  look.height = size * UNIT;
  look.brushFill = fill;
  builder.setGlyphAtts(look);
  builder.addText(words);
  const node = add(ArtTextNodeDefinition.createFromStoryBuilder({ x: px(x), y: px(y) }, builder), name, parent);
  const box = node.getSpreadBaseBox();
  run(DocumentCommand.createTransform(only(node), Transform.createTranslate(px(x) - box.x - box.width * anchor, 0)));
  return node;
}

/** Tells build.py where the live text in the layer `label` is, how big and in which font: its em and its box, in pixels. */
function tellText(label) {
  const node = frames().find((one) => labelOf(one) === label).children.toArray().find((one) => one.isArtTextNode);
  if (!node) throw new Error(`the layer ${label} has no live text`);
  const [across, slant, , lean, down] = String(node.storyInterface.scalarDomainTransform).split(',').map(Number);
  if (Math.abs(slant) + Math.abs(lean) + Math.abs(across - down) > 0.001) throw new Error(`the text in ${label} is turned or stretched`);
  const look = node.story.getGlyphAtts(0), box = node.getSpreadBaseBox();
  const told = { words: node.story.text, font: look.font.familyName, em: look.height * down, box: [box.x, box.y, box.width, box.height] };
  console.log(`text ${label} ${JSON.stringify(told)}`);
}

/** A soft edge all around a layer, live like the blurs. `solidity` is how far out it stays dense, from 0 to 1. */
function halo(node, width, hex, alpha, solidity) {
  const effect = OuterShadowLayerEffect.create();
  effect.radius = width * UNIT;
  effect.offset = 0;
  effect.colour = colour(hex);
  effect.opacity = alpha;
  effect.intensity = solidity;
  effect.enabled = true;
  run(DocumentCommand.createSetOuterShadowLayerEffect(only(node), effect, 0));
}

// ---------------------------------------------------------------- a whole design

/** Exports every top-level layer by itself, on the whole canvas. */
function exportFrames() {
  const all = frames();
  for (const node of all) show(node, false);
  for (const node of all) {
    show(node, true);
    doc.export(`${WORK}/out/${labelOf(node)}.png`, FileExportOptions.createWithPresetName('PNG'), FileExportArea.createForWholeDocument(), null);
    show(node, false);
  }
  if (LAYERS.includes('name')) tellText('name');
  console.log(`${NAME}: exported ${all.length} layers`);
}

/** Only one session may work in Affinity at a time, and a document open there may be somebody's. */
function alone() {
  if (Document.all.length) throw new Error('a document is already open in Affinity: close it first, or ask whose it is');
}

/** Makes `doc` a new empty document of the canvas's size. */
function begin() {
  alone();
  const options = NewDocumentOptions.createDefault();
  options.units = UnitType.Pixel;
  options.dpi = 96;
  [options.width, options.height] = CANVAS;
  options.rasterFormat = RasterFormat.RGBA8;
  options.isTransparentBackground = true;
  options.createArtboard = false;
  options.marginsEnabled = false;
  doc = Document.create(options);
}

/**
 * Runs `work` on `doc`, then always saves the document into the working folder and closes it. build.py takes the
 * "saved" line as the sign that nothing went wrong.
 */
function finish(path, work) {
  try {
    work();
  } finally {
    doc.saveAs(path);
    doc.close();
  }
  console.log(`${NAME}: saved`);
}

/**
 * Draws a spark: calls `paint(k, i)` once per frame, with `k` how far the middle of that frame is through the spark, from
 * 0 to 1, and i its index. Then it exports the frames and saves the design with only frame `open` visible.
 */
function spark(open, paint) {
  begin();
  finish(`${WORK}/out/${NAME}.afdesign`, () => {
    const total = TICKS.reduce((sum, ticks) => sum + ticks, 0);
    let start = 0;
    TICKS.forEach((ticks, i) => {
      const name = `frame_${String(i).padStart(2, '0')}`;
      parent = add(ContainerNodeDefinition.create(name), name, doc.currentSpread);
      paint((start + ticks / 2) / total, i);
      start += ticks;
    });
    exportFrames();
    show(frames()[open], true);
  });
}

/**
 * Draws a design of parts: `paint` adds the layers. Then it exports each and saves the design with the parts visible.
 * Digits and words lie on top of each other, so of those only the ones named in `shown` are.
 */
function design(shown, paint) {
  begin();
  finish(`${WORK}/out/${NAME}.afdesign`, () => {
    paint();
    exportFrames();
    for (const node of frames())
      if (!/^(digit|word)_/.test(labelOf(node)) || shown.split(' ').includes(labelOf(node))) show(node, true);
  });
}

// ---------------------------------------------------------------- light

const WHITE = '#ffffff', CREAM = '#fff8e5';
const BLUR = 0.5;

/** A closed path with a live fill and soft edge. Coordinates are relative to the hit. */
function curve(name, start, segments, fill, blur) {
  const builder = CurveBuilder.create();
  builder.beginXY(...start.map(px));
  for (const segment of segments) builder.addBezierXY(...segment.flat().map(px));
  builder.close();
  const curves = PolyCurve.create();
  curves.addCurve(builder.createCurve());
  addCurves(name, curves, fill, blur);
}

// ---------------------------------------------------------------- landing dust

/** Measure time between the first and last poses. Even on a hard fall the dust spreads in the first few ticks.
 * It starts at `from` of its reach: light and medium dust is drawn behind the body, and must come out from under it. */
function landing(k, from, lift, alpha, paint) {
  const total = TICKS.reduce((sum, ticks) => sum + ticks, 0);
  const first = TICKS[0] / 2, last = total - TICKS[TICKS.length - 1] / 2;
  const t = clamp((k * total - first) / (last - first));
  const travel = 1 - (1 - t) ** (1 + total * 0.16);
  const swell = 1 - (1 - t) ** 1.8;
  const rise = lift * t * t;
  const blur = mix(0.46, 1.45, t);

  function side(name, reach, width, height, lean) {
    const edge = Math.abs(reach) * mix(from, 1, travel);
    const span = width * mix(0.48, 1, swell);
    const high = height * mix(0.22, 1, swell);
    const fill = downward([
      [-rise - high, '#fafafa'], [-rise - high * 0.55, '#e9e9e9'], [-rise, '#cbcbcb'],
    ]);
    // Measure each lobe from the tail towards the outer edge. The crest rolls forward.
    return (part, start, to, size) => {
      const x = edge - span * (1 - start), w = span * (to - start), h = high * size;
      const crest = mix(0.45, lean, swell);
      const p = (u, v) => [Math.sign(reach) * (x + u * w), -rise - v * h];
      curve('lobe_' + name + '_' + part, p(0, 0.12), [
        [p(0, 0.56), p(crest - 0.32, 1), p(crest, 1)],
        [p(crest + 0.26, 1), p(1, 0.76), p(1, 0.36)],
        [p(1, 0.06), p(0.87, 0), p(0.63, 0)],
        [p(0.31, 0), p(0, -0.02), p(0, 0.12)],
      ], fill, blur);
    };
  }
  paint(side);
  opacity(parent, alpha);
}

// ---------------------------------------------------------------- sparks

/** Let the light fall away inside the curve. Stretch only the faint outer stops for a heavier hit. */
function body(w, h, tilt, intensity = 1) {
  const angle = tilt * Math.PI / 180;
  const c = Math.cos(angle), s = Math.sin(angle);
  const p = (x, y) => [c * w * x - s * h * y, s * w * x + c * h * y];
  const hot = Math.min(5, w * 0.2);
  const fill = radial([
    [0, WHITE, intensity], [hot * 0.5, WHITE, 0.83 * intensity], [hot, WHITE, 0.52 * intensity],
    [w * 0.34, WHITE, 0.21 * intensity], [w * 0.54, WHITE, 0.087],
    [w * 0.72, WHITE, 0.03], [w * 0.88, WHITE, 0.006], [w, WHITE, 0],
  ], h / w, angle);
  curve('body', p(-1, 0), [
    [p(-1, -0.6), p(-0.46, -1), p(0, -1)],
    [p(0.65, -1), p(1, -0.44), p(1, 0)],
    [p(1, 0.52), p(0.43, 1), p(0, 1)],
    [p(-0.57, 1), p(-1, 0.48), p(-1, 0)],
  ], fill, Math.min(1.15, h * 0.2));
}

/** Pinch the sides in near the root and let the narrow tail disappear before the tip. */
function ray(name, x, y, width, light) {
  const reach = Math.hypot(x, y);
  const p = (t, side) => [x * t - y / reach * side * width, y * t + x / reach * side * width];
  const fill = radial([
    [0, WHITE, light], [reach * 0.22, WHITE, 0.68 * light],
    [reach * 0.52, WHITE, 0.43 * light], [reach * 0.78, CREAM, 0.23 * light], [reach, CREAM, 0],
  ]);
  curve(name, p(-0.025, -0.26), [
    [p(0.1, -0.1), p(0.35, -0.062), p(1, 0)],
    [p(0.34, 0.085), p(0.08, 0.11), p(-0.025, 0.26)],
  ], fill, clamp(width * 0.073, 0.64, 1.12));
}
