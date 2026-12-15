---
title: "Warum verbringt encoding/json 21 % seiner Zeit in checkValid?"
description: "Echtes gocloak-CPU-Profil beim Dekodieren von 1000 Usern: Die v1-Engine von encoding/json verbringt rund 21 % ihrer Zeit in checkValid, die v2-Engine von Go 1.27 entfernt diesen Durchgang, macht kleine Marshals aber 44 bis 50 % langsamer."
exercise: "profiling/032-gocloak-json-checkvalid"
level: "intermediate"
weight: 32
---
