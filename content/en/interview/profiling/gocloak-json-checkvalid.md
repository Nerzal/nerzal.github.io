---
title: "Why does encoding/json spend 21 % of its time in checkValid?"
description: "Real gocloak CPU profile of decoding 1000 users: the v1 encoding/json engine spends about 21 % in checkValid, and the Go 1.27 v2 engine removes that pass but slows small marshals by 44 to 50 %."
exercise: "profiling/032-gocloak-json-checkvalid"
level: "intermediate"
weight: 32
---
