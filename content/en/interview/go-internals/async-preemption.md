---
title: "A goroutine that never yields"
description: "Go interview exercise on scheduler preemption: since Go 1.14 a goroutine in a tight loop is preempted asynchronously, and with GODEBUG=asyncpreemptoff=1 the same program hangs, verified on Go 1.27.4."
exercise: "go-internals/010-async-preemption"
level: "intermediate"
weight: 10
---
