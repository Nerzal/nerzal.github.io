---
title: "Warum nicht direkt encoding/json/v2 aufrufen?"
description: "gocloak ruft encoding/json/v2 nicht direkt auf, weil die v2-API nil-Slices als [] kodiert, mit omitempty andere Werte weglässt und Namen case-sensitiv abgleicht, was ändert, was ein Keycloak-PUT tut."
exercise: "api-design/032-gocloak-json-v2-api"
level: "expert"
weight: 32
---
