---
title: Escalas
description: "Rodízios, trocas, calendários e avisos."
sidebar:
  order: 2
---

A escala diz quem está de plantão e quando. Crie em **Times → seu time → Escalas**.

![Visão semanal com rodízio diário](../../../../assets/screens/pt-br/schedule.png)

## Camadas e rodízios

Uma **camada** faz o rodízio das pessoas em ordem: a cada N horas, diário, semanal ou mensal. As camadas se somam,
então duas camadas são duas pessoas de plantão. **Janelas de horário** limitam a camada a dias e horas. As trocas
seguem o fuso da escala, incluindo horário de verão.

## Trocas e escalas temporárias

Uma **troca** deixa alguém cobrir, entrar ou sair por um período. Uma **escala temporária** substitui os rodízios em
um período por turnos explícitos, para um feriado ou evento.

## Quem está de plantão

A tela **Plantão** mostra todas as escalas: filtre por time ou nome, oculte, recolha e reordene.

![A tela de plantão](../../../../assets/screens/pt-br/on-call.png)

## Calendário

**Assinar**, em uma escala, gera um endereço para o Google Agenda, Outlook ou qualquer app que leia iCal, com
lembrete e, se quiser, os turnos de todos. O perfil também tem um link só com os seus turnos. Quem tiver o link
consegue ler; revogue quando quiser.

## Avisos de plantão

A aba **Avisos** anuncia quem está de plantão a cada troca ou em um horário fixo, e pode manter um grupo de usuários
do Slack igual a quem está de plantão. O bot do Slack precisa do escopo `usergroups:write`.

![Aba de avisos de uma escala](../../../../assets/screens/pt-br/notices.png)
