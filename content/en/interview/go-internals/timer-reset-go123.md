---
title: "Timer channels since Go 1.23"
description: "Go interview exercise on timers: since Go 1.23 timer channels are synchronous, so an expired timer that was never read has length 0 and Reset leaves no stale value, verified on Go 1.27.4 with testing/synctest."
exercise: "go-internals/015-timer-reset-go123"
level: "intermediate"
weight: 15
---
