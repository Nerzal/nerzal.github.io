import { element } from '../dom';
import type { Labels } from '../labels';
import type { Diagram, DiagramEdge, DiagramNode, Language } from '../types';

const SVG_NAMESPACE = 'http://www.w3.org/2000/svg';

interface Metrics {
  readonly width: number;
  readonly nodeWidth: number;
  readonly gap: number;
  readonly labelSize: number;
  readonly noteSize: number;
  readonly rowGap: number;
}

/** Wide fits the content column; narrow wraps 3-node rows into 2+1 with wider boxes so German words never squish. */
const WIDE: Metrics = { width: 600, nodeWidth: 170, gap: 40, labelSize: 14, noteSize: 12, rowGap: 64 };
const NARROW: Metrics = { width: 340, nodeWidth: 152, gap: 12, labelSize: 13, noteSize: 11, rowGap: 48 };
const PADDING = 10;
const LINE_HEIGHT = 1.25;
const AVERAGE_GLYPH_WIDTH = 0.56;

export interface PlacedNode {
  readonly node: DiagramNode;
  readonly x: number;
  readonly y: number;
  readonly height: number;
  readonly labelLines: readonly string[];
  readonly noteLines: readonly string[];
}

export interface DiagramLayout {
  readonly width: number;
  readonly height: number;
  readonly nodes: ReadonlyMap<string, PlacedNode>;
}

/** Splits a word that does not fit at its hyphens ("Metrik-Backend" becomes "Metrik-", "Backend"). */
function hyphenParts(word: string, maxCharacters: number): readonly string[] {
  if (word.length <= maxCharacters || !word.includes('-')) return [word];
  return word.split(/(?<=-)/);
}

/** Greedy word wrap by estimated glyph width; a word that still does not fit is squeezed when drawn (see fittedLength). */
export function wrapText(text: string, maxCharacters: number): readonly string[] {
  const lines: string[] = [];
  let current = '';
  const words = text.split(/\s+/).filter((part) => part !== '').flatMap((word) => hyphenParts(word, maxCharacters));
  for (const word of words) {
    const joiner = current === '' || current.endsWith('-') ? '' : ' ';
    const candidate = `${current}${joiner}${word}`;
    if (candidate.length > maxCharacters && current !== '') {
      lines.push(current);
      current = word;
    } else {
      current = candidate;
    }
  }
  if (current !== '') lines.push(current);
  return lines;
}

export function layoutDiagram(diagram: Diagram, language: Language, metrics: Metrics): DiagramLayout {
  const nodesById = new Map(diagram.nodes.map((node) => [node.id, node]));
  const charactersFor = (size: number): number => Math.floor((metrics.nodeWidth - 2 * PADDING) / (size * AVERAGE_GLYPH_WIDTH));
  const placed = new Map<string, PlacedNode>();
  let top = PADDING;
  const maxPerRow = Math.max(1, Math.floor((metrics.width + metrics.gap) / (metrics.nodeWidth + metrics.gap)));
  for (const layer of diagram.layers) {
    const layerNodes = layer.map((id) => nodesById.get(id)).filter((node): node is DiagramNode => node !== undefined);
    const subRows: DiagramNode[][] = [];
    for (let idx = 0; idx < layerNodes.length; idx += maxPerRow) {
      subRows.push(layerNodes.slice(idx, idx + maxPerRow));
    }
    for (const [subIdx, rowNodes] of subRows.entries()) {
      const measured = rowNodes.map((node) => {
        const labelLines = wrapText(node.label[language], charactersFor(metrics.labelSize));
        const noteLines = node.note === undefined ? [] : wrapText(node.note[language], charactersFor(metrics.noteSize));
        const height = 2 * PADDING + (labelLines.length * metrics.labelSize + noteLines.length * metrics.noteSize) * LINE_HEIGHT;
        return { node, labelLines, noteLines, height };
      });
      const rowHeight = Math.max(...measured.map((item) => item.height));
      const rowWidth = measured.length * metrics.nodeWidth + (measured.length - 1) * metrics.gap;
      let left = (metrics.width - rowWidth) / 2;
      for (const item of measured) {
        placed.set(item.node.id, { ...item, x: left, y: top + (rowHeight - item.height) / 2 });
        left += metrics.nodeWidth + metrics.gap;
      }
      top += rowHeight + (subIdx < subRows.length - 1 ? Math.round(metrics.rowGap * 0.55) : metrics.rowGap);
    }
  }
  return { width: metrics.width, height: top - metrics.rowGap + PADDING, nodes: placed };
}

function svg<K extends keyof SVGElementTagNameMap>(tag: K, attributes: Readonly<Record<string, string | number>> = {}, children: readonly (SVGElement | string)[] = []): SVGElementTagNameMap[K] {
  const created = document.createElementNS(SVG_NAMESPACE, tag);
  for (const [name, value] of Object.entries(attributes)) created.setAttribute(name, String(value));
  created.append(...children);
  return created;
}

/** Joins path commands and numbers; keeps numeric formatting out of template strings. */
function pathData(...parts: readonly (string | number)[]): string {
  return parts.map(String).join(' ');
}

function nodeShape(placed: PlacedNode, width: number): SVGElement {
  const { x, y, height } = placed;
  if (placed.node.kind === 'store') {
    const rim = 7;
    const side = height - 2 * rim;
    const body = pathData('M', x, y + rim, 'v', side, 'a', width / 2, rim, 0, 0, 0, width, 0, 'v', -side, 'a', width / 2, rim, 0, 0, 0, -width, 0, 'z');
    return svg('g', {}, [
      svg('path', { d: body, class: 'iv-node-shape' }),
      svg('ellipse', { cx: x + width / 2, cy: y + rim, rx: width / 2, ry: rim, class: 'iv-node-shape' }),
    ]);
  }
  const radius = placed.node.kind === 'client' ? Math.min(height / 2, 22) : 8;
  return svg('rect', { x, y, width, height, rx: radius, class: 'iv-node-shape' });
}

/** Steps font-size down gently instead of squishing glyphs when a single long word still exceeds the box width. */
function fittedLength(line: string, size: number, available: number): Readonly<Record<string, string | number>> {
  const estimated = line.length * size * AVERAGE_GLYPH_WIDTH;
  if (estimated <= available) return {};
  const scaled = Math.max(10, Math.floor(size * (available / estimated)));
  return { 'font-size': scaled };
}

function nodeText(placed: PlacedNode, metrics: Metrics): SVGElement {
  const centerX = placed.x + metrics.nodeWidth / 2;
  const totalHeight = (placed.labelLines.length * metrics.labelSize + placed.noteLines.length * metrics.noteSize) * LINE_HEIGHT;
  let baseline = placed.y + (placed.height - totalHeight) / 2 + metrics.labelSize;
  const lines: SVGElement[] = [];
  for (const line of placed.labelLines) {
    const available = metrics.nodeWidth - 2 * PADDING;
    lines.push(svg('tspan', { x: centerX, y: baseline, class: 'iv-node-label', ...fittedLength(line, metrics.labelSize, available) }, [line]));
    baseline += metrics.labelSize * LINE_HEIGHT;
  }
  for (const line of placed.noteLines) {
    const available = metrics.nodeWidth - 2 * PADDING;
    lines.push(svg('tspan', { x: centerX, y: baseline, class: 'iv-node-note', 'font-size': metrics.noteSize, ...fittedLength(line, metrics.noteSize, available) }, [line]));
    baseline += metrics.noteSize * LINE_HEIGHT;
  }
  return svg('text', { 'text-anchor': 'middle', 'font-size': metrics.labelSize }, lines);
}

interface Segment { readonly x1: number; readonly y1: number; readonly x2: number; readonly y2: number }

/** Vertical edges run bottom to top between rows; same-row edges run side to side. Reverse pairs are offset so both stay visible. */
function edgeSegment(from: PlacedNode, to: PlacedNode, nodeWidth: number, offset: number): Segment {
  // Nodes in one row share their vertical centre even when their heights differ.
  if (Math.abs(from.y + from.height / 2 - (to.y + to.height / 2)) < 1) {
    const leftToRight = from.x < to.x;
    const y = from.y + from.height / 2 + offset;
    return { x1: leftToRight ? from.x + nodeWidth : from.x, y1: y, x2: leftToRight ? to.x : to.x + nodeWidth, y2: y };
  }
  const downward = from.y < to.y;
  return {
    x1: from.x + nodeWidth / 2 + offset,
    y1: downward ? from.y + from.height : from.y,
    x2: to.x + nodeWidth / 2 + offset,
    y2: downward ? to.y : to.y + to.height,
  };
}

/**
 * Where along an edge its label sits (0 = start, 1 = end). Labels of edges fanning out of one node, or into one node,
 * would collide at the midpoints, so they move toward the spread-out end where the edges are furthest apart.
 */
export function labelPosition(edge: DiagramEdge, edges: readonly DiagramEdge[]): number {
  const labeled = edges.filter((other) => other.label !== undefined);
  const fansOut = labeled.filter((other) => other.from === edge.from).length > 1;
  const fansIn = labeled.filter((other) => other.to === edge.to).length > 1;
  if (fansOut === fansIn) return 0.5;
  return fansOut ? 0.72 : 0.28;
}

function edgeElement(edge: DiagramEdge, layout: DiagramLayout, metrics: Metrics, hasReverse: boolean, position: number, language: Language, markerId: string): SVGElement | null {
  const from = layout.nodes.get(edge.from);
  const to = layout.nodes.get(edge.to);
  if (from === undefined || to === undefined) return null;
  const offset = hasReverse ? (edge.from < edge.to ? -8 : 8) : 0;
  const segment = edgeSegment(from, to, metrics.nodeWidth, offset);
  const line = svg('line', {
    x1: segment.x1, y1: segment.y1, x2: segment.x2, y2: segment.y2,
    class: edge.dashed === true ? 'iv-edge iv-edge--dashed' : 'iv-edge',
    'marker-end': `url(#${markerId})`,
  });
  if (edge.label === undefined) return line;
  // The gap between two boxes in one row is narrower than most labels, so same-row labels sit above the row instead.
  const sameRow = segment.y1 === segment.y2;
  const label = svg('text', {
    x: sameRow ? (segment.x1 + segment.x2) / 2 : segment.x1 + (segment.x2 - segment.x1) * position + (hasReverse ? offset * 1.5 : 0),
    y: sameRow ? Math.min(from.y, to.y) - (hasReverse && offset > 0 ? metrics.noteSize * 1.4 : 0) - 4 : segment.y1 + (segment.y2 - segment.y1) * position + metrics.noteSize / 3,
    'text-anchor': hasReverse && !sameRow ? (offset < 0 ? 'end' : 'start') : 'middle',
    'font-size': metrics.noteSize,
    class: 'iv-edge-label',
  }, [edge.label[language]]);
  return svg('g', {}, [line, label]);
}

export interface NodeHandle {
  readonly id: string;
  readonly target: SVGGElement;
}

export interface DiagramOptions {
  readonly language: Language;
  readonly labels: Labels;
  /** When set, nodes become toggle buttons and this receives each created node. */
  readonly onNode?: (handle: NodeHandle) => void;
}

let markerCounter = 0;

function drawing(diagram: Diagram, metrics: Metrics, className: string, options: DiagramOptions): SVGSVGElement {
  const layout = layoutDiagram(diagram, options.language, metrics);
  markerCounter += 1;
  const markerId = `iv-arrow-${String(markerCounter)}`;
  const pairs = new Set(diagram.edges.map((edge) => `${edge.from}>${edge.to}`));
  const { onNode } = options;
  const root = svg('svg', {
    viewBox: `0 0 ${String(layout.width)} ${String(layout.height)}`,
    class: `iv-diagram-svg ${className}`,
    role: onNode === undefined ? 'img' : 'group',
    'aria-label': onNode !== undefined ? options.labels.nodesLabel : diagram.title[options.language],
  }, [
    svg('defs', {}, [svg('marker', { id: markerId, viewBox: '0 0 10 10', refX: 9, refY: 5, markerWidth: 7, markerHeight: 7, orient: 'auto-start-reverse' }, [
      svg('path', { d: 'M0 0 L10 5 L0 10 z', class: 'iv-edge-head' }),
    ])]),
  ]);
  for (const edge of diagram.edges) {
    const hasReverse = pairs.has(`${edge.to}>${edge.from}`);
    const position = hasReverse ? 0.5 : labelPosition(edge, diagram.edges);
    const drawn = edgeElement(edge, layout, metrics, hasReverse, position, options.language, markerId);
    if (drawn !== null) root.append(drawn);
  }
  for (const placed of layout.nodes.values()) {
    const group = svg('g', { class: `iv-node iv-node--${placed.node.kind ?? 'service'}`, 'data-node': placed.node.id }, [
      nodeShape(placed, metrics.nodeWidth),
      nodeText(placed, metrics),
    ]);
    if (onNode !== undefined) {
      const note = placed.node.note === undefined ? '' : `, ${placed.node.note[options.language]}`;
      group.setAttribute('role', 'button');
      group.setAttribute('tabindex', '0');
      group.setAttribute('aria-pressed', 'false');
      group.setAttribute('aria-label', `${placed.node.label[options.language]}${note}`);
      onNode({ id: placed.node.id, target: group });
    }
    root.append(group);
  }
  return root;
}

function textAlternative(diagram: Diagram, options: DiagramOptions): HTMLElement {
  const names = new Map(diagram.nodes.map((node) => [node.id, node.label[options.language]]));
  const items = diagram.edges.map((edge) => {
    const label = edge.label === undefined ? '' : ` (${edge.label[options.language]})`;
    return element('li', {}, [`${names.get(edge.from) ?? edge.from} → ${names.get(edge.to) ?? edge.to}${label}`]);
  });
  return element('details', { class: 'iv-diagram-text' }, [
    element('summary', {}, [options.labels.diagramAsText]),
    element('ul', {}, items),
  ]);
}

/** Architecture diagram as inline SVG themed by CSS variables; both layouts are rendered and CSS shows one per viewport. */
export function renderDiagram(diagram: Diagram, options: DiagramOptions): HTMLElement {
  return element('figure', { class: 'iv-diagram' }, [
    drawing(diagram, WIDE, 'iv-diagram-svg--wide', options),
    drawing(diagram, NARROW, 'iv-diagram-svg--narrow', options),
    element('figcaption', {}, [diagram.title[options.language]]),
    textAlternative(diagram, options),
  ]);
}
