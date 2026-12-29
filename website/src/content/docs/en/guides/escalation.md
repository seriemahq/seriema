---
title: Escalation policies
description: "Who is called, and when."
sidebar:
  order: 3
---

## Create a policy

Open the team, then **Policies → New policy**. A policy is a list of steps. Each step says who to call and how many
minutes to wait before the next one. It can start over up to 9 times.

![Policies of a team](../../../../assets/screens/en/policies.png)

A step can call:

- whoever is on call in a **schedule**, or in one rotation of it;
- a **person**;
- a **channel** (Slack, Telegram, Discord, Rocket.Chat, Teams or webhook).

Then choose the policy of each service in **Settings → Integrations**. A service without a policy notifies, once,
whoever is on call in every schedule of its team. A team without schedules is then not notified at all.

## Acknowledge, close, escalate

Acknowledging or closing stops the escalation and cancels what was not sent yet. **Escalate now** brings the next
step forward.
