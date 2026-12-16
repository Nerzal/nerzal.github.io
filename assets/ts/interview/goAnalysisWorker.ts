/**
 * Web worker around the editor's language service (assets/interview/cmd/goanalysis built for js/wasm):
 * completion, diagnostics and hover from go/types. Separate from the test runner's worker, which is
 * terminated on endless loops. The first message starts Go; every message gets one reply with its id.
 */

export type AnalysisOperation = 'complete' | 'diagnose' | 'hover' | 'format' | 'signature' | 'references';

export interface AnalysisStart {
  readonly kind: 'start';
  readonly runtimeUrl: string;
  readonly wasmUrl: string;
  readonly bundleUrl: string;
  /** Standard library doc index for hover and signature help (goanalysis -docs); optional at runtime. */
  readonly docsUrl: string;
  /** The exercise's practice_test.go, checked together with the learner's code. */
  readonly test: string;
}

export interface AnalysisRequest {
  readonly kind: 'request';
  readonly id: number;
  readonly operation: AnalysisOperation;
  readonly source: string;
  /** UTF-16 offset, as CodeMirror counts. */
  readonly cursor: number;
}

/** "ready" once after start; the editor sends requests only after it and uses static lists before. */
export type AnalysisResponse =
  | { readonly kind: 'ready' }
  /** json is {"result": …} or {"error": …} from Go, or undefined when the service is not running. */
  | { readonly kind: 'reply'; readonly id: number; readonly json?: string | undefined };

interface GoRuntime {
  readonly importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

interface WorkerScope {
  Go?: new () => GoRuntime;
  goAnalysisInit?: (bundle: Uint8Array, test: string, docs: string) => string;
  goAnalysis?: (operation: string, source: string, cursor: number) => string;
  importScripts(...urls: string[]): void;
  postMessage(message: AnalysisResponse): void;
  onmessage: ((event: MessageEvent<AnalysisStart | AnalysisRequest>) => void) | null;
}

const scope = self as unknown as WorkerScope;
let ready: Promise<void> | undefined;

async function start(message: AnalysisStart): Promise<void> {
  scope.importScripts(message.runtimeUrl);
  if (scope.Go === undefined) throw new Error('wasm_exec.js did not load');
  const go = new scope.Go();
  const [{ instance }, bundle, docs] = await Promise.all([
    WebAssembly.instantiateStreaming(fetch(message.wasmUrl), go.importObject),
    fetch(message.bundleUrl).then(async (response) => new Uint8Array(await response.arrayBuffer())),
    fetch(message.docsUrl).then(async (response) => (response.ok ? response.text() : '{}'), () => '{}'),
  ]);
  void go.run(instance);
  const error = scope.goAnalysisInit?.(bundle, message.test, docs) ?? 'language service did not start';
  if (error !== '') throw new Error(error);
}

scope.onmessage = (event) => {
  const message = event.data;
  if (message.kind === 'start') {
    ready ??= start(message);
    ready.then(() => {
      scope.postMessage({ kind: 'ready' });
    }, () => undefined);
    return;
  }
  // Requests before Go is up, or after it failed, get no result; the editor falls back to its static lists.
  void (ready ?? Promise.reject(new Error('not started')))
    .then(() => {
      scope.postMessage({ kind: 'reply', id: message.id, json: scope.goAnalysis?.(message.operation, message.source, message.cursor) });
    })
    .catch(() => {
      scope.postMessage({ kind: 'reply', id: message.id });
    });
};
