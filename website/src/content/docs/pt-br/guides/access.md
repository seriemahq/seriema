---
title: Acesso
description: "Login único e sessões."
sidebar:
  order: 9
---

## Entrar com outro serviço

Em **Configurações → Acesso**, ligue **OpenID Connect** (Okta, Keycloak, Google, Microsoft e outros) ou **GitHub**.

![Configurações de acesso](../../../../assets/screens/pt-br/access.png)

1. Defina o endereço público em **Configurações → Geral**.
2. No provedor, crie um aplicativo e cadastre o endereço de retorno mostrado na tela.
3. Cole o client ID e o secret e salve.

As pessoas são reconhecidas pelo e-mail verificado no provedor. Contas novas só são criadas se você ligar essa
opção; no GitHub ela também exige uma lista de usuários ou organizações.

Com um provedor ligado, dá para desligar o login com senha. Para religar pelo servidor:

```bash
docker compose exec seriema /seriema password-login on
```

## Sessões

Cada pessoa vê suas sessões no **Perfil** e encerra as que não reconhecer. Atrás de um proxy reverso, o endereço
mostrado é o do proxy.
