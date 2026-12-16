/**
 * Web worker around the Go runner (assets/interview/cmd/gorunner built for js/wasm). It keeps the
 * interpreter off the main thread, so an endless loop in the learner's code cannot freeze the page:
 * the editor terminates the worker after a timeout. Messages: in RunRequest, out RunResponse.
 */

export interface RunRequest {
  readonly runtimeUrl: string;
  readonly wasmUrl: string;
  /** Paths below the exercise folder: practice/practice.go, practice/practice_test.go, cases.json. */
  readonly files: Readonly<Record<string, string>>;
}

/**
 * "started" arrives once the runner is loaded and the tests begin, so the editor can time the run
 * separately from the download. result is PASS, FAIL, COMPILE: <error>, PANIC or ERROR: <message>.
 */
export type RunResponse =
  | { readonly kind: 'started' }
  | { readonly kind: 'done'; readonly result: string; readonly output: string };

interface GoRuntime {
  readonly importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

interface WorkerScope {
  fs: unknown;
  goRunTests?: (files: Readonly<Record<string, string>>) => string;
  importScripts(...urls: string[]): void;
  postMessage(message: RunResponse): void;
  Go?: new () => GoRuntime;
  onmessage: ((event: MessageEvent<RunRequest>) => void) | null;
}

const scope = self as unknown as WorkerScope;

/** Files the tests may read (cases.json); replaced on every run. */
let readable: Readonly<Record<string, string>> = {};
let output = '';
let module: Promise<WebAssembly.Module> | undefined;
let ready: Promise<void> | undefined;

function failure(code: string): Error {
  return Object.assign(new Error(code), { code });
}

function normalize(path: string): string {
  return path.split('/').filter((part) => part !== '' && part !== '.' && part !== '..').join('/');
}

function fileStat(size: number): Record<string, unknown> {
  return {
    dev: 0, ino: 0, mode: 0o100444, nlink: 1, uid: 0, gid: 0, rdev: 0, size, blksize: 4096, blocks: 0,
    atimeMs: 0, mtimeMs: 0, ctimeMs: 0, isDirectory: () => false,
  };
}

type Callback = (error: Error | null, value?: unknown) => void;

/**
 * The file system wasm_exec.js calls: stdout and stderr are captured, cases.json is readable
 * ("../cases.json" from the practice folder normalizes to it), everything else is unavailable.
 */
function virtualFs(): Record<string, unknown> {
  const decoder = new TextDecoder();
  const encoder = new TextEncoder();
  const open = new Map<number, { data: Uint8Array; position: number }>();
  let nextDescriptor = 100;
  const unsupported = (...args: unknown[]): void => {
    const callback = args[args.length - 1];
    if (typeof callback === 'function') (callback as Callback)(failure('ENOSYS'));
  };
  return {
    constants: { O_WRONLY: -1, O_RDWR: -1, O_CREAT: -1, O_TRUNC: -1, O_APPEND: -1, O_EXCL: -1, O_DIRECTORY: -1 },
    writeSync(descriptor: number, buffer: Uint8Array): number {
      if (descriptor !== 1 && descriptor !== 2) throw failure('ENOSYS');
      output += decoder.decode(buffer);
      return buffer.length;
    },
    write(descriptor: number, buffer: Uint8Array, offset: number, length: number, position: number | null, callback: Callback): void {
      if (offset !== 0 || length !== buffer.length || position !== null) {
        callback(failure('ENOSYS'));
        return;
      }
      try {
        callback(null, (this as { writeSync: (d: number, b: Uint8Array) => number }).writeSync(descriptor, buffer));
      } catch (error) {
        callback(error as Error);
      }
    },
    open(path: string, _flags: number, _mode: number, callback: Callback): void {
      const content = readable[normalize(path)];
      if (content === undefined) {
        callback(failure('ENOENT'));
        return;
      }
      nextDescriptor += 1;
      open.set(nextDescriptor, { data: encoder.encode(content), position: 0 });
      callback(null, nextDescriptor);
    },
    fstat(descriptor: number, callback: Callback): void {
      const file = open.get(descriptor);
      if (file === undefined) callback(failure('EBADF'));
      else callback(null, fileStat(file.data.length));
    },
    stat(path: string, callback: Callback): void {
      const content = readable[normalize(path)];
      if (content === undefined) callback(failure('ENOENT'));
      else callback(null, fileStat(encoder.encode(content).length));
    },
    lstat(path: string, callback: Callback): void {
      callback(failure(readable[normalize(path)] === undefined ? 'ENOENT' : 'ENOSYS'));
    },
    read(descriptor: number, buffer: Uint8Array, offset: number, length: number, position: number | null, callback: Callback): void {
      const file = open.get(descriptor);
      if (file === undefined) {
        callback(failure('EBADF'));
        return;
      }
      const start = position ?? file.position;
      const chunk = file.data.subarray(start, start + length);
      buffer.set(chunk, offset);
      if (position === null) file.position = start + chunk.length;
      callback(null, chunk.length);
    },
    close(descriptor: number, callback: Callback): void {
      open.delete(descriptor);
      callback(null);
    },
    fsync(_descriptor: number, callback: Callback): void {
      callback(null);
    },
    chmod: unsupported, chown: unsupported, fchmod: unsupported, fchown: unsupported, ftruncate: unsupported,
    lchown: unsupported, link: unsupported, mkdir: unsupported, readdir: unsupported, readlink: unsupported,
    rename: unsupported, rmdir: unsupported, symlink: unsupported, truncate: unsupported, unlink: unsupported,
    utimes: unsupported,
  };
}

/**
 * Starts a Go instance. The module is compiled once; a panic in the learner's code ends the Go program,
 * and the next run starts a fresh instance from the cached module.
 */
async function start(runtimeUrl: string, wasmUrl: string): Promise<void> {
  if (scope.Go === undefined) {
    // wasm_exec.js only installs its own console-backed fs when none exists, so ours must come first.
    scope.fs = virtualFs();
    scope.importScripts(runtimeUrl);
  }
  module ??= WebAssembly.compileStreaming(fetch(wasmUrl));
  const compiled = await module;
  if (scope.Go === undefined) throw new Error('wasm_exec.js did not load');
  const go = new scope.Go();
  const instance = await WebAssembly.instantiate(compiled, go.importObject);
  void go.run(instance).then(() => {
    ready = undefined;
    delete scope.goRunTests;
  });
  if (scope.goRunTests === undefined) throw new Error('Go runner did not start');
}

function runOnce(files: Readonly<Record<string, string>>): string {
  readable = { 'cases.json': files['cases.json'] ?? '' };
  output = '';
  const code = { 'practice/practice.go': files['practice/practice.go'] ?? '', 'practice/practice_test.go': files['practice/practice_test.go'] ?? '' };
  try {
    const result: unknown = scope.goRunTests?.(code);
    if (typeof result === 'string') return result;
  } catch {
    // Falls through: the Go program ended during the call.
  }
  ready = undefined;
  delete scope.goRunTests;
  return 'PANIC';
}

scope.onmessage = (event) => {
  const { runtimeUrl, wasmUrl, files } = event.data;
  ready ??= start(runtimeUrl, wasmUrl);
  ready
    .then(() => {
      scope.postMessage({ kind: 'started' });
      scope.postMessage({ kind: 'done', result: runOnce(files), output });
    })
    .catch((error: unknown) => {
      ready = undefined;
      module = undefined;
      scope.postMessage({ kind: 'done', result: `ERROR: ${error instanceof Error ? error.message : String(error)}`, output });
    });
};
