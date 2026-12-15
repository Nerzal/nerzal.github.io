---
title: "Warum die letzte Goroutine zuerst läuft"
description: "Go-Interviewübung zum Scheduler: Mit einem P liegt die zuletzt erzeugte Goroutine im runnext-Slot und läuft vor den älteren der lokalen Queue, die Ausgabe ist also 2, 0, 1, geprüft mit Go 1.27.4."
exercise: "go-internals/024-scheduler-runnext"
level: "expert"
weight: 24
---
