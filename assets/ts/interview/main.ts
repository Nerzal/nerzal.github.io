import { startApp } from './app';
import { readJson } from './dom';
import { labelsByLanguage } from './labels';
import type { Exercise, FlameProfile, GoDocs, Language } from './types';
import { templateSourceFiles } from './ui/code';
import { createDocPanel } from './ui/docs';
import { mountLiveCoding } from './ui/liveCoding';

// JSON is produced at build time from files that the Go content gate (assets/interview/exercises_test.go) validates.
function main(): void {
  const article = document.querySelector<HTMLElement>('article.iv');
  const root = document.getElementById('iv-app');
  const exercise = readJson('iv-exercise') as Exercise | undefined;
  if (article === null || root === null || exercise === undefined) return;
  const language: Language = article.dataset['lang'] === 'de' ? 'de' : 'en';
  const labels = labelsByLanguage[language];
  const nextUrl = article.dataset['nextUrl'];
  const nextTitle = article.dataset['nextTitle'];
  const trackUrl = article.dataset['trackUrl'];
  const trackTitle = article.dataset['trackTitle'];
  const liveHost = document.getElementById('iv-live');
  const liveFiles = readJson('iv-live-files') as { practice: string; test: string; cases: string } | undefined;
  if (liveHost !== null && liveFiles !== undefined) {
    mountLiveCoding({
      host: liveHost,
      language,
      storageKey: `interview:${exercise.track}:${exercise.id}:code:v1`,
      runtimeUrl: liveHost.dataset['runtimeUrl'] ?? '',
      wasmUrl: liveHost.dataset['wasmUrl'] ?? '',
      workerUrl: liveHost.dataset['workerUrl'] ?? '',
      editorUrl: liveHost.dataset['editorUrl'] ?? '',
      completionsUrl: liveHost.dataset['completionsUrl'] ?? '',
      analysisWorkerUrl: liveHost.dataset['analysisWorkerUrl'] ?? '',
      analysisWasmUrl: liveHost.dataset['analysisWasmUrl'] ?? '',
      analysisBundleUrl: liveHost.dataset['analysisBundleUrl'] ?? '',
      analysisDocsUrl: liveHost.dataset['analysisDocsUrl'] ?? '',
      files: liveFiles,
    });
  }
  startApp({
    root,
    exercise,
    language,
    labels,
    files: templateSourceFiles(article),
    docs: createDocPanel((readJson('iv-docs') ?? {}) as GoDocs, labels),
    profile: readJson('iv-profile') as FlameProfile | undefined,
    assets: new Map([...article.querySelectorAll<HTMLElement>('[data-iv-asset]')].map((asset) => [asset.dataset['ivAsset'] ?? '', asset.dataset['url'] ?? ''])),
    nextExercise: nextUrl !== undefined && nextTitle !== undefined ? { url: nextUrl, title: nextTitle } : undefined,
    track: trackUrl !== undefined && trackTitle !== undefined ? { url: trackUrl, title: trackTitle } : undefined,
  });
}

main();
