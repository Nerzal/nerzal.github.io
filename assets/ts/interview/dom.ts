type Attributes = Readonly<Record<string, string | boolean | undefined>>;
type Child = Node | string | null | undefined | false;

/** Creates an element; boolean attributes are set when true and omitted when false. */
export function element<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  attributes: Attributes = {},
  children: readonly Child[] = [],
): HTMLElementTagNameMap[K] {
  const created = document.createElement(tag);
  for (const [name, value] of Object.entries(attributes)) {
    if (value === undefined || value === false) continue;
    created.setAttribute(name, value === true ? '' : value);
  }
  for (const child of children) {
    if (child === null || child === undefined || child === false) continue;
    created.append(child);
  }
  return created;
}

export function readJson(id: string): unknown {
  const source = document.getElementById(id);
  if (source === null) return undefined;
  return JSON.parse(source.textContent) as unknown;
}

export function uniqueId(prefix: string): string {
  uniqueId.counter += 1;
  return `${prefix}-${String(uniqueId.counter)}`;
}
uniqueId.counter = 0;
