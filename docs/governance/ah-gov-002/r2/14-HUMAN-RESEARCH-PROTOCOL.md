# 14 — Protocolo de Pesquisa Humana e Usabilidade (G7, Frente N)

**Estado: NÃO EXECUTADO.** Nenhuma pessoa foi contatada. Este documento é o
protocolo pronto para autorização do proprietário. Personas abaixo são
**hipóteses**, não entrevistas.

## 1. Objetivo

Entender como pequenos estabelecimentos operam a agenda hoje e se o fluxo
proposto (público + administração) reduz erro de reserva, retrabalho e
dependência de ferramentas genéricas.

## 2. Participantes (8–12)

Duas faixas, mínimo 4 em cada:

- **Perfil A**: responsável por estabelecimento ou recepção que cria, move e cancela reservas.
- **Perfil B**: pessoa que reserva serviços com frequência (cliente final).

Critérios de inclusão: usa agenda digital ou papel regularmente; disponibilidade
de 30–45 min; consentimento. Critérios de exclusão: envolvimento no projeto;
dados reais de clientes trazidos para a sessão.

Recrutamento somente após autorização explícita. Nenhum contato foi feito.

## 3. Consentimento (texto-base)

> Esta é uma pesquisa de usabilidade do projeto Entretempo. Vou pedir que você
> realize tarefas em um protótipo com dados fictícios e que pense em voz alta.
> Não há resposta certa ou errada e não estamos avaliando você. A sessão dura
> cerca de 40 minutos e será registrada em notas anonimizadas. Você pode parar
> a qualquer momento, sem precisar justificar. Nenhum dado real de cliente deve
> ser compartilhado. Ao continuar, você concorda com este registro.
>
> [ ] concordo com notas anonimizadas  [ ] concordo com gravação de áudio (opcional)

## 4. Preparação

- Protótipo em `preview/public.html` e `preview/admin.html` com dados sintéticos.
- Um facilitador e um observador.
- Ficha de observação anonimizada (`P01`, `P02`…).
- Nenhum e-mail, telefone ou nome real no material.

## 5. Roteiro (40 min)

### Abertura (5 min)
1. "Conte como você organiza seus horários hoje."
2. "Qual foi a última vez que uma reserva deu errado? O que aconteceu?"

### Tarefas no público (Perfil B, 12 min)
- T1: escolher um serviço e um horário em um dia.
- T2: confirmar a reserva e localizar o código de gestão.
- T3: cancelar a reserva.
- T4: reagendar para outro horário.
- T5 (cenário forçado): o horário escolhido acabou de ser tomado; o que você espera que aconteça?

Observações a registrar: compreende duração e fuso? Confia no resumo? Percebe
que disponibilidade não é garantia? Onde hesita?

### Tarefas no admin (Perfil A, 15 min)
- A1: encontrar a reserva das 09:00 de amanhã e abrir os detalhes.
- A2: criar um bloqueio de horário e explicar o que espera que aconteça com reservas existentes.
- A3: resolver o conflito de 16:00 (reagendar ou manter) e dizer por quê.
- A4: encontrar um serviço e sua duração/buffers.
- A5: usar apenas teclado em A1 e A3.

Observações: densidade é demais ou de menos? Entende estado terminal? Confunde
bloqueio com reserva? Que informação falta na linha antes de abrir o detalhe?

### Encerramento (8 min)
- "O que você faria diferente?"
- "Você usaria isso no seu dia? O que precisaria ter?"
- SUS curto (10 itens) ou escala de confiança 1–5 por tarefa.

## 6. Métricas por tarefa

| Métrica | Definição |
|---|---|
| Sucesso | tarefa concluída sem interferência |
| Sucesso assistido | concluída após dica |
| Falha | não concluiu |
| Tempo | até conclusão ou abandono |
| Erro crítico | reserva incompatível, perda de reserva, cancelamento errado |
| Hesitação | pausa > 5 s registrada pelo facilitador |
| Confiança | 1–5 após cada tarefa |
| SUS | 0–100 (opcional) |

Critério de usabilidade da rodada: ≥ 80% de sucesso sem assistência em T1–T4 e
A1–A4; **zero erro crítico**; nenhum participante deve achar que um horário
exibido está garantido.

## 7. Observação e viés

- Facilitador não corrige; no máximo pergunta "o que você esperava que acontecesse?".
- Pensar em voz alta, sem resposta certa.
- Registrar divergência entre fala e ação.
- Não prometer funcionalidade.
- Anonimizar; não gravar tela com dados reais.

## 8. Template de ficha anonimizada

```
Participante: P__            Perfil: A / B
Data: ____/____/____         Duração: ____ min
Experiência atual: ( ) papel ( ) planilha ( ) app ( ) outro: ______
Tarefa | Sucesso/Assistido/Falha | Tempo | Erros | Hesitações | Confiança
T1     |                          |       |       |            |
...
Observações:
- citação anonimizada:
- barreira principal:
- sugestão espontânea:
- follow-up necessário:
```
As fichas preenchidas ficam fora do repositório público e nunca contêm dados reais de clientes.

## 9. Saída esperada

- 8–12 fichas.
- Lista priorizada de barreiras (frequência × severidade).
- Decisão: manter, simplificar ou mudar o fluxo.
- Nenhum resultado é inventado se a pesquisa não ocorrer: permanece **PENDENTE**.
