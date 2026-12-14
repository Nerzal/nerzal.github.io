---
title: "Why does a one-line counter cost 68 ns when 24 threads call it?"
description: "Go interview exercise: compare a mutex, atomic.Int64 and cache-line-padded sharded counters for a hot request counter under contention, and find where atomics break the consistency of fields that must change together."
exercise: "code-analysis/025-atomic-vs-mutex"
level: "expert"
weight: 25
---
