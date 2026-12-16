import type { Language } from './types';

export interface Labels {
  readonly stepOf: string;
  readonly stepsNav: string;
  readonly check: string;
  readonly clearSelection: string;
  readonly checkGroup: string;
  readonly nextGroup: string;
  readonly groupProgress: string;
  readonly next: string;
  readonly back: string;
  readonly finish: string;
  readonly reveal: string;
  readonly restart: string;
  readonly restartConfirm: string;
  readonly choose: string;
  readonly chosen: string;
  readonly choicesNav: string;
  readonly previousChoice: string;
  readonly nextChoice: string;
  readonly choiceOf: string;
  readonly allFound: string;
  readonly allFoundAttempts: string;
  readonly foundCount: string;
  readonly foundLevers: string;
  readonly extraLineOne: string;
  readonly extraLines: string;
  readonly extraFrameOne: string;
  readonly extraFrames: string;
  readonly nothingSelected: string;
  readonly revealed: string;
  readonly correctChoice: string;
  readonly wrongChoice: string;
  readonly correctlyJudged: string;
  readonly verdictRightSelected: string;
  readonly verdictRightSkipped: string;
  readonly verdictMissed: string;
  readonly verdictFalsePick: string;
  readonly yourChoice: string;
  readonly lineLabel: string;
  readonly docClose: string;
  readonly docOpen: string;
  readonly docsUsed: string;
  readonly score: string;
  readonly modelAnswer: string;
  readonly yourAnswers: string;
  readonly nextExercise: string;
  readonly backToTrack: string;
  readonly topTable: string;
  readonly flameLabel: string;
  readonly flameLabelGeneric: string;
  readonly flameViewList: string;
  readonly flameViewGraph: string;
  readonly flameInspectorEmpty: string;
  readonly diagramAsText: string;
  readonly tapDiagramHint: string;
  readonly pprofOriginal: string;
  readonly pprofGraphAlt: string;
  readonly pprofDownload: string;
  readonly nodesLabel: string;
  readonly foundNodes: string;
  readonly extraNodeOne: string;
  readonly extraNodes: string;
  readonly selectedCount: string;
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
  readonly answerTimeUp: string;
  readonly timerStart: string;
  readonly timerHint: string;
  readonly showOptions: string;
  readonly skipAnswer: string;
  readonly yourAnswer: string;
  readonly rateTitle: string;
  readonly rateFull: string;
  readonly ratePartial: string;
  readonly rateNone: string;
  readonly rated: string;
  readonly shortcutHint: string;
  readonly statusCorrect: string;
  readonly statusExtra: string;
  readonly modeLabel: string;
  readonly modeDirect: string;
  readonly modeInterview: string;
  readonly modeDirectHint: string;
  readonly modeInterviewHint: string;
}

const english: Labels = {
  stepOf: 'Step {current} of {total}',
  stepsNav: 'Exercise steps',
  check: 'Check',
  clearSelection: 'Clear selection',
  checkGroup: 'Check group',
  nextGroup: 'Next group',
  groupProgress: 'Group {current} of {total}',
  next: 'Continue',
  back: 'Back',
  finish: 'Show results',
  reveal: 'Show solution',
  restart: 'Start over',
  restartConfirm: 'Really start over?',
  choose: 'Select',
  chosen: 'Selected',
  choicesNav: 'Answers',
  previousChoice: 'Previous answer',
  nextChoice: 'Next answer',
  choiceOf: '{current} of {total}',
  allFound: 'All problems found.',
  allFoundAttempts: 'All problems found (attempt {attempts}).',
  foundCount: '{found} of {total} problems found.',
  foundLevers: '{found} of {total} levers found.',
  extraLineOne: '1 marked line is not part of a problem.',
  extraLines: '{count} marked lines are not part of a problem.',
  extraFrameOne: '1 selected frame is not a lever.',
  extraFrames: '{count} selected frames are not a lever.',
  nothingSelected: 'Select at least one entry first.',
  revealed: 'Solution shown. This step counts as not solved.',
  correctChoice: 'This one holds up.',
  wrongChoice: 'This one does not hold up.',
  correctlyJudged: '{correct} of {total} statements judged correctly.',
  verdictRightSelected: 'Correctly selected',
  verdictRightSkipped: 'Correctly skipped',
  verdictMissed: 'Missed (this applies)',
  verdictFalsePick: 'Does not apply',
  yourChoice: 'Your choice',
  lineLabel: 'Line {line}',
  docClose: 'Close documentation',
  docOpen: 'Show documentation for {name}',
  docsUsed: 'Go docs in this file',
  score: 'Score',
  modelAnswer: 'How you could say it in the interview',
  yourAnswers: 'Your answers from this exercise',
  nextExercise: 'Next exercise',
  backToTrack: 'Back to track',
  topTable: 'pprof -top',
  flameLabel: 'CPU flame graph, select frames',
  flameLabelGeneric: 'Flame graph, select frames',
  flameViewList: 'List view',
  flameViewGraph: 'Flame graph',
  flameInspectorEmpty: 'Hover or focus a frame to inspect its full name and share.',
  diagramAsText: 'Diagram as text',
  tapDiagramHint: 'Select the matching components directly in the diagram.',
  pprofOriginal: 'Original pprof view',
  pprofGraphAlt: 'Call graph from go tool pprof -svg, opens full size',
  pprofDownload: 'Download {file} and open it in the pprof web UI:',
  nodesLabel: 'Components, select the ones that answer the question',
  foundNodes: 'Found {found} of {total}.',
  extraNodeOne: '1 selected component is not part of the answer.',
  extraNodes: '{count} selected components are not part of the answer.',
  selectedCount: 'Selected: {selected} · Targets: {total}',
  seconds: 's',
  ownCode: 'your code and the libraries it calls',
  runtimeCode: 'Go runtime',
  resumeNotice: 'Continued where you left off.',
  bestScore: 'Best score so far: {score}',
  answerFirstTitle: 'Your answer first',
  answerFirstChoose: 'How would you solve it? Write down your approach before you see the proposals.',
  answerFirstJudge: 'Answer in your own words before you see the statements.',
  answerFirstWeigh: 'Which pros and cons does your choice have? Note them before you see the list.',
  answerTime: '{time} left',
  answerTimeUp: 'Time is up. Wrap up in one sentence.',
  timerStart: 'Start 2:00 timer',
  timerHint: 'Aim for ~1–2 min',
  showOptions: 'Show the options',
  skipAnswer: 'Skip',
  yourAnswer: 'Your answer',
  rateTitle: 'Compare with the solution. How close was your own answer?',
  rateFull: 'I had it',
  ratePartial: 'Partly',
  rateNone: 'Missed it',
  rated: 'Saved: {rating}.',
  shortcutHint: 'Ctrl+Enter',
  statusCorrect: 'correct',
  statusExtra: 'not part of solution',
  modeLabel: 'Practice mode',
  modeDirect: 'Direct',
  modeInterview: 'Interview',
  modeDirectHint: 'Show options immediately without typing first',
  modeInterviewHint: 'Write your own answer first, then compare with the options',
};

const german: Labels = {
  stepOf: 'Schritt {current} von {total}',
  stepsNav: 'Übungsschritte',
  check: 'Prüfen',
  clearSelection: 'Auswahl leeren',
  checkGroup: 'Gruppe prüfen',
  nextGroup: 'Nächste Gruppe',
  groupProgress: 'Gruppe {current} von {total}',
  next: 'Weiter',
  back: 'Zurück',
  finish: 'Auswertung zeigen',
  reveal: 'Lösung zeigen',
  restart: 'Von vorn beginnen',
  restartConfirm: 'Wirklich von vorn?',
  choose: 'Auswählen',
  chosen: 'Ausgewählt',
  choicesNav: 'Antworten',
  previousChoice: 'Vorherige Antwort',
  nextChoice: 'Nächste Antwort',
  choiceOf: '{current} von {total}',
  allFound: 'Alle Probleme gefunden.',
  allFoundAttempts: 'Alle Probleme gefunden (Versuch {attempts}).',
  foundCount: '{found} von {total} Problemen gefunden.',
  foundLevers: '{found} von {total} Hebeln gefunden.',
  extraLineOne: '1 markierte Zeile gehört zu keinem Problem.',
  extraLines: '{count} markierte Zeilen gehören zu keinem Problem.',
  extraFrameOne: '1 gewählter Frame ist kein Hebel.',
  extraFrames: '{count} gewählte Frames sind kein Hebel.',
  nothingSelected: 'Wähle zuerst mindestens einen Eintrag aus.',
  revealed: 'Lösung angezeigt. Dieser Schritt zählt als nicht gelöst.',
  correctChoice: 'Diese Lösung trägt.',
  wrongChoice: 'Diese Lösung trägt nicht.',
  correctlyJudged: '{correct} von {total} Aussagen richtig bewertet.',
  verdictRightSelected: 'Richtig gewählt',
  verdictRightSkipped: 'Richtig ausgelassen',
  verdictMissed: 'Übersehen (trifft zu)',
  verdictFalsePick: 'Trifft nicht zu',
  yourChoice: 'Deine Wahl',
  lineLabel: 'Zeile {line}',
  docClose: 'Dokumentation schließen',
  docOpen: 'Dokumentation zu {name} zeigen',
  docsUsed: 'Go-Doku in dieser Datei',
  score: 'Punkte',
  modelAnswer: 'So könntest du es im Interview sagen',
  yourAnswers: 'Deine Antworten aus dieser Übung',
  nextExercise: 'Nächste Übung',
  backToTrack: 'Zurück zum Track',
  topTable: 'pprof -top',
  flameLabel: 'CPU-Flame-Graph, Frames auswählen',
  flameLabelGeneric: 'Flame-Graph, Frames auswählen',
  flameViewList: 'Listenansicht',
  flameViewGraph: 'Flame-Graph',
  flameInspectorEmpty: 'Frame mit Maus oder Tastatur anwählen, um Namen und Anteil zu sehen.',
  diagramAsText: 'Diagramm als Text',
  tapDiagramHint: 'Wähle die passenden Komponenten direkt im Diagramm aus.',
  pprofOriginal: 'Originale pprof-Ansicht',
  pprofGraphAlt: 'Aufrufgraph aus go tool pprof -svg, öffnet in voller Größe',
  pprofDownload: '{file} herunterladen und in der pprof-Weboberfläche öffnen:',
  nodesLabel: 'Komponenten, wähle die passenden aus',
  foundNodes: '{found} von {total} gefunden.',
  extraNodeOne: '1 gewählte Komponente gehört nicht zur Antwort.',
  extraNodes: '{count} gewählte Komponenten gehören nicht zur Antwort.',
  selectedCount: 'Gewählt: {selected} · Gesucht: {total}',
  seconds: 's',
  ownCode: 'dein Code und die Bibliotheken, die er aufruft',
  runtimeCode: 'Go-Runtime',
  resumeNotice: 'Du machst dort weiter, wo du aufgehört hast.',
  bestScore: 'Bisher bestes Ergebnis: {score}',
  answerFirstTitle: 'Erst deine Antwort',
  answerFirstChoose: 'Wie würdest du es lösen? Schreib deinen Ansatz auf, bevor du die Vorschläge siehst.',
  answerFirstJudge: 'Antworte in eigenen Worten, bevor du die Aussagen siehst.',
  answerFirstWeigh: 'Welche Vor- und Nachteile hat deine Wahl? Notiere sie, bevor du die Liste siehst.',
  answerTime: 'Noch {time}',
  answerTimeUp: 'Zeit um. Fass es in einem Satz zusammen.',
  timerStart: '2:00-Timer starten',
  timerHint: 'Richtwert: ~1–2 Min.',
  showOptions: 'Optionen zeigen',
  skipAnswer: 'Überspringen',
  yourAnswer: 'Deine Antwort',
  rateTitle: 'Vergleiche mit der Lösung. Wie nah war deine eigene Antwort dran?',
  rateFull: 'Hatte ich',
  ratePartial: 'Teilweise',
  rateNone: 'Nicht gewusst',
  rated: 'Gespeichert: {rating}.',
  shortcutHint: 'Strg+Enter',
  statusCorrect: 'richtig',
  statusExtra: 'nicht Teil der Lösung',
  modeLabel: 'Übungsmodus',
  modeDirect: 'Direkt',
  modeInterview: 'Interview',
  modeDirectHint: 'Optionen sofort zeigen ohne Freitext-Hürde',
  modeInterviewHint: 'Erst frei formulieren, dann mit den Optionen vergleichen',
};

export const labelsByLanguage: Readonly<Record<Language, Labels>> = { en: english, de: german };

export function format(template: string, values: Readonly<Record<string, string | number>>): string {
  return template.replace(/\{(\w+)\}/g, (placeholder, key: string) => {
    const value = values[key];
    return value === undefined ? placeholder : String(value);
  });
}

export function plural(count: number, singular: string, many: string): string {
  return count === 1 ? singular : format(many, { count });
}
