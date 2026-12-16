/**
 * Live-coding panel for algorithm exercises: a Go editor prefilled with the practice stub, a stopwatch,
 * and a "Run tests" button that runs the exercise's practice tests in a web worker
 * (assets/ts/interview/goRunnerWorker.ts around the Yaegi runner in assets/interview/cmd/gorunner).
 * The code is kept in localStorage; the 3 MB runner loads on the first run, not with the page.
 */
import { element } from '../dom';
import type { AnalysisResponse, AnalysisStart } from '../goAnalysisWorker';
import type { AnalysisClient, GoEditor, createGoEditor } from '../goEditor';
import type { RunRequest, RunResponse } from '../goRunnerWorker';
import type { Language, Localized } from '../types';

const RUN_TIMEOUT_MS = 10_000;
const LOAD_TIMEOUT_MS = 90_000;
const INTERVIEW_MINUTES = 30;

const text = {
  summary: { en: 'Live coding: solve it in Go', de: 'Live Coding: in Go lösen' },
  summaryHint: { en: 'Editor, stopwatch and the real tests, running in your browser', de: 'Editor, Stoppuhr und die echten Tests, direkt im Browser' },
  introBefore: { en: 'Write the function the way you would in the interview, then run the same tests as ', de: 'Schreib die Funktion so, wie du es im Interview tun würdest, und lass dann dieselben Tests laufen wie ' },
  introAfter: {
    en: '. Your code stays on this device. Tab indents; press Esc first to move focus on with Tab.',
    de: '. Dein Code bleibt auf diesem Gerät. Tab rückt ein; drück vorher Esc, um mit Tab weiterzuspringen.',
  },
  editorLabel: { en: 'Go code (practice/practice.go)', de: 'Go-Code (practice/practice.go)' },
  run: { en: 'Run tests', de: 'Tests ausführen' },
  running: { en: 'Running…', de: 'Läuft…' },
  loading: { en: 'Loading Go in your browser (about 3 MB, once)…', de: 'Lade Go in deinen Browser (etwa 3 MB, einmalig)…' },
  reset: { en: 'Reset code', de: 'Code zurücksetzen' },
  format: { en: 'Format', de: 'Formatieren' },
  keys: {
    en: 'Ctrl+Space suggestions · Ctrl+click go to definition · F2 rename all uses · Shift+Alt+F format · Ctrl+Enter run tests',
    de: 'Ctrl+Leertaste Vorschläge · Ctrl+Klick zur Definition · F2 alle Vorkommen umbenennen · Shift+Alt+F formatieren · Ctrl+Enter Tests',
  },
  renameTests: { en: 'The tests call {name} by this name; renaming it would break them.', de: 'Die Tests rufen {name} unter diesem Namen auf. Umbenennen würde sie kaputt machen.' },
  renameOutside: { en: '{name} is declared outside your code and cannot be renamed.', de: '{name} ist außerhalb deines Codes deklariert und lässt sich nicht umbenennen.' },
  resetConfirm: { en: 'Click again to discard your code', de: 'Nochmal klicken verwirft deinen Code' },
  start: { en: 'Start', de: 'Start' },
  pause: { en: 'Pause', de: 'Pause' },
  restart: { en: 'Reset', de: 'Zurücksetzen' },
  stopwatch: { en: 'Stopwatch', de: 'Stoppuhr' },
  target: { en: 'of {minutes}:00', de: 'von {minutes}:00' },
  passed: { en: 'All {total} cases pass.', de: 'Alle {total} Fälle bestehen.' },
  partial: { en: '{passed} of {total} cases pass.', de: '{passed} von {total} Fällen bestehen.' },
  compileError: { en: 'The code does not compile:', de: 'Der Code kompiliert nicht:' },
  compileHint: {
    en: 'The runner is the Yaegi interpreter. It offers the packages these tasks need (fmt, strings, strconv, sort, slices, maps, cmp, container/*, math, sync, …), not the full standard library.',
    de: 'Der Runner ist der Interpreter Yaegi. Er bietet die Pakete, die diese Aufgaben brauchen (fmt, strings, strconv, sort, slices, maps, cmp, container/*, math, sync, …), nicht die ganze Standardbibliothek.',
  },
  panic: { en: 'Your code panicked in {test}:', de: 'Dein Code hat in {test} eine Panic ausgelöst:' },
  loadTimeout: { en: 'Go did not load. Check your connection and try again.', de: 'Go wurde nicht geladen. Prüf deine Verbindung und versuch es nochmal.' },
  timeout: { en: 'Stopped after 10 seconds. Is there an endless loop?', de: 'Nach 10 Sekunden abgebrochen. Gibt es eine Endlosschleife?' },
  runnerError: { en: 'The Go runner could not start:', de: 'Der Go-Runner konnte nicht starten:' },
  failing: { en: 'Failing cases', de: 'Fehlschlagende Fälle' },
  rawOutput: { en: 'Full go test output', de: 'Vollständige go-test-Ausgabe' },
} as const satisfies Record<string, Localized>;

export interface LiveCodingOptions {
  readonly host: HTMLElement;
  readonly language: Language;
  readonly storageKey: string;
  readonly runtimeUrl: string;
  readonly wasmUrl: string;
  readonly workerUrl: string;
  /** ES module with createGoEditor (assets/ts/interview/goEditor.ts); the textarea stays if it fails. */
  readonly editorUrl: string;
  readonly completionsUrl: string;
  /** Language service (assets/interview/cmd/goanalysis): its worker, wasm and stdlib export data. */
  readonly analysisWorkerUrl: string;
  readonly analysisWasmUrl: string;
  readonly analysisBundleUrl: string;
  readonly analysisDocsUrl: string;
  readonly files: { readonly practice: string; readonly test: string; readonly cases: string };
}

export interface CaseResult {
  readonly name: string;
  readonly passed: boolean;
  readonly messages: readonly string[];
}

/** Reads go test -v output into one result per subtest (or per test without subtests). */
export function parseTestOutput(output: string): readonly CaseResult[] {
  const messages = new Map<string, string[]>();
  const results: CaseResult[] = [];
  let current = '';
  for (const line of output.split('\n')) {
    const run = /^=== RUN\s+(\S+)/.exec(line);
    if (run?.[1] !== undefined) {
      current = run[1];
      continue;
    }
    const verdict = /^\s*--- (PASS|FAIL): (\S+)/.exec(line);
    if (verdict?.[1] !== undefined && verdict[2] !== undefined) {
      results.push({ name: verdict[2], passed: verdict[1] === 'PASS', messages: messages.get(verdict[2]) ?? [] });
      continue;
    }
    if (/^\s{4,}\S/.test(line) && current !== '') {
      // "    value.go:586: got x" → "got x": the location is inside the interpreter, not the learner's file.
      const message = line.trim().replace(/^\S+\.go:\d+: /, '');
      messages.set(current, [...(messages.get(current) ?? []), message]);
    }
  }
  // A parent test is only a container when it has subtests; count the leaves.
  return results.filter((result) => !results.some((other) => other.name.startsWith(`${result.name}/`)));
}

const ANALYSIS_TIMEOUT_MS = 2000;

/** Starts the language service worker; requests before it is ready, or slower than 2 s, resolve undefined. */
function analysisClient(options: LiveCodingOptions): AnalysisClient {
  const worker = new Worker(options.analysisWorkerUrl);
  const pending = new Map<number, (json: string | undefined) => void>();
  const readyListeners: (() => void)[] = [];
  let isReady = false;
  let nextId = 0;
  let timeouts = 0;
  worker.onmessage = (event: MessageEvent<AnalysisResponse>) => {
    const message = event.data;
    if (message.kind === 'ready') {
      isReady = true;
      readyListeners.forEach((listener) => {
        listener();
      });
      return;
    }
    pending.get(message.id)?.(message.json);
    pending.delete(message.id);
  };
  const start: AnalysisStart = {
    kind: 'start', runtimeUrl: options.runtimeUrl, wasmUrl: options.analysisWasmUrl, bundleUrl: options.analysisBundleUrl, docsUrl: options.analysisDocsUrl, test: options.files.test,
  };
  worker.postMessage(start);
  return {
    ready: () => isReady,
    onReady: (listener) => {
      if (isReady) listener();
      else readyListeners.push(listener);
    },
    request: (operation, source, cursor) => new Promise((resolve) => {
      if (!isReady) {
        resolve(undefined);
        return;
      }
      nextId += 1;
      const id = nextId;
      const timer = window.setTimeout(() => {
        pending.delete(id);
        // A worker that stopped answering would delay every completion; fall back to the static lists.
        timeouts += 1;
        if (timeouts >= 2) isReady = false;
        resolve(undefined);
      }, ANALYSIS_TIMEOUT_MS);
      pending.set(id, (json) => {
        window.clearTimeout(timer);
        timeouts = 0;
        const parsed = json === undefined ? undefined : JSON.parse(json) as { result?: unknown };
        resolve(parsed?.result);
      });
      worker.postMessage({ kind: 'request', id, operation, source, cursor });
    }),
  };
}

function format(template: string, values: Readonly<Record<string, string | number>>): string {
  return template.replace(/\{(\w+)\}/g, (match, key: string) => (key in values ? String(values[key]) : match));
}

function clock(seconds: number): string {
  const minutes = Math.floor(seconds / 60);
  return `${String(minutes).padStart(2, '0')}:${String(seconds % 60).padStart(2, '0')}`;
}

function readStored(key: string): string | undefined {
  try {
    return localStorage.getItem(key) ?? undefined;
  } catch {
    return undefined;
  }
}

function store(key: string, value: string | undefined): void {
  try {
    if (value === undefined) localStorage.removeItem(key);
    else localStorage.setItem(key, value);
  } catch {
    // Private mode or full storage: the code just is not kept.
  }
}

function stopwatch(language: Language): HTMLElement {
  const say = (key: keyof typeof text): string => text[key][language];
  let elapsed = 0;
  let timer: number | undefined;
  const display = element('span', { class: 'iv-live-clock', role: 'timer', 'aria-live': 'off' }, ['00:00']);
  const target = element('span', { class: 'iv-live-target' }, [format(say('target'), { minutes: INTERVIEW_MINUTES })]);
  const toggle = element('button', { type: 'button', class: 'iv-button iv-button--secondary iv-live-small' }, [say('start')]);
  const reset = element('button', { type: 'button', class: 'iv-button iv-button--secondary iv-live-small' }, [say('restart')]);
  const paint = (): void => {
    display.textContent = clock(elapsed);
    display.classList.toggle('iv-live-clock--over', elapsed >= INTERVIEW_MINUTES * 60);
  };
  toggle.addEventListener('click', () => {
    if (timer === undefined) {
      timer = window.setInterval(() => {
        elapsed += 1;
        paint();
      }, 1000);
      toggle.textContent = say('pause');
    } else {
      window.clearInterval(timer);
      timer = undefined;
      toggle.textContent = say('start');
    }
  });
  reset.addEventListener('click', () => {
    elapsed = 0;
    paint();
  });
  return element('div', { class: 'iv-live-stopwatch', role: 'group', 'aria-label': say('stopwatch') }, [display, target, toggle, reset]);
}

/** Tab indents, Enter keeps the indentation (one more after "{"), Esc then Tab leaves the editor. */
function codeEditor(textarea: HTMLTextAreaElement, onRun: () => void): void {
  let tabLeaves = false;
  const insert = (value: string): void => {
    // execCommand keeps Ctrl+Z working; it is deprecated but has no replacement for undoable inserts.
    // eslint-disable-next-line @typescript-eslint/no-deprecated
    if (document.execCommand('insertText', false, value)) return;
    textarea.setRangeText(value, textarea.selectionStart, textarea.selectionEnd, 'end');
    textarea.dispatchEvent(new Event('input', { bubbles: true }));
  };
  textarea.addEventListener('keydown', (event) => {
    if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) {
      event.preventDefault();
      event.stopPropagation();
      onRun();
      return;
    }
    if (event.key === 'Escape') {
      tabLeaves = true;
      return;
    }
    if (event.key === 'Tab' && !tabLeaves && !event.shiftKey) {
      event.preventDefault();
      insert('\t');
      return;
    }
    tabLeaves = false;
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      const before = textarea.value.slice(0, textarea.selectionStart);
      const line = before.slice(before.lastIndexOf('\n') + 1);
      const indent = /^\s*/.exec(line)?.[0] ?? '';
      insert(`\n${indent}${line.trimEnd().endsWith('{') ? '\t' : ''}`);
    }
    // Stop the exercise's global shortcuts (Alt+arrows, Ctrl+Enter for Check) from acting while typing.
    event.stopPropagation();
  });
}

function lineGutter(textarea: HTMLTextAreaElement): HTMLElement {
  const gutter = element('div', { class: 'iv-live-gutter', 'aria-hidden': 'true' });
  const paint = (): void => {
    const lines = textarea.value.split('\n').length;
    if (gutter.childElementCount !== lines) {
      gutter.replaceChildren(...Array.from({ length: lines }, (_, index) => element('span', {}, [String(index + 1)])));
    }
    gutter.scrollTop = textarea.scrollTop;
  };
  textarea.addEventListener('input', paint);
  textarea.addEventListener('scroll', () => {
    gutter.scrollTop = textarea.scrollTop;
  });
  paint();
  return gutter;
}

/**
 * The panic value from the "panic: …" line plus where it happened in practice.go. Yaegi prints that
 * location before the Go runtime's goroutine dump, which points into the interpreter and is dropped.
 */
export function panicSummary(output: string): { readonly test: string; readonly message: string } {
  const runs = [...output.matchAll(/^=== RUN\s+(\S+)/gm)];
  const value = /^panic: (.*)$/m.exec(output)?.[1]?.replace(/\s*\[recovered[^\]]*\]/, '') ?? '';
  const location = /src\/exercise\/practice\/(practice\.go:\d+:\d+): panic/.exec(output)?.[1];
  return { test: runs[runs.length - 1]?.[1] ?? '?', message: location === undefined ? value : `${value}\n    at ${location}` };
}

function resultView(response: { readonly result: string; readonly output: string }, language: Language): HTMLElement[] {
  const say = (key: keyof typeof text): string => text[key][language];
  if (response.result.startsWith('COMPILE: ')) {
    return [
      element('p', { class: 'iv-live-status iv-live-status--bad' }, [say('compileError')]),
      // Positions are reported against the interpreter's virtual GOPATH; the learner only knows practice.go.
      element('pre', { class: 'iv-live-output' }, [response.result.slice('COMPILE: '.length).replaceAll('src/exercise/practice/', '')]),
      element('p', { class: 'iv-live-hint' }, [say('compileHint')]),
    ];
  }
  if (response.result === 'PANIC') {
    const { test, message } = panicSummary(response.output);
    return [
      element('p', { class: 'iv-live-status iv-live-status--bad' }, [format(say('panic'), { test })]),
      element('pre', { class: 'iv-live-output' }, [message]),
    ];
  }
  if (response.result.startsWith('ERROR: ')) {
    return [element('p', { class: 'iv-live-status iv-live-status--bad' }, [`${say('runnerError')} ${response.result.slice('ERROR: '.length)}`])];
  }
  const cases = parseTestOutput(response.output);
  const passed = cases.filter((result) => result.passed).length;
  const failing = cases.filter((result) => !result.passed);
  const allPass = response.result === 'PASS' && failing.length === 0;
  const views: HTMLElement[] = [
    element('p', { class: `iv-live-status ${allPass ? 'iv-live-status--good' : 'iv-live-status--bad'}` }, [
      allPass ? format(say('passed'), { total: cases.length }) : format(say('partial'), { passed, total: cases.length }),
    ]),
  ];
  if (failing.length > 0) {
    views.push(element('h3', { class: 'iv-live-heading' }, [say('failing')]));
    views.push(element('ul', { class: 'iv-live-cases' }, failing.map((result) => element('li', { class: 'iv-live-case' }, [
      element('span', { class: 'iv-live-case-name' }, [result.name.slice(result.name.indexOf('/') + 1).replace(/_/g, ' ')]),
      ...result.messages.map((message) => element('code', { class: 'iv-live-case-message' }, [message])),
    ]))));
  }
  views.push(element('details', { class: 'iv-live-raw' }, [
    element('summary', {}, [say('rawOutput')]),
    element('pre', { class: 'iv-live-output' }, [response.output.trim()]),
  ]));
  return views;
}

export function mountLiveCoding(options: LiveCodingOptions): void {
  const { language, files } = options;
  const say = (key: keyof typeof text): string => text[key][language];
  const textarea = element('textarea', {
    class: 'iv-live-code', spellcheck: 'false', autocapitalize: 'off', autocomplete: 'off', wrap: 'off', 'aria-label': say('editorLabel'),
  });
  textarea.value = readStored(options.storageKey) ?? files.practice;
  let saveTimer: number | undefined;
  const save = (code: string): void => {
    window.clearTimeout(saveTimer);
    saveTimer = window.setTimeout(() => {
      store(options.storageKey, code === files.practice ? undefined : code);
    }, 400);
  };
  textarea.addEventListener('input', () => {
    save(textarea.value);
  });
  let upgraded: GoEditor | undefined;
  const code = (): string => upgraded?.value() ?? textarea.value;

  const results = element('div', { class: 'iv-live-results', 'aria-live': 'polite' });
  const runButton = element('button', { type: 'button', class: 'iv-button iv-button--primary' }, [say('run'), ' ', element('kbd', { class: 'iv-kbd' }, ['Ctrl+Enter'])]);
  const resetButton = element('button', { type: 'button', class: 'iv-button iv-button--secondary' }, [say('reset')]);
  // gofmt runs in the language service, so the button appears with the editor and works once it is ready.
  const formatButton = element('button', { type: 'button', class: 'iv-button iv-button--secondary', hidden: true, disabled: true }, [
    say('format'), ' ', element('kbd', { class: 'iv-kbd' }, ['Shift+Alt+F']),
  ]);
  const keysHint = element('p', { class: 'iv-live-keys', hidden: true }, [say('keys')]);
  formatButton.addEventListener('click', () => {
    void upgraded?.format();
  });

  let worker: Worker | undefined;
  let loaded = false;
  let running = false;

  const finish = (views: HTMLElement[]): void => {
    running = false;
    runButton.disabled = false;
    results.replaceChildren(...views);
  };

  const run = (): void => {
    if (running) return;
    running = true;
    runButton.disabled = true;
    results.replaceChildren(element('p', { class: 'iv-live-status' }, [loaded ? say('running') : say('loading')]));
    worker ??= new Worker(options.workerUrl);
    const current = worker;
    let timeout = 0;
    const stopAfter = (milliseconds: number, message: string): void => {
      window.clearTimeout(timeout);
      timeout = window.setTimeout(() => {
        // The interpreter cannot be interrupted from outside; dropping the worker is the only way out.
        current.terminate();
        worker = undefined;
        loaded = false;
        finish([element('p', { class: 'iv-live-status iv-live-status--bad' }, [message])]);
      }, milliseconds);
    };
    stopAfter(LOAD_TIMEOUT_MS, say('loadTimeout'));
    current.onmessage = (event: MessageEvent<RunResponse>) => {
      if (event.data.kind === 'started') {
        loaded = true;
        results.replaceChildren(element('p', { class: 'iv-live-status' }, [say('running')]));
        stopAfter(RUN_TIMEOUT_MS, say('timeout'));
        return;
      }
      window.clearTimeout(timeout);
      finish(resultView(event.data, language));
    };
    const request: RunRequest = {
      runtimeUrl: options.runtimeUrl,
      wasmUrl: options.wasmUrl,
      files: { 'practice/practice.go': code(), 'practice/practice_test.go': files.test, 'cases.json': files.cases },
    };
    current.postMessage(request);
  };

  let resetArmed = false;
  resetButton.addEventListener('click', () => {
    if (!resetArmed) {
      resetArmed = true;
      resetButton.textContent = say('resetConfirm');
      return;
    }
    resetArmed = false;
    resetButton.textContent = say('reset');
    if (upgraded !== undefined) {
      upgraded.replace(files.practice);
      return;
    }
    textarea.value = files.practice;
    textarea.dispatchEvent(new Event('input', { bubbles: true }));
  });
  resetButton.addEventListener('blur', () => {
    resetArmed = false;
    resetButton.textContent = say('reset');
  });
  runButton.addEventListener('click', run);
  codeEditor(textarea, run);

  const editorFrame = element('div', { class: 'iv-live-editor' }, [lineGutter(textarea), textarea]);
  const panel = element('details', { class: 'iv-live-panel' }, [
    element('summary', { class: 'iv-live-summary' }, [
      element('span', { class: 'iv-live-summary-title' }, [say('summary')]),
      element('span', { class: 'iv-live-summary-hint' }, [say('summaryHint')]),
    ]),
    element('div', { class: 'iv-live-body' }, [
      element('p', { class: 'iv-live-intro' }, [say('introBefore'), element('code', {}, ['go test -tags practice']), say('introAfter')]),
      stopwatch(language),
      editorFrame,
      element('div', { class: 'iv-actions' }, [runButton, formatButton, resetButton]),
      keysHint,
      results,
    ]),
  ]);
  options.host.replaceChildren(panel);

  // Highlighting and completion load with the panel, not with the page.
  let upgrading = false;
  panel.addEventListener('toggle', () => {
    if (!panel.open || upgrading) return;
    upgrading = true;
    void upgradeEditor();
  });

  const upgradeEditor = async (): Promise<void> => {
    try {
      const [module, completions] = await Promise.all([
        import(options.editorUrl) as Promise<{ createGoEditor: typeof createGoEditor }>,
        fetch(options.completionsUrl).then(async (response) => (response.ok ? response.json() : {}) as Promise<Record<string, never[]>>),
      ]);
      const hadFocus = document.activeElement === textarea;
      const host = element('div', { class: 'iv-live-cm' });
      const analysis = analysisClient(options);
      upgraded = module.createGoEditor({
        parent: host,
        doc: textarea.value,
        label: say('editorLabel'),
        renameRefused: { tests: say('renameTests'), outside: say('renameOutside') },
        completions,
        onChange: save,
        onRun: run,
        analysis,
      });
      formatButton.hidden = false;
      keysHint.hidden = false;
      analysis.onReady(() => {
        formatButton.disabled = false;
      });
      editorFrame.replaceChildren(host);
      editorFrame.classList.add('iv-live-editor--cm');
      if (hadFocus) upgraded.focus();
    } catch {
      // The plain textarea keeps working; highlighting is an extra.
      upgrading = false;
    }
  };
}
