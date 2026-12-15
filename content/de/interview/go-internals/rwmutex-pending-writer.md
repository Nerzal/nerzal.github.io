---
title: "Ein wartender Writer blockiert neue Reader"
description: "Go-Interviewübung zu sync.RWMutex: Ein wartendes Lock lässt weitere RLock-Aufrufe warten, ein zweimaliges Read-Lock kann also verklemmen, und sync.Mutex hat nach 1 ms einen Starvation-Modus, geprüft mit Go 1.27.4."
exercise: "go-internals/012-rwmutex-pending-writer"
level: "intermediate"
weight: 12
---
