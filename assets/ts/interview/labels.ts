import type { Language } from './types';

export interface Labels {
  readonly stepOf: string;
  readonly check: string;
  readonly next: string;
  readonly finish: string;
  readonly reveal: string;
  readonly restart: string;
  readonly choose: string;
  readonly allFound: string;
  readonly foundCount: string;
  readonly extraLines: string;
  readonly extraFrames: string;
  readonly nothingSelected: string;
  readonly revealed: string;
  readonly correctChoice: string;
  readonly wrongChoice: string;
  readonly correctlyJudged: string;
  readonly optionCorrect: string;
  readonly optionWrong: string;
  readonly shouldSelect: string;
  readonly shouldNotSelect: string;
  readonly yourChoice: string;
  readonly lineLabel: string;
  readonly docClose: string;
  readonly docOpen: string;
  readonly score: string;
  readonly modelAnswer: string;
  readonly topTable: string;
  readonly flameLabel: string;
  readonly diagramAsText: string;
  readonly pprofOriginal: string;
  readonly pprofGraphAlt: string;
  readonly pprofDownload: string;
  readonly nodesLabel: string;
  readonly foundNodes: string;
  readonly extraNodes: string;
  readonly seconds: string;
  readonly ownCode: string;
  readonly runtimeCode: string;
  readonly resumeNotice: string;
  readonly bestScore: string;
  readonly answerFirstTitle: string;
  readonly answerFirstChoose: string;
  readonly answerFirstJudge: string;
  readonly answerFirstWeigh: string;
  readonly answerTime: string;
  readonly showOptions: string;
  readonly skipAnswer: string;
  readonly yourAnswer: string;
  readonly rateTitle: string;
  readonly rateFull: string;
  readonly ratePartial: string;
  readonly rateNone: string;
  readonly rated: string;
}

const english: Labels = {
  stepOf: 'Step {current} of {total}',
  check: 'Check',
  next: 'Continue',
  finish: 'Show results',
  reveal: 'Show solution',
  restart: 'Start over',
  choose: 'Choose this',
  allFound: 'All problems found.',
  foundCount: '{found} of {total} problems found.',
  extraLines: '{count} marked lines are not part of a problem.',
  extraFrames: '{count} selected frames are not a lever.',
  nothingSelected: 'Select at least one entry first.',
  revealed: 'Solution shown. This step counts as not solved.',
  correctChoice: 'This one holds up.',
  wrongChoice: 'This one does not hold up.',
  correctlyJudged: '{correct} of {total} statements judged correctly.',
  optionCorrect: 'Correct',
  optionWrong: 'Wrong',
  shouldSelect: 'true, should be selected',
  shouldNotSelect: 'false, should not be selected',
  yourChoice: 'Your choice',
  lineLabel: 'Line {line}',
  docClose: 'Close documentation',
  docOpen: 'Show documentation for {name}',
  score: 'Score',
  modelAnswer: 'How you could say it in the interview',
  topTable: 'pprof -top',
  flameLabel: 'CPU flame graph, select frames',
  diagramAsText: 'Diagram as text',
  pprofOriginal: 'Original pprof view',
  pprofGraphAlt: 'Call graph from go tool pprof -svg, opens full size',
  pprofDownload: 'Download {file} and open it in the pprof web UI:',
  nodesLabel: 'Components, select the ones that answer the question',
  foundNodes: 'Found {found} of {total}.',
  extraNodes: '{count} selected component(s) are not part of the answer.',
  seconds: 's',
  ownCode: 'your code and the libraries it calls',
  runtimeCode: 'Go runtime',
  resumeNotice: 'Continued where you left off.',
  bestScore: 'Best score so far: {score}',
  answerFirstTitle: 'Your answer first',
  answerFirstChoose: 'How would you solve it? Write down your approach before you see the proposals.',
  answerFirstJudge: 'Answer in your own words before you see the statements.',
  answerFirstWeigh: 'Which pros and cons does your choice have? Note them before you see the list.',
  answerTime: '{time} on this question',
  showOptions: 'Show the options',
  skipAnswer: 'Skip',
  yourAnswer: 'Your answer',
  rateTitle: 'Compare with the solution. How close was your own answer?',
  rateFull: 'I had it',
  ratePartial: 'Partly',
  rateNone: 'Missed it',
  rated: 'Saved: {rating}.',
};

const german: Labels = {
  stepOf: 'Schritt {current} von {total}',
  check: 'Prüfen',
  next: 'Weiter',
  finish: 'Auswertung zeigen',
  reveal: 'Lösung zeigen',
  restart: 'Von vorn beginnen',
  choose: 'Diese wählen',
  allFound: 'Alle Probleme gefunden.',
  foundCount: '{found} von {total} Problemen gefunden.',
  extraLines: '{count} markierte Zeilen gehören zu keinem Problem.',
  extraFrames: '{count} gewählte Frames sind kein Hebel.',
  nothingSelected: 'Wähle zuerst mindestens einen Eintrag aus.',
  revealed: 'Lösung angezeigt. Dieser Schritt zählt als nicht gelöst.',
  correctChoice: 'Diese Lösung trägt.',
  wrongChoice: 'Diese Lösung trägt nicht.',
  correctlyJudged: '{correct} von {total} Aussagen richtig bewertet.',
  optionCorrect: 'Richtig',
  optionWrong: 'Falsch',
  shouldSelect: 'stimmt, gehört ausgewählt',
  shouldNotSelect: 'stimmt nicht, gehört nicht ausgewählt',
  yourChoice: 'Deine Wahl',
  lineLabel: 'Zeile {line}',
  docClose: 'Dokumentation schließen',
  docOpen: 'Dokumentation zu {name} zeigen',
  score: 'Punkte',
  modelAnswer: 'So könntest du es im Interview sagen',
  topTable: 'pprof -top',
  flameLabel: 'CPU-Flame-Graph, Frames auswählen',
  diagramAsText: 'Diagramm als Text',
  pprofOriginal: 'Originale pprof-Ansicht',
  pprofGraphAlt: 'Aufrufgraph aus go tool pprof -svg, öffnet in voller Größe',
  pprofDownload: '{file} herunterladen und in der pprof-Weboberfläche öffnen:',
  nodesLabel: 'Komponenten, wähle die passenden aus',
  foundNodes: '{found} von {total} gefunden.',
  extraNodes: '{count} gewählte Komponente(n) gehören nicht zur Antwort.',
  seconds: 's',
  ownCode: 'dein Code und die Bibliotheken, die er aufruft',
  runtimeCode: 'Go-Runtime',
  resumeNotice: 'Du machst dort weiter, wo du aufgehört hast.',
  bestScore: 'Bisher bestes Ergebnis: {score}',
  answerFirstTitle: 'Erst deine Antwort',
  answerFirstChoose: 'Wie würdest du es lösen? Schreib deinen Ansatz auf, bevor du die Vorschläge siehst.',
  answerFirstJudge: 'Antworte in eigenen Worten, bevor du die Aussagen siehst.',
  answerFirstWeigh: 'Welche Vor- und Nachteile hat deine Wahl? Notiere sie, bevor du die Liste siehst.',
  answerTime: '{time} für diese Frage',
  showOptions: 'Optionen zeigen',
  skipAnswer: 'Überspringen',
  yourAnswer: 'Deine Antwort',
  rateTitle: 'Vergleiche mit der Lösung. Wie nah war deine eigene Antwort dran?',
  rateFull: 'Hatte ich',
  ratePartial: 'Teilweise',
  rateNone: 'Nicht gewusst',
  rated: 'Gespeichert: {rating}.',
};

export const labelsByLanguage: Readonly<Record<Language, Labels>> = { en: english, de: german };

export function format(template: string, values: Readonly<Record<string, string | number>>): string {
  return template.replace(/\{(\w+)\}/g, (placeholder, key: string) => {
    const value = values[key];
    return value === undefined ? placeholder : String(value);
  });
}
