---
title: Escalonamento e avisos
---

# Escalonamento e avisos

Um alerta avisa quem está de plantão e sobe de nível até alguém reconhecer.

:::warning
Ainda não há ligação nem SMS. Um alerta de madrugada pode não acordar ninguém.
:::

## Antes de começar

A **Visão geral** mostra quem está de plantão e os números de alertas. Quem administra vê ali também o que falta configurar.

1. Em **Configurações > Providers**, ligue pelo menos um provider e envie um teste. Quem não tem regras
   é avisado no e-mail da conta, o que exige SMTP ou Resend.
2. Em **Configurações > Geral**, preencha a **URL pública**. Sem ela, as mensagens vão sem link.

## Criar uma política

Abra o time e vá em **Políticas > Nova política**. Uma política é uma lista de passos. Cada passo diz
quem avisar (uma escala, uma pessoa ou um canal) e quantos minutos esperar até o próximo. A política
pode recomeçar até 9 vezes.

Depois, em **Configurações > Integrações**, escolha a política de cada serviço. Um serviço sem política
avisa, uma vez, quem está de plantão em todas as escalas do time. Se o time não tiver escala, não avisa
ninguém.

## Como cada pessoa é avisada

No **Perfil**, adicione contatos (e-mail, Telegram ou Slack), verifique cada um com o código recebido e
crie regras como "Telegram na hora, e-mail após 5 minutos".

## Reconhecer, fechar, escalar

Use o link da mensagem ou a tela do alerta. Reconhecer ou fechar para o escalonamento e cancela o que
ainda não foi enviado. O link vale por 24 horas, sem login, então não o encaminhe.
**Escalar agora** antecipa o próximo passo. **Novo alerta** abre um manualmente, bom para testar uma
política.

## Botões no Telegram e no Slack

Em **Configurações > Providers**, ligue **Botões de reconhecer e fechar** no Telegram ou no Slack. A
mensagem muda quando o alerta é reconhecido ou fechado. Não precisa de URL pública.

- **Slack:** ligue Socket Mode e Interactivity no app, crie um token de app com `connections:write` e
  cole no mesmo modal.
- **Telegram:** o bot não pode ter webhook nem ser lido por outro sistema.

O botão só funciona para quem cadastrou e verificou aquela conta no **Perfil** e é administrador, do time
do serviço ou foi avisado do alerta. No Telegram, o ID do seu chat privado com o bot é o seu próprio ID.

## Quando um envio falha

Há nova tentativa após 30 segundos, 2, 10 e 30 minutos. A tela do alerta mostra quem foi avisado e o que
falhou. O `/healthz` falha quando há mensagem esperando há mais de 5 minutos.

## SMS e ligação

Ligue o **Twilio** em Configurações, Providers, com o Account SID, o Auth Token e um número. Depois, cada pessoa
cadastra o celular no Perfil, verifica e cria uma regra, por exemplo um SMS na hora e uma ligação cinco minutos depois.

Com a URL pública preenchida em Geral, dá para responder:

- **SMS:** responda com o número que vem na mensagem seguido de `a` para reconhecer ou `c` para fechar. No console
  do Twilio, aponte o webhook de mensagem recebida do número para `https://seu-endereco/api/twilio/sms`.
- **Ligação:** digite `4` para reconhecer, `6` para fechar ou `9` para não receber mais ligações naquele número.
- `STOP` encerra os SMS e `START` volta a enviar.

Sem a URL pública, as mensagens e ligações saem, mas não podem ser respondidas. O Twilio cobra pelas duas.
