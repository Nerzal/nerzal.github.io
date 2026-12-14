---
title: "Why does this function allocate? Reading go build -gcflags=-m"
description: "Go interview exercise: read real go build -gcflags=-m output, mark the lines where values escape to the heap (returned pointer, interface boxing, closure capture, large buffer) and confirm each fix with allocs/op."
exercise: "profiling/009-escape-analysis"
level: "intermediate"
weight: 9
---
