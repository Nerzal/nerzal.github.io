---
title: "Recover only works in the same goroutine"
description: "Go interview exercise on defer, panic and recover: a deferred recover in main cannot catch a panic in another goroutine, so the process exits with status 2, verified on Go 1.27.4."
exercise: "go-internals/005-defer-recover-goroutine"
level: "beginner"
weight: 5
---
