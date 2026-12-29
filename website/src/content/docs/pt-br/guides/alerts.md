---
title: Alertas
description: "A lista, a tela do alerta e a limpeza."
sidebar:
  order: 5
---

![Lista de alertas](../../../../assets/screens/pt-br/alerts.png)

Um alerta está **aberto**, **reconhecido** ou **fechado**, com prioridade de P1 a P5. Filtre por situação e aja em
vários de uma vez.

## A tela do alerta

![Tela do alerta com playbook, gráficos e linha do tempo](../../../../assets/screens/pt-br/alert.png)

Ela mostra o que está pendente, o playbook e os gráficos, os detalhes, quem foi avisado e uma linha do tempo onde os
envolvidos podem comentar.

O playbook e o gráfico vêm como anotações do alerta: `runbook_url` e `dashboard_url`. Links de painel e dashboard do
Grafana são lidos sozinhos. Ao abrir um alerta na mão, preencha os dois campos.

## Ruído

Marque um alerta como ruído (talvez ou sim) para ver depois quais regras precisam de ajuste.

## Limpeza automática

Em **Configurações → Geral**, escolha depois de quantos dias os alertas parados são fechados e os fechados são
apagados.
