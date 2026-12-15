---
title: "Warum allokiert diese Funktion? go build -gcflags=-m lesen"
description: "Go-Interviewübung: die echte Ausgabe von go build -gcflags=-m lesen, die Zeilen markieren, in denen Werte auf den Heap escapen (zurückgegebener Zeiger, Interface-Boxing, von einer Closure eingefangene Variable, großer Puffer), und jeden Fix mit allocs/op bestätigen."
exercise: "profiling/009-escape-analysis"
level: "intermediate"
weight: 9
---
