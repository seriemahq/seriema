---
title: Políticas de escalonamento
description: "Quem é chamado, e quando."
sidebar:
  order: 3
---

## Criar uma política

Abra o time e vá em **Políticas → Nova política**. Uma política é uma lista de passos. Cada passo diz quem chamar e
quantos minutos esperar até o próximo. Ela pode recomeçar até 9 vezes.

![Políticas de um time](../../../../assets/screens/pt-br/policies.png)

Um passo pode chamar:

- quem está de plantão em uma **escala**, ou em um rodízio dela;
- uma **pessoa**;
- um **canal** (Slack, Telegram, Discord, Rocket.Chat, Teams ou webhook).

Depois escolha a política de cada serviço em **Configurações → Integrações**. Um serviço sem política avisa, uma
vez, quem está de plantão em todas as escalas do time. Um time sem escala então não é avisado.

## Reconhecer, fechar, escalar

Reconhecer ou fechar para o escalonamento e cancela o que ainda não foi enviado. **Escalar agora** antecipa o
próximo passo.
