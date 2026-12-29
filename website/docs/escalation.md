---
title: Escalation and notifications
---

# Escalation and notifications

An alert notifies whoever is on call and climbs a level until someone acknowledges it.

:::warning
There are no phone calls or SMS yet. An alert at night may not wake anyone.
:::

## Before you start

**Overview** shows who is on call and the alert numbers. Administrators also see there what is still to be configured.

1. In **Settings > Providers**, turn on at least one provider and send a test. People without rules are
   notified at their account e-mail, which needs SMTP or Resend.
2. In **Settings > General**, fill in the **public URL**. Without it, messages carry no link.

## Create a policy

Open the team, then **Policies > New policy**. A policy is a list of steps. Each step says who to notify
(a schedule, a person or a channel) and how many minutes to wait before the next one. The policy can
start over up to 9 times.

Then, in **Settings > Integrations**, choose the policy of each service. A service without a policy
notifies, once, whoever is on call in every schedule of its team. If the team has no schedule, it notifies
nobody.

## How each person is notified

In **Profile**, add contacts (e-mail, Telegram or Slack), verify each one with the code you receive and
add rules such as "Telegram at once, e-mail after 5 minutes".

## Acknowledge, close, escalate

Use the link in the message or the alert page. Acknowledging or closing stops the escalation and cancels
what was not sent yet. The link works for 24 hours, without signing in, so do not forward it.
**Escalate now** brings the next step forward. **New alert** opens one by hand, which is a good way to
test a policy.

## Buttons in Telegram and Slack

In **Settings > Providers**, turn on **Acknowledge and close buttons** for Telegram or Slack. The message
changes when the alert is acknowledged or closed. No public URL is needed.

- **Slack:** turn on Socket Mode and Interactivity in your app, create an app-level token with
  `connections:write` and paste it in the same dialog.
- **Telegram:** the bot must not have a webhook or be read by another system.

A button only works for someone who added that account in **Profile** and verified it, and who is an
administrator, a member of the service's team or was notified of the alert. In Telegram, the ID of your
private chat with the bot is your own ID.

## When a message fails

It is retried after 30 seconds, 2, 10 and 30 minutes. The alert page shows who was notified and what
failed. `/healthz` fails when a message has been waiting for more than 5 minutes.

## SMS and phone calls

Turn on **Twilio** under Settings, Providers, with the Account SID, the Auth Token and a number. Each person then adds
a mobile number under Profile, verifies it and creates a rule, for example an SMS right away and a call five minutes later.

With the public URL set under General, people can answer:

- **SMS:** reply with the number in the message followed by `a` to acknowledge or `c` to close. In the Twilio
  console, point the number's incoming message webhook to `https://your-address/api/twilio/sms`.
- **Call:** press `4` to acknowledge, `6` to close or `9` to stop calls to that number.
- `STOP` ends the text messages and `START` brings them back.

Without the public URL, messages and calls still go out, but cannot be answered. Twilio charges for both.
