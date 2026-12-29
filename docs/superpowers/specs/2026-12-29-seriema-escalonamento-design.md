# Seriema: escalonamento e notificações (etapa 2)

Data: 2026-12-29
Status: aguardando revisão
Complementa a [especificação geral](2026-12-29-seriema-design.md) e a
[etapa 1](2026-12-29-seriema-configuracoes-alertas-design.md). Onde divergem, vale esta.

## 1. Objetivo

Um alerta chega a quem está de plantão e sobe de nível até alguém reconhecer.

Pronto quando:

- Um alerta do Alertmanager avisa quem está de plantão em menos de 30 segundos.
- Sem reconhecimento no prazo, o próximo passo é avisado.
- Reconhecer ou fechar cancela tudo o que ainda não foi enviado.
- Reiniciar a aplicação não perde aviso nem passo.
- A linha do tempo do alerta mostra quem foi avisado, por onde e o que falhou.

## 2. Duas entregas

| Entrega | Conteúdo |
|---|---|
| **2a** | Políticas, contatos e regras, fila de envio pelos 8 providers, reconhecer por link, alerta manual |
| **2b** | Botões no Telegram e no Slack, atualização da mensagem conforme o estado |

A 2a já resolve o essencial sem dependência nova e é a primeira a ser planejada. Os botões do Slack
usam Socket Mode, que exige um token a mais no provider e uma biblioteca de WebSocket.

## 3. Política de escalonamento

- Pertence a um **time**. Cada **serviço** usa uma política, e uma política atende vários serviços.
- É uma lista ordenada de **passos**: alvos e minutos de espera (padrão 15, mínimo 1).
- **Repetir:** quantas vezes recomeçar do passo 1 (0 a 9).
- **Alvos** de um passo:

| Alvo | Quem recebe |
|---|---|
| Escala | Quem estiver de plantão no instante do passo |
| Pessoa | Ela, pelas próprias regras |
| Canal | Uma mensagem no canal (provider e destino) |

Para Discord, Rocket.Chat, Teams e Webhook, o canal é o endereço configurado no provider. Há um
por provider; vários canais do mesmo tipo ficam para depois. Slack, Telegram e e-mail pedem o
destino no próprio passo.

Se um passo não resolve para ninguém (escala vazia), o alerta avança na hora e a linha do tempo
registra o motivo. Esgotada a política, o alerta continua aberto e marcado como **esgotado**.
Serviço sem política não avisa ninguém, e a tela diz isso no serviço e no alerta.

## 4. Contatos e regras de cada pessoa

Ficam no **Perfil**. Ninguém edita o contato de outra pessoa.

| Contato | Endereço | Precisa de |
|---|---|---|
| E-mail | endereço | SMTP ou Resend |
| Telegram | ID do chat | Telegram |
| Slack | ID de membro (mensagem direta) | Slack |

- **Verificação:** o Seriema manda um código de 6 dígitos, válido por 10 minutos, com 5 tentativas.
  Só contato verificado recebe alerta. A verificação serve também como teste.
- **Regras:** "avisar em *contato* depois de *N* minutos". Exemplo: Telegram na hora, e-mail após 5.
  As regras deixam de valer quando o alerta é reconhecido ou fechado.
- **Rede de segurança:** quem não tem regra recebe no e-mail da conta, na hora. A tela de Plantão
  marca quem está nessa situação, e o Perfil pede a configuração.
- **Avisos de mudança** (opcional, desligado por padrão): avisar quando outra pessoa reconhecer ou
  fechar um alerta para o qual fui avisado.

Se houver SMTP e Resend ligados, o administrador escolhe em **Geral** qual envia os e-mails.

## 5. Ciclo do alerta

1. O alerta é aberto. Na mesma transação, o passo 1 é agendado para já.
2. Executar um passo resolve os alvos, cria os envios conforme as regras e agenda o passo seguinte.
3. **Reconhecer** para o escalonamento e cancela os envios pendentes.
4. **Fechar** (na tela ou pela origem) faz o mesmo.
5. **Escalar agora**, na tela do alerta, antecipa o próximo passo.

Repetições do mesmo alerta só aumentam o contador: não avisam de novo nem reiniciam a política.

**Alerta manual:** qualquer pessoa abre um alerta para um serviço, com título, detalhes e
prioridade. Serve para pedir ajuda e para testar a política.

A prioridade não muda o escalonamento nesta etapa. Regras por prioridade vêm com o roteamento.

## 6. Envio

- Cada mensagem é uma linha na fila, com horário, destino, tentativas e último erro.
- Os workers consomem com `FOR UPDATE SKIP LOCKED`; várias réplicas não enviam a mesma linha juntas.
- Falha: nova tentativa em 30 s, 2 min, 10 min e 30 min. Depois vira falha definitiva, visível no alerta.
- Provider desligado ou não configurado: falha na hora, sem tentativas.
- **Contenção de enxurrada:** com mais de 5 mensagens pendentes para o mesmo destino, vai uma só,
  com a contagem e o link para a lista.
- A entrega é "ao menos uma vez": uma queda no meio do envio pode duplicar uma mensagem.

A mensagem leva prioridade, título, serviço, time e o link do alerta, no idioma do destinatário.
Canais compartilhados usam o idioma padrão. Detalhes e rótulos não vão no texto, porque podem
conter dados sensíveis.

## 7. Reconhecer pela mensagem

- **Link** (2a): assinado, válido por 24 h, um por destinatário. Abre uma página com os botões
  Reconhecer e Fechar. Abrir o link não muda nada, para que pré-visualizadores não reconheçam
  sozinhos. Exige a **URL pública** em Geral; sem ela, a mensagem vai sem link.
- Links em **canais compartilhados** não agem sem login.
- **Botões** (2b): Telegram por long polling e Slack por Socket Mode, ambos sem URL pública.

## 8. Telas

- **Time > Políticas:** criar e ordenar passos (mesmo arrastar e soltar do rodízio). Administradores
  e gestores do time editam.
- **Configurações > Integrações:** escolher a política de cada serviço.
- **Perfil:** contatos, verificação e regras.
- **Alerta:** quem está no passo atual, próximo escalonamento, "Escalar agora" e os envios na
  linha do tempo.
- **Alertas:** botão "Novo alerta".

## 9. Dados e código

| Tabela | Conteúdo |
|---|---|
| `escalation_policies` | time, nome, repetições, passos |
| `services` | ganha `policy_id` |
| `contact_methods` | pessoa, tipo, endereço, verificado em, código (hash) |
| `notification_rules` | pessoa, contato, minutos |
| `alerts` | ganha passo, repetição, próximo escalonamento, esgotado |
| `notifications` | fila de envio |

Pacotes: `escalation` (regras puras e execução), `outbox` (fila e tentativas), `contact`
(contatos, verificação e regras). `notify` continua só enviando.

Excluir política usada por um serviço é bloqueado.

## 10. Segurança e operação

- Os links são assinados com uma chave derivada de `SERIEMA_SECRET_KEY`; sem ela, não há links.
- Envio de código e uso de link têm limite de requisições.
- `/healthz` falha se a fila tiver envio atrasado há mais de 5 minutos.
- O README passa a avisar: sem ligação e SMS, um alerta de madrugada pode não acordar ninguém.

## 11. Testes

- `escalation`: tabelas com relógio controlado (avanço, repetição, escala vazia, reconhecimento).
- `outbox`: Postgres real, dois workers concorrentes, tentativas e cancelamento.
- Links: expirados, adulterados e abertura sem efeito.
- Navegador: verificar um contato, montar uma política, abrir alerta manual e reconhecer pelo link,
  com um servidor SMTP falso.

## 12. Comparação com o GoAlert

Base: documentação pública em goalert.me, lida em 2026-12-29. A leitura foi parcial (rodízios,
alerta por e-mail e chaves universais não foram lidos).

| Recurso do GoAlert | No Seriema |
|---|---|
| Passos com espera e repetição; pessoas, escalas, canal Slack | 2a |
| Contatos verificados e regras com atraso | 2a |
| Reconhecer e fechar; aviso de mudança de estado | 2a |
| Alerta manual pela tela | 2a |
| Passo apontando para um rodízio avulso | Não há rodízio avulso; usa-se uma escala |
| SMS e ligação (Twilio), com descadastro por resposta | Etapa 3 |
| Modo de manutenção por serviço | Depois (roteamento e manutenção) |
| Heartbeat | Depois |
| Alerta por e-mail recebido | Depois |
| API genérica com `dedup` e fechamento | Etapa 1 |

Não encontrado nas páginas lidas, e por isso ainda a conferir: aviso de troca de plantão e
sincronização de grupo do Slack.
