---
title: Heartbeats and maintenance
description: "Watch jobs and silence services."
sidebar:
  order: 8
---

## Heartbeats

For a job that must run regularly, create a heartbeat on the service and call its address at the end of each run. If
it stays silent longer than the limit, an alert opens; the next call closes it.

```bash
curl -fsS https://oncall.example.com/api/heartbeat/hb_...
```

In a crontab:

```bash
0 3 * * * /usr/local/bin/backup && curl -fsS https://oncall.example.com/api/heartbeat/hb_...
```

## Maintenance mode

Turn it on for 1, 2 or 4 hours on a service. Alerts are still recorded, but nobody is notified until it ends; those
still open then start their escalation from the first step.
