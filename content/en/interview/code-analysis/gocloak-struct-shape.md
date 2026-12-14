---
title: "Pointer fields, value fields or your own struct: what saves allocations?"
description: "Decoding 1000 Keycloak users costs about 25,000 allocations with pointer fields; value fields allocate 49 % more bytes and break PUT semantics, and an own 8-field struct cuts bytes by 72 %."
exercise: "code-analysis/031-gocloak-struct-shape"
level: "expert"
weight: 31
---
