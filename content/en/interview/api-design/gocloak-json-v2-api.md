---
title: "Why not call encoding/json/v2 directly?"
description: "gocloak does not call encoding/json/v2 directly because the v2 API encodes nil slices as [], omits other values with omitempty and matches names case-sensitively, which changes what a Keycloak PUT does."
exercise: "api-design/032-gocloak-json-v2-api"
level: "expert"
weight: 32
---
