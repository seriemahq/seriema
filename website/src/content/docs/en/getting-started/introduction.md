---
title: What is Seriema
description: "The pieces and how they fit."
sidebar:
  order: 1
---

Seriema is an open source on-call platform, an alternative to Opsgenie and GoAlert. It runs as one program with a
Postgres database and is configured in the web interface, in English, Portuguese or Spanish.

![Overview with alert numbers, who is on call and the setup checklist](../../../../assets/screens/en/overview.png)

## How the pieces fit

| Piece | What it is |
|---|---|
| **Person** | Someone who can sign in and be notified |
| **Team** | A group of people, with its managers |
| **Schedule** | Who is on call and when, made of rotating layers |
| **Escalation policy** | The steps of who to call, and how long to wait |
| **Service** | Something that raises alerts, owned by a team |
| **Alert** | A problem that needs someone, until acknowledged or closed |

An alert arrives at a **service**. The service's **policy** calls, step by step, whoever is on call in a
**schedule**, specific people or a channel. Each **person** is reached through the contacts and rules they chose.

## Roles

- **Administrator:** manages people, teams, services, providers and settings.
- **Team manager:** manages the members, schedules and policies of their team.
- **Member:** sees schedules and alerts, acts on the alerts of their team or that called them.

## What it does not do yet

There are no push notifications and no alert intake by e-mail. The project has not had an independent security review.
