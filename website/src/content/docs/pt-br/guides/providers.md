---
title: Providers
description: "Os canais por onde as mensagens saem."
sidebar:
  order: 6
---

Administradores configuram em **Configurações → Providers** e conferem cada um com **Enviar teste**. Os segredos são
guardados cifrados com a `SERIEMA_SECRET_KEY`.

![Cards dos providers](../../../../assets/screens/pt-br/providers.png)

| Provider | O que é preciso |
|---|---|
| SMTP | Servidor, porta, criptografia, remetente e, se exigido, usuário e senha |
| Resend | Chave de API e remetente de um domínio verificado |
| Slack | Token de bot com `chat:write`; convide o bot para o canal |
| Telegram | Token do bot (@BotFather) e o ID do chat |
| Discord | URL do webhook do canal |
| Rocket.Chat | URL de uma integração de webhook de entrada |
| Teams | URL do workflow "Quando uma solicitação de webhook do Teams é recebida" |
| Webhook | Endereço e chave de assinatura; as chamadas levam `X-Seriema-Signature: sha256=<HMAC do corpo>` |
| Twilio | Account SID, Auth Token e um número. Ele cobra por SMS e ligação |

Para os botões do Slack, ligue Socket Mode e Interactivity e crie um token de app com `connections:write`. Para
responder por SMS, aponte o webhook de mensagem recebida do número para `https://seu-endereco/api/twilio/sms`.
