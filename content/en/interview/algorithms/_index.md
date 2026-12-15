---
title: "Algorithms for coding interviews"
description: "Recognise the common coding interview patterns, pick an approach with its complexity, spot the bug in a rushed solution, then solve the task locally in Go or Python."
weight: -2
---

Each task trains one coding-interview pattern: in the browser you pick an approach and state its complexity, spot the bug in a rushed solution and answer follow-ups — optionally solve the same task locally in Go or Python.

<details class="iv-setup-details">
<summary>Local setup for Go &amp; Python (optional)</summary>

Clone the repository once:

```bash
git clone https://github.com/Nerzal/nerzal.github.io.git
cd nerzal.github.io/assets/interview
```

Write your solution in `practice/practice.go` or `python/practice.py`, then let the tests judge it:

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

You need [Go 1.27](https://go.dev/dl/) and [Python 3.10 or newer](https://www.python.org/downloads/). Set a 30 minute timer and talk through your approach out loud while you type.

</details>
