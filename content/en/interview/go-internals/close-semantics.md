---
title: "What close does to a channel"
description: "Go interview exercise on channel close: a closed channel drains its buffer, then yields zero values with ok false, and a send on it panics, verified on Go 1.27.4."
exercise: "go-internals/003-close-semantics"
level: "beginner"
weight: 3
---
