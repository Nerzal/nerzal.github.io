import { element } from '../dom';
import { format, type Labels } from '../labels';
import { linkCallSites, type DocPanel } from './docs';

/** Highlighted source lines rendered by Hugo (Chroma) into <template data-iv-file>. */
export interface SourceFiles {
  lines(path: string): readonly string[];
}

export function templateSourceFiles(root: ParentNode): SourceFiles {
  const cache = new Map<string, readonly string[]>();
  return {
    lines(path: string): readonly string[] {
      const cached = cache.get(path);
      if (cached !== undefined) return cached;
      const template = root.querySelector<HTMLTemplateElement>(`template[data-iv-file="${CSS.escape(path)}"]`);
      if (template === null) throw new Error(`missing highlighted file ${path}`);
      const lines = [...template.content.querySelectorAll('.line .cl')].map((line) => line.innerHTML.replace(/\n$/, ''));
      cache.set(path, lines);
      return lines;
    },
  };
}

export interface CodeOptions {
  readonly label: string;
  readonly highlight?: ReadonlySet<number>;
  readonly onlyLines?: readonly number[];
  readonly docs?: DocPanel;
}

/**
 * Chroma tags package, function and field names all as `nx`; the qualifier in `regexp.MustCompile`
 * gets its own class so the package and the called function read as two things.
 */
export function markPackageQualifiers(container: HTMLElement): void {
  for (const span of container.querySelectorAll<HTMLSpanElement>('span.nx')) {
    const dot = span.nextSibling;
    if (dot?.textContent !== '.' || !(dot.nextSibling instanceof HTMLElement)) continue;
    if (span.previousSibling?.textContent?.endsWith('.') === true) continue;
    span.classList.add('iv-pkg');
  }
}

export function renderCode(lines: readonly string[], options: CodeOptions, labels: Labels): HTMLElement {
  const numbers = options.onlyLines ?? lines.map((_, index) => index + 1);
  const rows = numbers.map((number) => {
    const code = element('code', { class: 'iv-src' });
    code.innerHTML = lines[number - 1] ?? '';
    const highlighted = options.highlight?.has(number) === true;
    return element('div', { class: highlighted ? 'iv-row iv-row--hit' : 'iv-row' }, [
      element('span', { class: 'iv-ln', 'aria-label': format(labels.lineLabel, { line: number }) }, [String(number)]),
      code,
    ]);
  });
  const className = options.onlyLines === undefined ? 'iv-code chroma' : 'iv-code iv-code--snippet chroma';
  const container = element('div', { class: className, role: 'region', 'aria-label': options.label, tabindex: '0' }, rows);
  markPackageQualifiers(container);
  if (options.docs !== undefined) linkCallSites(container, options.docs, labels);
  return container;
}
