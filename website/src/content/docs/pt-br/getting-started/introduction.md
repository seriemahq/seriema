---
title: O que é o Seriema
description: "As peças e como se encaixam."
sidebar:
  order: 1
---

O Seriema é uma plataforma de plantão open source, alternativa ao Opsgenie e ao GoAlert. Ele roda como um único
programa com um banco Postgres e é configurado pela interface web, em português, inglês ou espanhol.

![Visão geral com números de alertas, quem está de plantão e o que falta configurar](../../../../assets/screens/pt-br/overview.png)

## Como as peças se encaixam

| Peça | O que é |
|---|---|
| **Pessoa** | Quem pode entrar e ser avisado |
| **Time** | Um grupo de pessoas, com seus gerentes |
| **Escala** | Quem está de plantão e quando, feita de camadas em rodízio |
| **Política de escalonamento** | Os passos de quem chamar e quanto esperar |
| **Serviço** | Algo que gera alertas, de um time |
| **Alerta** | Um problema que precisa de alguém, até ser reconhecido ou fechado |

Um alerta chega a um **serviço**. A **política** do serviço chama, passo a passo, quem está de plantão em uma
**escala**, pessoas específicas ou um canal. Cada **pessoa** é alcançada pelos contatos e regras que escolheu.

## Papéis

- **Administrador:** gerencia pessoas, times, serviços, providers e configurações.
- **Gerente de time:** gerencia os membros, escalas e políticas do próprio time.
- **Membro:** vê escalas e alertas e age nos alertas do seu time ou que o chamaram.

## O que ele ainda não faz

Não há notificação push nem recebimento de alerta por e-mail. O projeto não passou por uma revisão de segurança
independente.
