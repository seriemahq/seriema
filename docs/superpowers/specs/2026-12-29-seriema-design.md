# Seriema: especificação de desenho

Data: 2026-12-29
Status: aguardando revisão

## 1. Objetivo

Plataforma open source (Apache-2.0) de plantão que substitui o Opsgenie e o GoAlert.
Times, pessoas, escalas, políticas e serviços são configurados pela interface.

Critérios de sucesso:

- Instalar com `docker compose up`, tendo o Postgres como única dependência.
- Um alerta do Alertmanager chega a quem está de plantão e escalona até alguém reconhecer.
- Reiniciar a aplicação não perde notificação nem passo de escalonamento.
- Interface, mensagens e documentação em pt-BR, inglês e espanhol.

## 2. Fora do escopo da primeira versão

Ligação, SMS e push; Google Chat, Teams e Discord; importadores do Opsgenie e do GoAlert;
várias organizações na mesma instalação; aplicativo móvel; alerta criado por e-mail recebido;
integração com CloudWatch, Datadog e Zabbix (podem usar o webhook genérico).

## 3. Arquitetura

Monólito modular: um binário Go serve a API REST, a interface e os workers.
Várias réplicas podem rodar contra o mesmo Postgres.

| Módulo | Responsabilidade | Depende de |
|---|---|---|
| `auth` | Login local, OIDC, sessões, papéis | `directory` |
| `directory` | Pessoas, times, contatos, regras de notificação | - |
| `schedule` | Escalas e cálculo de quem está de plantão (puro, sem I/O) | - |
| `catalog` | Serviços, integrações, roteamento, manutenção | `directory` |
| `alert` | Ciclo de vida, deduplicação, linha do tempo | `catalog` |
| `escalation` | Executa as políticas | `alert`, `schedule`, `directory` |
| `notify` | Fila de envio e canais (e-mail, Slack, Telegram) | `directory` |
| `ingest` | Webhook genérico, Alertmanager, Grafana | `alert` |
| `heartbeat` | Detecta sinais que pararam | `alert` |
| `report` | MTTA, MTTR, volume, carga | `alert` |
| `i18n` | Traduções das mensagens do servidor | - |

Stack: Go 1.26 (toolchain fixada no `go.mod`), React com TypeScript (yarn), Postgres.
Módulo Go: `github.com/seriemahq/seriema` (a organização no GitHub ainda precisa ser criada).

## 4. Domínio

- **Usuário:** nome, e-mail, idioma, fuso, papel (admin ou membro), contatos e regras de notificação (canal e atraso).
- **Time:** membros e gestores (gestor é um papel dentro do time). É dono de escalas, políticas e serviços.
- **Escala:** fuso e camadas. Cada camada tem participantes em ordem, início, rodízio (diário, semanal ou a cada N horas) e restrições de horário.
- **Override:** substitui, adiciona ou remove uma pessoa em um intervalo.
- **Política de escalonamento:** passos ordenados (alvos, espera em minutos) e número de repetições.
- **Serviço:** política, integrações, regras de roteamento, janelas de manutenção e heartbeats.
- **Alerta:** serviço, chave de deduplicação, título, detalhes, prioridade (P1 a P5), estado (aberto, reconhecido, fechado), contador e linha do tempo.

Permissões: admin faz tudo; gestor administra o próprio time; membro consulta, cria overrides no próprio time e reconhece ou fecha alertas.

## 5. Comportamento

### 5.1 Quem está de plantão

Função pura de (escala, overrides, instante). Camadas simultâneas somam pessoas.
O rodízio segue o relógio local do fuso da escala, inclusive na troca de horário de verão.
Overrides são aplicados por último.

### 5.2 Ciclo do alerta

1. A integração autentica a chave e normaliza o conteúdo.
2. Se há alerta não fechado com a mesma chave no serviço, incrementa o contador.
3. Regras de roteamento, avaliadas em ordem (a primeira que casar vence), definem prioridade e política.
4. Em janela de manutenção, o alerta é registrado como suprimido e não notifica.
5. A política inicia no passo 1. Sem reconhecimento dentro da espera, avança. Ao fim, repete o número de vezes configurado.
6. Reconhecer ou fechar cancela os passos e envios pendentes. A origem avisar que resolveu fecha o alerta.

Se um passo não resolve para ninguém (escala vazia), o alerta avança na hora e o fato fica na linha do tempo.
Se a política se esgota sem reconhecimento, o alerta continua aberto, marcado como esgotado.

### 5.3 Heartbeat

Cada heartbeat tem URL própria e intervalo. Sem sinal no prazo, abre um alerta; o sinal seguinte o fecha.

### 5.4 Confiabilidade

- Alerta, linha do tempo e próximos trabalhos são gravados na mesma transação.
- Workers consomem com `SELECT ... FOR UPDATE SKIP LOCKED`.
- Envio falho tem retentativa com recuo exponencial; a falha definitiva aparece no alerta.
- A entrega é "ao menos uma vez": uma queda no meio do envio pode duplicar uma mensagem.
- Endpoint de saúde, métricas Prometheus e ping periódico opcional para um monitor externo.

## 6. Canais

Todos implementam a mesma interface (`Send` e retorno de ações), para permitir Twilio e push depois.

- **E-mail:** SMTP, com links para reconhecer e fechar.
- **Slack:** botões de reconhecer e fechar, mensagem atualizada conforme o estado, comando para ver quem está de plantão. Suporta Socket Mode, sem URL pública.
- **Telegram:** botões de ação, com long polling.

Sem ligação, SMS ou push, um alerta de madrugada pode não acordar ninguém. Essa limitação deve constar no README.

## 7. Segurança

- Senhas com argon2id; sessão em cookie `HttpOnly`, `Secure` e `SameSite`, com proteção CSRF.
- OIDC opcional.
- Chaves de integração guardadas apenas como hash e revogáveis.
- Tokens de canais e OIDC cifrados com AES-GCM; a chave vem de variável de ambiente.
- Limite de requisições no login e na ingestão.
- Links de ação em e-mail são assinados, expiram e exigem confirmação na tela.
- Registro de auditoria das mudanças de configuração.

## 8. Idiomas

- Interface: `i18next`, um arquivo por idioma (`en`, `pt-BR`, `es`).
- Mensagens do servidor: catálogos embutidos no binário, no idioma do destinatário. Canal compartilhado usa o padrão da organização.
- A API devolve códigos de erro; a interface traduz.
- Datas e números com `Intl`; fuso é configuração separada do idioma.
- Novo idioma: copiar os arquivos em inglês, traduzir e abrir PR. O seletor descobre os idiomas sozinho.
- O CI falha se faltar chave na interface ou nas mensagens e avisa sobre página de documentação sem tradução.
- Documentação em Astro Starlight, com o inglês como fonte, e um README por idioma.
- Código, comentários e commits em inglês.

## 9. Testes

- `schedule`: testes em tabela, cobrindo fusos, horário de verão, restrições e overrides.
- Escalonamento e fila: integração com Postgres real, com relógio controlado.
- Canais: servidores falsos de SMTP, Slack e Telegram.
- Interface: Playwright nos fluxos principais.

## 10. Entregas

As entregas 5 e 6, e o que o §2 deixa de fora (ligação, SMS e e-mail recebido), foram revistos em
[Paridade com o GoAlert](2026-12-29-seriema-paridade-goalert.md).

Cada entrega tem plano próprio e só fica pronta com testes e documentação nos três idiomas.

1. Base: repositório, CI, i18n, login local, pessoas, times e casca da interface.
2. Escalas, overrides, calendário e export iCal.
3. Serviços, integrações, alertas, escalonamento e e-mail.
4. Slack e Telegram.
5. Roteamento, manutenção e heartbeat.
6. Relatórios, OIDC e primeira release.
