---
title: "Opt-in or default: how do you ship a faster body read?"
description: "gocloak ships SetDirectBodyRead() as an opt-in because the 39 % byte saving skips resty's OnAfterResponse hooks and SetDebug body logging, and wrapping the transport would break Transport()."
exercise: "api-design/031-gocloak-opt-in-option"
level: "expert"
weight: 31
---
