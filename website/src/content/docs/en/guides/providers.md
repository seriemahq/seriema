---
title: Providers
description: "The channels messages go through."
sidebar:
  order: 6
---

Administrators configure them in **Settings → Providers** and check each with **Send test**. Secrets are stored
encrypted with `SERIEMA_SECRET_KEY`.

![Cards of the providers](../../../../assets/screens/en/providers.png)

| Provider | What you need |
|---|---|
| SMTP | Server, port, encryption, sender and, if required, user and password |
| Resend | API key and a sender on a verified domain |
| Slack | Bot token with `chat:write`; invite the bot to the channel |
| Telegram | Bot token from @BotFather and the chat ID |
| Discord | Channel webhook URL |
| Rocket.Chat | URL of an incoming webhook integration |
| Teams | URL of the "When a Teams webhook request is received" workflow |
| Webhook | Address and signing key; calls carry `X-Seriema-Signature: sha256=<HMAC of the body>` |
| Twilio | Account SID, Auth Token and a number. It charges for SMS and calls |

For Slack buttons, turn on Socket Mode and Interactivity and create an app-level token with `connections:write`. For
SMS replies, point the number's incoming message webhook to `https://your-address/api/twilio/sms`.
