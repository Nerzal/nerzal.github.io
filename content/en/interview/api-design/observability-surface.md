---
title: "What should a database client expose for observability?"
description: "Go interview exercise: replace exported mutable counters in a database client with a Stats snapshot like sql.DBStats, an observer callback, or expvar, and test exact counts under concurrency, independence of several clients and how the stats struct can grow."
exercise: "api-design/029-observability-surface"
level: "expert"
weight: 29
---
