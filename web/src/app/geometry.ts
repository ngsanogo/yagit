/**
 * The measurements the history and its graph share, and the arithmetic that
 * turns an edge into a shape.
 *
 * It is its own module because both the list and the graph read these numbers,
 * and because the arithmetic below is worth testing on its own: a line that
 * starts half a row above its commit is not a crash, it is a picture that
 * looks nearly right.
 *
 * Coordinates are local to the window being drawn. The graph is never a
 * hundred thousand rows tall — it is an SVG the height of the rows on screen,
 * moved down as they scroll, which is what makes drawing it cost the same
 * whatever the history's length.
 */

import { ABSENT_ROW, type GraphEdge } from '../api/types';

/**
 * Row height, in pixels, fixed.
 *
 * Fixed because measuring every row is what makes a virtualised list feel
 * loose: the scrollbar changes size as you drag it, and the position you were
 * dragging towards moves.
 *
 * Forty, and it used to be fifty-six. A row is one line now — subject, author,
 * date and sha side by side in columns rather than stacked in two — and the
 * tallest thing on it is the author chip at twenty-four pixels. Fifty-six left
 * seventeen pixels of nothing and cost the history on screen a third of its
 * rows, which is the price paid twice over the moment a commit is selected and
 * the panel halves. Nothing in a row wraps, so this height is the content's
 * and not the text's luck.
 *
 * BEND below is this number, so the merge curves rescale with it rather than
 * being retuned by hand: at forty a line still takes a whole row to change
 * column, which is what keeps a merge a curve rather than a corner.
 */
export const ROW_HEIGHT = 40;

/**
 * The horizontal step between two columns, in pixels. Four spacing units, so
 * the graph lands on the same 4px grid as everything else.
 */
export const LANE_WIDTH = 16;

/**
 * The widest graph worth drawing, in columns.
 *
 * Twenty-four columns is 408 pixels, which already takes a third of the panel
 * from the subjects the graph is there to sit beside. Past that the picture
 * stops being a picture.
 *
 * Real histories used to cross it on their first screen: git's own repository
 * needed 280 columns, because a branch merged months after it was forked runs
 * a line from its last commit down to its fork point beside every other such
 * branch. The daemon now cuts any line too long to follow into its two ends,
 * and the same history draws in thirteen. This bound stays as the honest refusal for a
 * history still too wide after that — saying so is better than a picture
 * nobody can read, and far better than a narrower one that leaves branches
 * out.
 */
export const MOST_DRAWABLE_COLUMNS = 24;

/** Whether a graph this wide is worth drawing at all. */
export function graphFits(columns: number): boolean {
  return columns <= MOST_DRAWABLE_COLUMNS;
}

/**
 * Radius of a commit's dot.
 *
 * Four and a half, up from four: a lane is sixteen wide and a line two and a
 * half, and a dot that is not clearly wider than the line running through it
 * reads as a thickening of the line rather than as a commit. It stays under
 * half a lane so two dots in neighbouring columns never touch.
 */
export const DOT_RADIUS = 4.5;

/** The stroke of a lane's line. */
export const LINE_WIDTH = 2.5;

/**
 * How much wider than an ordinary dot the ring around HEAD's commit is.
 *
 * The graph is aria-hidden and the rows already carry the HEAD badge, so this
 * is for the eye alone: the one dot the repository is standing on, found
 * without reading a row. Drawn hollow — a ring in the lane's colour around a
 * dot of the panel's ground — because a bigger filled dot is a merge to
 * anyone who has read a graph before.
 */
export const HEAD_RING = 3;

/**
 * Space to the left of the first column, in pixels, and to the right of the
 * last.
 *
 * Without it on the left the leftmost branch is drawn against the panel's own
 * border, which reads as part of the frame rather than as part of the
 * history. On the right it is the gap before the subjects: the gutter used to
 * end at the last column's edge, and in a straight history — one column, the
 * commonest picture there is — the ring around HEAD's dot touched the first
 * letter of its subject.
 */
const GRAPH_INSET = 12;

/**
 * How far a line takes to bend from one column into another: one row, so a
 * merge reads as a curve rather than a corner.
 */
const BEND = ROW_HEIGHT;

/**
 * How far the end of a cut line runs from its dot before its arrow: a row and
 * a half. A bend out of a dot takes the first row, which leaves half a row of
 * the line's own column for the arrow to sit on — and the daemon keeps that
 * column empty for a row beyond the arrow, so no dot sits where it seems to
 * point.
 */
const CUT_LENGTH = ROW_HEIGHT * 1.5;

/** Half the width of a cut line's arrowhead, and its height. */
const ARROW = 4;

/** The width, in pixels, a graph of this many columns needs. */
export function graphWidth(columns: number): number {
  return 2 * GRAPH_INSET + Math.max(columns, 1) * LANE_WIDTH;
}

/**
 * The most of the list the graph gutter may take.
 *
 * MOST_DRAWABLE_COLUMNS reasons in exactly this fraction — "408 pixels, which
 * already takes a third of the panel" — but it is written in columns, and a
 * column count cannot see how wide the window got. Twenty-two columns is 376
 * pixels: about a third of the history panel at the design viewport, and two
 * thirds of a panel half that size, where the graph kept all 376 anyway and
 * the subjects beside it went to nothing. It is the same judgement, asked
 * of the panel rather than of a number fixed at one window width.
 */
const GRAPH_SHARE_OF_LIST = 1 / 3;

/**
 * How much room the rows leave for the graph, in pixels.
 *
 * `available` is the width of the list. Zero means nobody has measured it yet
 * — the first render, and every render in a runner with no layout — and has to
 * read as "no bound known", never as "no room": a gutter that collapsed on the
 * first frame would draw the whole window at the wrong indent and then move
 * it, which is the horizontal twin of the jitter ROW_HEIGHT is fixed to
 * prevent.
 *
 * Measured against the list and not against the rows on screen, deliberately.
 * Sizing the gutter from the widest lane currently rendered would slide the
 * entire subject column sideways during an ordinary flick of the wheel, and a
 * text column that stays put is worth more than one that is tight.
 *
 * The floor is one column: below that what is left is not a narrower picture,
 * it is a vertical line with nothing to relate.
 */
export function graphGutter(columns: number, available: number): number {
  const wanted = graphWidth(columns);
  if (available <= 0) {
    return wanted;
  }
  return Math.max(graphWidth(1), Math.min(wanted, Math.floor(available * GRAPH_SHARE_OF_LIST)));
}

/**
 * How many whole columns a gutter this wide has room for.
 *
 * The rows say so out loud when it is fewer than the history has. A picture
 * that quietly left branches out is the one answer MOST_DRAWABLE_COLUMNS
 * above refuses, and clipping one at the panel edge without a word would be
 * that answer arrived at sideways.
 */
export function columnsWithin(gutter: number): number {
  return Math.max(1, Math.floor((gutter - 2 * GRAPH_INSET) / LANE_WIDTH));
}

/** The centre of a column. */
export function columnCentre(lane: number): number {
  return GRAPH_INSET + lane * LANE_WIDTH + LANE_WIDTH / 2;
}

/** The centre of a row, relative to the first row being drawn. */
export function rowCentre(row: number, first: number): number {
  return (row - first) * ROW_HEIGHT + ROW_HEIGHT / 2;
}

/**
 * The points a line passes through: out of its commit's dot, down its own
 * column, and onto its parent's dot.
 *
 * topY and bottomY bound the straight part. When the two ends are less than
 * two rows apart there is no room for both bends and no straight part left, so
 * they collapse onto the midpoint and the line becomes one continuous curve.
 * Without that clamp a short merge draws its middle section backwards.
 *
 * One end of a cut line is the same shape with its far end replaced by an
 * arrow CUT_LENGTH from the dot: `arrow` says which end of the shape carries
 * it, and that end is in the line's own column.
 */
export interface EdgeShape {
  startX: number;
  startY: number;
  laneX: number;
  topY: number;
  bottomY: number;
  endX: number;
  endY: number;
  arrow?: 'start' | 'end';
}

export function edgeShape(edge: GraphEdge, first: number, total: number): EdgeShape {
  const laneX = columnCentre(edge.lane);
  const bending = (lane: number) => lane !== edge.lane;

  if (edge.cut === 'leaving') {
    const startY = rowCentre(edge.from, first);
    const endY = startY + CUT_LENGTH;
    const topY = bending(edge.from_lane) ? startY + BEND : startY;
    return {
      startX: columnCentre(edge.from_lane),
      startY,
      laneX,
      topY,
      bottomY: endY,
      endX: laneX,
      endY,
      arrow: 'end',
    };
  }

  if (edge.cut === 'arriving') {
    const endY = rowCentre(edge.to, first);
    const startY = endY - CUT_LENGTH;
    const bottomY = bending(edge.to_lane) ? endY - BEND : endY;
    return {
      startX: laneX,
      startY,
      laneX,
      topY: startY,
      bottomY,
      endX: columnCentre(edge.to_lane),
      endY,
      arrow: 'start',
    };
  }

  const startX = columnCentre(edge.from_lane);
  const startY = rowCentre(edge.from, first);

  // A parent that is not in the history — a shallow clone, a history cut
  // short — is a real line that leaves the bottom of the picture. It ends
  // below the last row, in its own column, with nothing to bend onto.
  const ends = edge.to !== ABSENT_ROW;
  const endX = ends ? columnCentre(edge.to_lane) : laneX;
  const endY = rowCentre(ends ? edge.to : total, first);

  let topY = bending(edge.from_lane) ? startY + BEND : startY;
  let bottomY = ends && bending(edge.to_lane) ? endY - BEND : endY;

  if (topY > bottomY) {
    const middle = (startY + endY) / 2;
    topY = middle;
    bottomY = middle;
  }

  return { startX, startY, laneX, topY, bottomY, endX, endY };
}

/**
 * The first and last rows a line has anything drawn on, so a window can leave
 * out the lines that have nothing to show in it.
 *
 * Read from the shape's own rule rather than from the two rows the edge joins:
 * a cut line's ends are a row or two long, and the rows between them are
 * exactly where it draws nothing.
 */
export function drawnRows(edge: GraphEdge, total: number): [number, number] {
  const reach = Math.ceil(CUT_LENGTH / ROW_HEIGHT);
  if (edge.cut === 'leaving') {
    return [edge.from, edge.from + reach];
  }
  if (edge.cut === 'arriving') {
    return [edge.to - reach, edge.to];
  }
  return [edge.from, edge.to === ABSENT_ROW ? total : edge.to];
}

/**
 * The `d` attribute for a shape.
 *
 * Each bend is a cubic whose control points sit on the vertical through each
 * end, at the same height. That is what gives the curve a vertical tangent at
 * both ends, so a line leaves a dot and joins its column without a visible
 * corner at either join.
 */
export function edgePath(shape: EdgeShape): string {
  const { startX, startY, laneX, topY, bottomY, endX, endY, arrow } = shape;

  // The arrow of a cut line points away from its dot, at where the rest of
  // the line is: down from a child, up from a parent. Drawn as an open
  // chevron in the line's own stroke, so it needs no element of its own.
  let path =
    arrow === 'start'
      ? `M${startX - ARROW},${startY + ARROW}L${startX},${startY}L${startX + ARROW},${startY + ARROW}`
      : '';
  path += `M${startX},${startY}`;
  if (startX !== laneX || startY !== topY) {
    const middle = (startY + topY) / 2;
    path += `C${startX},${middle} ${laneX},${middle} ${laneX},${topY}`;
  }
  if (bottomY !== topY) {
    path += `L${laneX},${bottomY}`;
  }
  if (endX !== laneX || endY !== bottomY) {
    const middle = (bottomY + endY) / 2;
    path += `C${laneX},${middle} ${endX},${middle} ${endX},${endY}`;
  }
  if (arrow === 'end') {
    path += `M${endX - ARROW},${endY - ARROW}L${endX},${endY}L${endX + ARROW},${endY - ARROW}`;
  }
  return path;
}
