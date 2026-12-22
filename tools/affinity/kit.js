// Drawing helpers shared by the spark scripts in this folder. build.py puts this file in front of each script and
// runs both inside Affinity through its MCP server, after a line that sets:
//   WORK    the working folder on the Desktop, the only place Affinity scripts may read and write
//   NAME    the spark
//   CANVAS  the side of the square canvas, in pixels
//   UNIT    canvas pixels for each pixel of a 320x240 screen
//   TICKS   how many ticks each frame shows, at 60 ticks a second
//
// Every length is in pixels of a 320x240 screen and every position is measured from the axis, the point where the hit
// happened, which is the middle of the canvas. y points down. Angles are in degrees, 0 to the right, clockwise.
'use strict';
const { Document, FileExportArea, FileExportOptions, NewDocumentOptions } = require('/document.js');
const { UnitType } = require('/units.js');
const { RasterFormat } = require('/rasterobject.js');
const { CurveBuilder, PolyCurve, Transform, WindingOrder } = require('/geometry.js');
const { ContainerNodeDefinition, PolyCurveNodeDefinition } = require('/nodes.js');
const { BlendMode, FillDescriptor, GradientFill, GradientFillType } = require('/fills.js');
const { ColourStop, Gradient, RGBA8 } = require('/colours.js');
const { LineStyleDescriptor } = require('/linestyle.js');
const { AddChildNodesCommandBuilder, DocumentCommand } = require('/commands.js');
const { Selection } = require('/selections.js');
const { GaussianBlurLayerEffect } = require('/layereffects.js');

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
const px = (v) => v * UNIT + CANVAS / 2;
const run = (command) => { doc.executeCommand(command); return command; };
const only = (node) => Selection.create(doc, [node]);
const show = (node, visible) => run(DocumentCommand.createSetVisibility(only(node), visible));
const frames = () => doc.currentSpread.children.toArray();
const labelOf = (node) => node.userDescription || node.defaultDescription;

/** Stops are [distance from the axis, colour, alpha]. Stretch vertically by aspect, then rotate in radians. */
function radial(stops, aspect = 1, angle = 0) {
  const reach = stops[stops.length - 1][0];
  const list = stops.map(([distance, hex, alpha]) => new ColourStop(colour(hex, alpha), distance / reach, 0.5, 0));
  const place = Transform.createTranslate(px(0), px(0))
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

// ---------------------------------------------------------------- a whole spark

/** Exports every frame layer by itself. */
function exportFrames() {
  const all = frames();
  for (const node of all) show(node, false);
  for (const node of all) {
    show(node, true);
    doc.export(`${WORK}/out/${labelOf(node)}.png`, FileExportOptions.createWithPresetName('PNG'), FileExportArea.createForWholeDocument(), null);
    show(node, false);
  }
  console.log(`${NAME}: exported ${all.length} frames`);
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
  const options = NewDocumentOptions.createDefault();
  options.units = UnitType.Pixel;
  options.dpi = 96;
  options.width = CANVAS;
  options.height = CANVAS;
  options.rasterFormat = RasterFormat.RGBA8;
  options.isTransparentBackground = true;
  options.createArtboard = false;
  options.marginsEnabled = false;
  doc = Document.create(options);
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
