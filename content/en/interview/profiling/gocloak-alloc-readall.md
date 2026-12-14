---
title: "Two thirds of all allocated bytes in one frame: what reads the body?"
description: "Real gocloak heap profile of GetUsers(1000): resty's readAllWithLimit allocates 61.6 % of all bytes, and reading the body directly with SetDirectBodyRead cuts allocated bytes by 39 %."
exercise: "profiling/033-gocloak-alloc-readall"
level: "expert"
weight: 33
---
