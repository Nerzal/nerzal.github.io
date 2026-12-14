---
title: "27 % of the CPU in TLS handshakes: which frame do you change?"
description: "Real gocloak CPU profile: 27 % of the CPU of the old connection pool is spent in TLS handshakes, and the fix is raising MaxIdleConnsPerHost from GOMAXPROCS+1 to 100."
exercise: "profiling/031-gocloak-tls-handshakes"
level: "expert"
weight: 31
---
