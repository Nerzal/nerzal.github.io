---
title: "Why a data race is never benign"
description: "Go interview exercise on the memory model: an unsynchronized flag and a plain value form a data race that the race detector reports, while an atomic.Bool publishes the value safely, verified on Go 1.27.4 with go run -race."
exercise: "go-internals/017-memory-model-data-race"
level: "expert"
weight: 17
---
