# Seriema: configurações, chaves de API e alertas (etapa 1)

Data: 2026-12-29
Status: aguardando revisão
Complementa [a especificação geral](2026-12-29-seriema-design.md). Onde as duas divergem, vale esta.

## 1. Objetivo

Um administrador configura os providers e cria chaves de API. O Alertmanager e o Grafana
passam a entregar alertas ao Seriema, que os mostra na tela.

Pronto quando:

- Cada um dos quatro primeiros providers envia uma mensagem de teste pela tela.
- Um alerta do Alertmanager ou do Grafana aparece no Seriema em segundos, sem duplicar, e fecha quando a origem resolve.
- Uma pessoa do time reconhece e fecha o alerta pela tela.

**Nesta etapa ninguém é avisado automaticamente.** Escalonamento e envio dos alertas são a etapa 2.

## 2. Escopo

| Entra | Fica para depois |
|---|---|
| Tela de Configurações (Geral, Providers, Integrações) | Autenticação OIDC, aba de auditoria |
| Providers Slack, Telegram, SMTP, Resend, Discord, Rocket.Chat, Teams e Webhook, com teste | Twilio, WhatsApp |
| Serviços e chaves de API | Escalonamento e notificação |
| Entrada Alertmanager, Grafana e genérica | Roteamento, manutenção, heartbeat |
| Lista e detalhe de alertas; reconhecer e fechar | Alerta manual, alerta por e-mail |

A especificação geral deixava Twilio, Teams e Discord fora da primeira versão. Teams e Discord já
entraram nesta etapa; Twilio e WhatsApp ficam para a etapa 3.

## 3. Telas

Menu lateral ganha **Alertas** (todos) e **Configurações** (só administradores).

### 3.1 Configurações > Geral
Nome da organização, URL pública, idioma padrão e fuso padrão.
`SERIEMA_DEFAULT_LANGUAGE` vira o valor inicial; o que for salvo na tela prevalece.

### 3.2 Configurações > Providers
Um cartão por provider, com estado (não configurado, ligado, desligado), data do último teste
e último erro. Há uma configuração por tipo.

| Provider | Campos | Segredo | Destino do teste |
|---|---|---|---|
| Slack | nenhum | bot token | canal |
| Telegram | nenhum | token do bot | chat ID |
| SMTP | servidor, porta, TLS, usuário, remetente | senha | e-mail |
| Resend | remetente | chave de API | e-mail |
| Discord, Rocket.Chat, Teams | nenhum | URL do webhook de entrada | a própria URL |
| Webhook | URL | chave de assinatura | a própria URL |

- Segredo nunca volta para o navegador: o campo mostra "configurado". Vazio mantém o atual.
- Mudar o destino (servidor SMTP ou URL do webhook) obriga a digitar o segredo de novo, para ele não ser enviado a outro endereço.
- Os botões de reconhecer no Slack e no Telegram, e o token que o Socket Mode exige, vêm na etapa 2.

### 3.3 Configurações > Integrações
Lista os serviços e as chaves de cada um.

- **Serviço:** nome, descrição e time dono. É o que o alerta afeta (por exemplo, `api-pagamentos`).
- **Chave de API:** nome, serviço, tipo (Alertmanager, Grafana ou genérica), último uso e revogar.
- Ao criar, a chave aparece uma única vez, com o trecho de configuração pronto para copiar.

A chave pertence a um **serviço**, e o serviço a um time. É o modelo da especificação geral e do
GoAlert: na etapa 2, a política de escalonamento é ligada ao serviço, e um time pode ter vários.

### 3.4 Alertas
Lista com filtro por estado e serviço: prioridade, título, serviço, contador e há quanto tempo.
O detalhe mostra rótulos, anotações, link para a origem e a linha do tempo.
Todos veem. Reconhecer e fechar: membros do time dono e administradores.

## 4. Entrada de alertas

`POST /api/ingest/{alertmanager|grafana|generic}`, com `Authorization: Bearer <chave>`.
A chave nunca vai na URL, para não aparecer em logs.

Exemplo para o Alertmanager:

```yaml
receivers:
  - name: seriema
    webhook_configs:
      - url: https://seriema.exemplo.com/api/ingest/alertmanager
        send_resolved: true
        http_config:
          authorization:
            credentials: srm_...
```

No Grafana: contact point do tipo Webhook, com o esquema `Bearer` e a chave em Authorization Header.

Formato genérico:

```json
{ "status": "firing", "dedupKey": "disco-db01", "title": "Disco cheio",
  "details": "95% em /var", "priority": 2, "labels": { "host": "db01" } }
```

Regras:

- Cada item de `alerts[]` vira um alerta. A chave de deduplicação é o `fingerprint` (no genérico, `dedupKey`).
- Título: anotação `summary`; sem ela, o rótulo `alertname`.
- Prioridade pelo rótulo `severity`: `critical` P1, `error` P2, `warning` P3, `info` P4; sem rótulo, P3.
- Se há alerta não fechado com a mesma chave no serviço, soma no contador e atualiza os detalhes.
- `resolved` fecha o alerta. Sem alerta aberto, é ignorado.
- Cada requisição é uma transação.

| Situação | Resposta |
|---|---|
| Aceito | 202 |
| Chave inválida ou revogada | 401 |
| Conteúdo inválido | 400 |
| Corpo acima de 1 MB | 413 |
| Excesso de requisições da mesma chave | 429 |

## 5. Dados (migração 0003)

| Tabela | Conteúdo |
|---|---|
| `settings` | uma linha com os dados gerais |
| `providers` | tipo (único), ligado, configuração, segredos cifrados, último teste e erro |
| `services` | time, nome, descrição |
| `api_keys` | serviço, nome, tipo, hash, últimos 4 caracteres, último uso, revogada em |
| `alerts` | serviço, chave, título, detalhes, rótulos, prioridade, estado, contador, datas |
| `alert_events` | linha do tempo |

IDs em UUIDv7. Um índice único em (serviço, chave) para alertas não fechados impede duplicatas
mesmo com várias réplicas. Excluir um serviço é bloqueado se houver alerta aberto.

## 6. Código

| Pacote | Faz |
|---|---|
| `settings` | dados gerais, providers, cifragem |
| `notify` | interface de envio e os quatro providers |
| `catalog` | serviços e chaves |
| `alert` | ciclo de vida e linha do tempo |
| `ingest` | converte cada formato para o alerta interno (funções puras) |

## 7. Segurança

- Segredos cifrados com AES-256-GCM. A chave vem de `SERIEMA_SECRET_KEY` (32 bytes em base64).
  Sem ela o Seriema sobe, mas a aba Providers avisa e não deixa salvar. Se a chave for perdida,
  os segredos precisam ser digitados de novo.
- Chaves de API com 32 bytes aleatórios; o banco guarda só o hash.
- Envio para webhook e SMTP: prazo de 10 s, sem seguir redirecionamento, bloqueando endereços
  de link-local (metadados de nuvem). Redes privadas são permitidas, porque a instalação é própria.
- Mensagens de erro são limpas de tokens antes de gravar (o do Telegram faz parte da URL).
- Mudanças de configuração, chaves e ações em alertas vão para a auditoria.

## 8. Testes

- `ingest`: exemplos reais de Alertmanager e Grafana, em tabela.
- `alert`: Postgres real; deduplicação concorrente e resolução.
- `notify`: servidores falsos de Slack, Telegram, SMTP e Webhook.
- API: permissões, segredo que não volta e chave revogada.
- Navegador: configurar provider, criar chave, enviar um alerta e reconhecê-lo.

Textos em pt-BR, inglês e espanhol, com documentação de cada integração.

## 9. Depois desta etapa

2. Políticas de escalonamento, regras de notificação por pessoa e envio pelos quatro providers.
3. Twilio (SMS e ligação) e WhatsApp.

A comparação completa com o GoAlert continua pendente e deve ser feita antes de fechar a etapa 2.
