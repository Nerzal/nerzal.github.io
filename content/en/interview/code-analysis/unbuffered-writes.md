---
title: "Why does exporting 2,000 rows to a file take 18 ms?"
description: "Go interview exercise: replace many small writes to an os.File with bufio.Writer, and see how a forgotten Flush silently truncates the file, with numbers from Go 1.27.4."
exercise: "code-analysis/017-unbuffered-writes"
level: "intermediate"
weight: 17
---
