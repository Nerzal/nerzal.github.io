---
title: "fasthttp or plain net/http instead of resty: what do you ship?"
description: "gocloak stays on resty v2 because fasthttp and plain net/http are within noise end to end, and replacing resty would break RestyClient(), SetRestyClient and users' proxy, TLS and tracing configuration."
exercise: "api-design/033-gocloak-http-client-swap"
level: "expert"
weight: 33
---
