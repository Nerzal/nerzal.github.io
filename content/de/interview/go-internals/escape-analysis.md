---
title: "Was auf den Heap entkommt"
description: "Go-Interviewübung zur Escape-Analyse: Eine lokale Variable, deren Adresse zurückgegeben wird, landet auf dem Heap, ein einfacher Wert nicht, und Inlining kann die Allokation entfernen, geprüft mit go build -gcflags=-m und testing.AllocsPerRun unter Go 1.27.4."
exercise: "go-internals/021-escape-analysis"
level: "expert"
weight: 21
---
