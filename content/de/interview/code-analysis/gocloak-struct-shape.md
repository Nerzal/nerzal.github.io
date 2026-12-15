---
title: "Pointer-Felder, Wert-Felder oder ein eigenes Struct: Was spart Allokationen?"
description: "Das Dekodieren von 1000 Keycloak-Usern kostet mit Pointer-Feldern rund 25.000 Allokationen; Wert-Felder allokieren 49 % mehr Bytes und brechen die PUT-Semantik, und ein eigenes Struct mit 8 Feldern senkt die Bytes um 72 %."
exercise: "code-analysis/031-gocloak-struct-shape"
level: "expert"
weight: 31
---
