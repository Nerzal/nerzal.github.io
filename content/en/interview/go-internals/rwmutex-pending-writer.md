---
title: "A waiting writer blocks new readers"
description: "Go interview exercise on sync.RWMutex: a pending Lock makes further RLock calls wait, so taking a read lock twice can deadlock, and sync.Mutex has a starvation mode after 1 ms, verified on Go 1.27.4."
exercise: "go-internals/012-rwmutex-pending-writer"
level: "intermediate"
weight: 12
---
