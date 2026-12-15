---
title: "Finding a leaking goroutine"
description: "Go interview exercise on goroutine leaks: a first-response fan-in over an unbuffered channel leaves n-1 goroutines blocked per call, found with the goroutine profile and prevented with a buffered channel, verified on Go 1.27.4."
exercise: "go-internals/016-goroutine-leak"
level: "intermediate"
weight: 16
---
