---
title: "What escapes to the heap"
description: "Go interview exercise on escape analysis: a local whose address is returned is moved to the heap, a plain value is not, and inlining can remove the allocation, verified with go build -gcflags=-m and testing.AllocsPerRun on Go 1.27.4."
exercise: "go-internals/021-escape-analysis"
level: "expert"
weight: 21
---
