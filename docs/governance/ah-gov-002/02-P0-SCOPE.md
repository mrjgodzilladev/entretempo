# 02 — P0 Scope (G1)

Lista integral recuperada de `phase-zero/25-g7-decision-package.md` e reconciliada com D4. Status refere-se a **M2** (não a M1).

Legenda: **IMPL** implementado e testado · **PARCIAL** mecanismo existe, falta superfície/validação · **PEND** não implementado em M2 · **P1** adiado por decisão.

| ID | Capacidade | Status M2 | Evidência / observação |
|---|---|---|---|
| ORG-1 | Setup da organização | PARCIAL | comando `bootstrap`; sem wizard web |
| ORG-2 | Uma organização por instalação | IMPL | schema suporta N para testes de isolamento; produto opera 1 |
| AUTH-1 | Login, logout, sessão revogável | IMPL | testes de integração |
| AUTH-2 | Papéis admin/profissional/recepção | IMPL | matriz + testes |
| AUTH-3 | Recuperação de senha | IMPL | token hasheado, expiração, uso único, notificador local |
| PRO-1 | CRUD de profissionais | PARCIAL | create/list; update/delete pendentes |
| PRO-2 | Desativar preservando histórico | PARCIAL | campo `active`; endpoint pendente |
| SVC-1 | CRUD de serviços | PARCIAL | create/list; update/delete pendentes |
| SVC-2 | Associação serviço↔profissional | IMPL | endpoint |
| AVL-1 | Regras semanais multi-janela | IMPL | create/list + motor |
| AVL-2 | Pausas | IMPL | múltiplas janelas |
| AVL-3 | Exceções e feriados | PARCIAL | exceções via API; feriado usado pelo motor, CRUD pendente |
| AVL-4 | Antecedência mínima/máxima | IMPL | configuração da organização |
| AVL-5 | Bloqueios administrativos | IMPL | individual e global |
| BKG-1 | Página pública | PARCIAL | console experimental; não é a página final |
| BKG-2 | Criação transacional anti-conflito | IMPL | exclusion constraint + S/X lock |
| BKG-3 | Estados e transições | IMPL | máquina de estados |
| BKG-4 | Cancelamento/reagendamento por token | IMPL | escopo, hash, expiração, revogação |
| BKG-5 | Idempotência | IMPL | testes Go + HTTP |
| BKG-6 | Agenda admin diária/semanal | PEND | APIs de reserva existem; UI de agenda não |
| CST-1 | Cliente mínimo | IMPL | upsert por organização/e-mail |
| CST-2 | Busca de clientes | IMPL | endpoint com escopo |
| NTF-1 | E-mail transacional essencial | IMPL | eventos na outbox; sender falso |
| NTF-2 | Lembrete programado | P1 | decisão D4 |
| NTF-3 | Outbox com retentativas/diagnóstico | IMPL | worker em duas fases |
| AUD-1 | Auditoria de transições | IMPL | `audit_log` |
| AUD-2 | Auditoria de ações administrativas | IMPL | idem |
| OPS-1 | Diagnóstico | PARCIAL | health/ready + endpoint de outbox; sem UI de worker |
| OPS-2 | Backup/restauração | IMPL (documentado/testado) | md5 idêntico |
| OPS-3 | Migrações versionadas | IMPL | 5 migrações up/down |
| UIX-1 | Página pública responsiva e acessível | PARCIAL | console Svelte; sem auditoria de navegador |
| UIX-2 | Agenda administrativa | PEND | não iniciada |
| UIX-3 | Sem cadastro do cliente | IMPL | reserva sem conta |
| SEC-1 | Rate limit público/login | IMPL (local) | em memória; não distribuído |
| SEC-2 | CSRF | IMPL | teste HTTP 403 sem token |
| SEC-3 | Tokens de reserva | IMPL | hash, escopo, expiração, revogação |
| SEC-4 | Headers/CSP | IMPL | CSP com `style-src 'unsafe-inline'` |
| SEC-5 | Testes de autorização/IDOR | IMPL | RLS + matriz |
| NFR-1 | Sem sobreposição ativa | IMPL | 0 overlaps nos benchmarks |
| NFR-2 | Frontend informativo | IMPL | conflito revalidado no commit |
| NFR-3 | Buffers | IMPL | teste de integração |
| NFR-4 | Idempotência | IMPL | 1 criada + N−1 replays |
| NFR-5 | SMTP não invalida reserva | IMPL | outbox |
| NFR-6 | Fuso não move instantes | IMPL | teste |
| NFR-7 | Política DST | IMPL/PARCIAL | gap/fold testados; gerador completo é M2 |
| NFR-8 | Autorização por operação | IMPL | matriz + RLS |
| NFR-9 | Tokens | IMPL | idem |
| NFR-10 | Logs sem segredos | IMPL | redaction |
| NFR-11 | Execução local/Compose | PARCIAL | execução local; Compose não executado (Docker parado) |
| NFR-12 | WCAG 2.2 AA | PARCIAL | alvo; sem auditoria de navegador |
| NFR-13 | Migrações e backup | IMPL | testes |

## Cortes P1 confirmados (D4)

Lembrete agendado, tela dedicada de recepção, visualizador avançado de auditoria, branding, EN, TOTP, recorrência, ICS, campos personalizados, lista de espera, fusão de clientes.

## Regra

Nenhum item PARCIAL ou PEND é declarado concluído. O P0 integral não está fechado em M2.
