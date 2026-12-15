---
title: "Graceful shutdown on SIGTERM"
description: "Go interview exercise on graceful shutdown: http.Server.Serve returns ErrServerClosed as soon as Shutdown starts, so a Run that returns then drops in-flight requests, verified on Go 1.27.4 with a real listener."
exercise: "go-internals/019-graceful-shutdown"
level: "expert"
weight: 19
---
