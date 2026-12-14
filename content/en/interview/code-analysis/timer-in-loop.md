---
title: "What does time.After cost inside a hot select loop?"
description: "Go interview exercise: replace time.After in a hot select loop with one reusable time.Timer and Reset, and see why a timer that is never reset breaks the idle timeout, with numbers from Go 1.27.4."
exercise: "code-analysis/020-timer-in-loop"
level: "intermediate"
weight: 20
---
