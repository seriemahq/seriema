# Acesso e administração

## Entrar com outro serviço

Em Configurações, Acesso, ligue **OpenID Connect** (Okta, Keycloak, Google, Microsoft e outros) ou **GitHub**.

1. Defina o endereço público em Configurações, Geral.
2. No provedor, crie um aplicativo e cadastre o endereço de retorno mostrado na tela.
3. Cole o client ID e o secret e salve. É preciso ter a `SERIEMA_SECRET_KEY`.

As pessoas são reconhecidas pelo e-mail verificado no provedor. Contas novas só são criadas se você ligar essa opção;
no GitHub ela também exige uma lista de usuários ou organizações.

Com um provedor ligado, dá para desligar o login com senha. Para religar pelo servidor:

```bash
docker compose exec seriema /seriema password-login on
```

## Linha de comando

```bash
docker compose exec -it seriema /seriema add-user --name "Ana Souza" --email ana@example.com --admin
```

```bash
docker compose exec -it seriema /seriema set-password --email ana@example.com
```

A senha é lida da entrada padrão e aparece enquanto você digita.

## Sessões, mensagens e relatórios

Cada pessoa vê e encerra as próprias sessões no perfil. Administradores veem cada mensagem enviada, e por que uma
falhou, em Configurações, Mensagens. A visão geral mostra o tempo até reconhecer, o tempo até fechar e os
escalonamentos, e exporta os alertas em CSV.
