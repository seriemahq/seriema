---
title: Schedules
---

A schedule says who is on call and when. Create it in **Teams → your team → Schedules**.

- **Layers** rotate people in order: daily, weekly or every N hours. Layers add up, so two layers mean two people on call.
- **Time windows** limit a layer to some weekdays and hours.
- Handoffs follow the clock of the schedule's time zone, including daylight saving.
- **Overrides** let someone cover, join or leave for a period without changing the schedule.
- Only active team members count: removing someone changes the order for those after them.

The calendar has week, two-week and month views; your choice is remembered in the browser.
- When adding team members you can include them in a rotation: they join at the end of the queue.
- The **On call** page shows every schedule: filter by team or name, hide, collapse and drag to reorder. The layout is kept in your browser.

## Your calendar

In your profile, generate a calendar link and subscribe to it in Google Calendar, Outlook or any app that reads iCal. Anyone with the link can read your shifts; generate a new one or revoke it at any time.

## Temporary schedules

On the Overrides tab, replace the rotations for a period with explicit shifts, for a holiday or an event.

## Monthly rotation and rotation as a step

A layer can hand off monthly, on the day of the month it started. In a schedule with two or more layers, an
escalation step can call one of them alone.

## Calendar subscriptions

Use **Subscribe** on a schedule to get an address for your calendar app, with a reminder and, if you like, everyone's shifts.

## Who is on call, in a channel

The Notices tab of a schedule announces at every change or at a set time, and can keep a Slack user group equal to
whoever is on call. The bot needs the `usergroups:write` scope.
