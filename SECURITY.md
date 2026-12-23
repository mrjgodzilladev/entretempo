# Política de segurança

## Versões suportadas

Pré-alpha. Apenas a versão mais recente recebe correções.

## Como reportar

Não abra issue pública para vulnerabilidades. Use o canal privado indicado pelo
mantenedor no repositório (a definir antes da publicação) ou contate
diretamente o proprietário do projeto.

Inclua: versão, ambiente, passos de reprodução, impacto e, se possível, uma
prova de conceito.

## Escopo

- Aplicação, migrações e interface web deste repositório.
- Não há conformidade declarada com LGPD, GDPR, HIPAA ou outra legislação.
- Não envie dados pessoais reais em relatos; use dados fictícios.

## Práticas do projeto

- PostgreSQL como único banco; nenhum fallback silencioso para SQLite.
- Segredos fora do código e dos logs.
- Sessões e tokens armazenados apenas como hash (a partir das milestones de autenticação).
- Migrações transacionais e reversíveis.
- Dependências auditadas antes de cada release.
