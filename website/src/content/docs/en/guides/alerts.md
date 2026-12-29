---
title: Alerts
description: "The list, the alert page and cleanup."
sidebar:
  order: 5
---

![List of alerts](../../../../assets/screens/en/alerts.png)

An alert is **open**, **acknowledged** or **closed**, with a priority from P1 to P5. Filter by status and act on
several at once.

## The alert page

![Alert page with playbook, graphs and timeline](../../../../assets/screens/en/alert.png)

It shows what is waiting, the playbook and graphs, the details, who was notified and a timeline where anyone
involved can comment.

The playbook and graph come as annotations of the alert: `runbook_url` and `dashboard_url`. Grafana panel and
dashboard links are read on their own. When opening an alert by hand, fill in the two fields.

## Noise

Mark an alert as noise (possibly or yes) to see later which rules deserve tuning.

## Automatic cleanup

In **Settings → General**, choose after how many days untouched alerts are closed and closed ones deleted.
