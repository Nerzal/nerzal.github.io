---
title: "Algorithmen fürs Coding-Interview"
description: "Erkenne die gängigen Muster aus Coding-Interviews, wähle einen Ansatz mit seiner Komplexität, finde den Bug in einer hastigen Lösung und löse die Aufgabe dann im Go-Editor im Browser oder lokal in Go oder Python."
weight: -2
---

Jede Aufgabe trainiert ein Muster aus Coding-Interviews. Im Browser wählst du Ansatz und Komplexität, findest den Bug in einer hastigen Lösung und beantwortest Nachfragen. Danach schreibst du die Lösung selbst: Jede Aufgabenseite hat einen Go-Editor mit Stoppuhr, der die echten Tests der Aufgabe in deinem Browser ausführt. Oder du löst sie lokal in Go oder Python.

<details class="iv-setup-details">
<summary>Lokales Setup für Go &amp; Python (optional)</summary>

Klone das Repository einmal:

```bash
git clone https://github.com/Nerzal/nerzal.github.io.git
cd nerzal.github.io/assets/interview
```

Schreib deine Lösung in `practice/practice.go` oder `python/practice.py` und lass die Tests urteilen:

{{< os-tabs >}}
{{< os-tab "Linux / macOS" >}}

```bash
go test -tags practice ./algorithms/001-pair-with-sum/practice
cd algorithms/001-pair-with-sum/python && PRACTICE=1 python3 -m unittest
```

{{< /os-tab >}}
{{< os-tab "Windows (PowerShell)" >}}

```powershell
go test -tags practice ./algorithms/001-pair-with-sum/practice
cd algorithms/001-pair-with-sum/python; $env:PRACTICE = "1"; python -m unittest
```

{{< /os-tab >}}
{{< /os-tabs >}}

Du brauchst [Go 1.27](https://go.dev/dl/) und [Python 3.10 oder neuer](https://www.python.org/downloads/). Stell einen Timer auf 30 Minuten und erkläre deinen Ansatz laut, während du tippst.

</details>
