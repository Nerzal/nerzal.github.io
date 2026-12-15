---
title: "Why the last goroutine runs first"
description: "Go interview exercise on the scheduler: with one P the most recently created goroutine sits in the runnext slot and runs before the older ones in the local queue, so the output is 2, 0, 1, verified on Go 1.27.4."
exercise: "go-internals/024-scheduler-runnext"
level: "expert"
weight: 24
---
