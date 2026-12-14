---
title: "Why does this row encoder create so much garbage?"
description: "Go interview exercise: find the per-row bytes.Buffer and temporary strings in a row encoder, and fix them with a reused buffer or sync.Pool, with benchmark numbers from Go 1.27.4."
exercise: "code-analysis/004-buffer-reuse"
level: "intermediate"
weight: 4
---
