---
title: "Warum ein Data Race nie harmlos ist"
description: "Go-Interviewübung zum Speichermodell: Ein unsynchronisiertes Flag und ein einfacher Wert bilden einen Data Race, den der Race Detector meldet, während ein atomic.Bool den Wert sicher veröffentlicht, geprüft mit Go 1.27.4 und go run -race."
exercise: "go-internals/017-memory-model-data-race"
level: "expert"
weight: 17
---
