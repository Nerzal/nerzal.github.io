---
title: "Why do independent per-worker counters slow each other down?"
description: "Go interview exercise: find false sharing between per-goroutine counters in adjacent slice slots and compare cache line padding, atomics and goroutine-local counters with b.RunParallel on a 24-thread CPU."
exercise: "code-analysis/024-false-sharing"
level: "expert"
weight: 24
---
