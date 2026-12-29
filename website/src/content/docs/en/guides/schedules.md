---
title: Schedules
description: "Rotations, overrides, calendars and notices."
sidebar:
  order: 2
---

A schedule says who is on call and when. Create it in **Teams → your team → Schedules**.

![Week view with a daily rotation](../../../../assets/screens/en/schedule.png)

## Layers and rotations

A **layer** rotates people in order: every N hours, daily, weekly or monthly. Layers add up, so two layers mean two
people on call. **Time windows** limit a layer to some weekdays and hours. Handoffs follow the schedule's time zone,
including daylight saving.

## Overrides and temporary schedules

An **override** lets someone cover, join or leave for a period. A **temporary schedule** replaces the rotations for a
period with explicit shifts, for a holiday or an event.

## Who is on call

The **On call** page shows every schedule: filter by team or name, hide, collapse and reorder.

![The on-call screen](../../../../assets/screens/en/on-call.png)

## Calendar

**Subscribe** on a schedule gives an address for Google Calendar, Outlook or any app that reads iCal, with a reminder
and, if you like, everyone's shifts. Your profile also has a link with only your shifts. Anyone holding a link can
read it; revoke it at any time.

## Announcements

The **Notices** tab announces who is on call at every change or at a set time, and can keep a Slack user group equal
to whoever is on call. The Slack bot needs the `usergroups:write` scope.

![Notices tab of a schedule](../../../../assets/screens/en/notices.png)
