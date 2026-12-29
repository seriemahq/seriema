# Paridade com o GoAlert

Data: 2026-12-29
Status: aguardando revisão

O Seriema precisa ter pelo menos as features do GoAlert. Este documento compara os dois e define as
próximas entregas. Ele substitui as entregas 5 e 6 do desenho original.

## Fontes

Lidas em 2026-12-29, no ramo `master` de `github.com/target/goalert` e em `goalert.me/docs`:
`README`, documentação de serviços, políticas, escalas, rotações, perfil, calendário e origens de
alerta, `config/config.go`, `graphql2/schema.graphql`, `docs/getting-started.md` e
`docs/universal-integration-keys.md`.

Não confirmado: a lista de operações da API GraphQL, os detalhes das integrações Sensu e Site24x7 e
quanto das chaves universais já está disponível (o documento lido é de desenho).

## Comparação

Situação: **Tem**, **Parcial** ou **Falta**.

### Avisos e canais

| Feature do GoAlert | Seriema | Situação | Entrega |
|---|---|---|---|
| Regras de aviso por pessoa, com atraso | igual | Tem | |
| Verificação de contato por código | igual | Tem | |
| E-mail | SMTP e Resend | Tem | |
| Slack em canal e mensagem direta | igual | Tem | |
| Botões no Slack | reconhecer e fechar; também no Telegram | Tem | |
| Aviso quando outra pessoa muda o alerta | opcional no Perfil | Tem | |
| Agrupamento de muitos alertas | acima de 5 por destino | Tem | |
| SMS, com resposta para reconhecer | | Falta | 5 |
| Ligação, com tecla para reconhecer | | Falta | 5 |
| Parar avisos respondendo STOP | | Falta | 5 |
| Webhook como contato da pessoa | webhook só como canal fixo | Parcial | 9 |
| Grupo de usuários do Slack atualizado pelo plantão | | Falta | 7 |
| Aviso de quem está de plantão (horário fixo ou a cada troca) | | Falta | 7 |

### Alertas e serviços

| Feature do GoAlert | Seriema | Situação | Entrega |
|---|---|---|---|
| Alertmanager, Grafana e API genérica | igual | Tem | |
| Várias chaves por serviço | igual | Tem | |
| Alerta manual | um serviço por vez | Parcial | 6 |
| Reconhecer e fechar em massa | | Falta | 6 |
| Modo manutenção (1, 2 ou 4 horas) | | Falta | 6 |
| Heartbeat (alerta quando o sinal para) | | Falta | 6 |
| Fechar automático e limpar alertas antigos | | Falta | 6 |
| Motivo de ruído no alerta | | Falta | 6 |
| Alerta por e-mail recebido | | Falta | 9 |
| Site24x7 e Sensu | pelo webhook genérico | Parcial | 9 |
| Chaves universais (regras sobre qualquer JSON, sinais) | | Falta | 9 |
| Labels, inclusive obrigatórias em serviço | só labels de alerta | Falta | 8 |
| Avisos de configuração incompleta no serviço | Visão geral e aviso de política | Parcial | 8 |

### Escalas e políticas

| Feature do GoAlert | Seriema | Situação | Entrega |
|---|---|---|---|
| Passos com espera, repetição e reordenação | igual | Tem | |
| Alvos: pessoa, escala, canal | igual | Tem | |
| Rotação como alvo direto do passo | rotação é uma camada da escala | Parcial | 7 |
| Rotação por hora, dia e semana | igual | Tem | |
| Rotação mensal | | Falta | 7 |
| Restrição por dia da semana e horário | igual | Tem | |
| Overrides: trocar, remover, adicionar | igual | Tem | |
| Escala temporária | | Falta | 7 |
| Calendário iCal | um link por pessoa | Parcial | 7 |
| iCal por escala, com lembretes e escala completa | | Falta | 7 |

### Organização, acesso e operação

| Feature do GoAlert | Seriema | Situação | Entrega |
|---|---|---|---|
| Perfis de administrador e usuário | mais gestor de time | Tem | |
| Login local | igual | Tem | |
| Segredos cifrados e várias réplicas | igual | Tem | |
| Favoritos | | Falta | 8 |
| Busca em serviços, políticas, escalas | só em pessoas, plantão e alertas | Parcial | 8 |
| Limites do sistema (por pessoa, serviço, política) | alguns, fixos | Fora, por decisão do usuário: o Seriema não tem limites do sistema |
| OIDC e GitHub | | Falta | 10 |
| Desligar o login local | | Falta | 10 |
| Ver e encerrar sessões | | Falta | 10 |
| Criar o primeiro usuário pela linha de comando | só pela tela | Falta | 10 |
| Log de mensagens enviadas, com busca | só dentro do alerta | Parcial | 10 |
| Métricas de alertas | Visão geral | Parcial | 10 |
| Métricas Prometheus | só `/healthz` | Falta | 6 |

## Proposta: deixar de fora

São detalhes de operação do GoAlert que não mudam o que uma equipe consegue fazer. **Precisa de
aprovação**, porque o pedido é ter pelo menos as mesmas features.

- API GraphQL (o Seriema tem API REST) e API gRPC de sistema.
- Troca de banco sem parada (*switchover*) e regiões.
- Google Analytics, encurtador de links, RCS e consulta de operadora.
- Mailgun: o e-mail recebido será atendido por um servidor SMTP próprio.

## Entregas

Cada entrega tem plano próprio e só fica pronta com testes e documentação nos três idiomas.

| # | Entrega | Por que nesta ordem |
|---|---|---|
| 5 | SMS e ligação (Twilio) | É o que falta para acordar alguém de madrugada |
| 6 | Heartbeat, manutenção, ações em massa, limpeza e métricas | Operação do dia a dia |
| 7 | Escalas temporárias, rotação mensal e como alvo, iCal por escala, aviso de plantão e grupo do Slack | Completa as escalas |
| 8 | Labels, favoritos, busca e avisos de configuração | Organização quando há muitos serviços |
| 9 | E-mail recebido, chaves universais com regras de roteamento, webhook como contato, Site24x7 e Sensu | Mais origens e destinos |
| 10 | OIDC, GitHub, sessões, linha de comando, log de mensagens, relatórios e primeira release | Fecha a versão pública |

Depois da paridade: WhatsApp e janelas de manutenção agendadas.

A entrega 5 precisa de uma URL pública, porque o Twilio chama o Seriema para registrar a resposta, e de
uma conta Twilio para o teste real.
