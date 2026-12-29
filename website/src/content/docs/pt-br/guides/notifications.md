---
title: Como cada pessoa é avisada
description: "Contatos, regras e respostas."
sidebar:
  order: 4
---

Cada pessoa decide como ser alcançada, no **Perfil**.

![Perfil com contatos e regras](../../../../assets/screens/pt-br/profile.png)

1. Adicione um contato: e-mail, Telegram, Slack ou um celular para SMS e ligação (com Twilio).
2. Digite o código recebido para verificar.
3. Crie regras, como "Telegram na hora, ligação depois de 5 minutos".

Sem regras, os alertas vão para o e-mail da conta.

## Links, botões e respostas

- Toda mensagem leva um link que reconhece ou fecha sem login, por 24 horas. Não encaminhe.
- **Botões no Slack e no Telegram:** ligue no provider. Não precisa de endereço público.
- **SMS:** responda com o número que vem na mensagem seguido de `a` (reconhecer) ou `c` (fechar). `STOP` encerra os
  envios e `START` volta.
- **Ligação:** digite `4` para reconhecer, `6` para fechar, `9` para não receber mais ligações naquele número.

O botão só funciona para quem verificou aquela conta e pode agir no alerta.
