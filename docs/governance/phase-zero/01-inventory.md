# 01 — Inventário inicial (G0)

Data: 2026-12-22
Diretório: `~/Documentos/Github/appointmenthub/`

## Estado encontrado

```
drwxr-xr-x  mrjgodzilla mrjgodzilla  .
drwxr-xr-x  mrjgodzilla mrjgodzilla  ..
```

- Diretório **vazio** no início da operação.
- Não era repositório Git (`Is directory a git repo: no`).
- Nenhum arquivo preexistente foi modificado ou removido.
- Nenhum outro projeto do proprietário foi tocado.

## Ambiente do operador

| Item | Valor observado |
|---|---|
| SO | CachyOS Linux, kernel 7.3.7-2-cachyos, x86_64 |
| Desktop | KDE Plasma / Wayland (declarado pelo proprietário) |
| Shell | Fish (declarado; scripts desta fase usam `bash` explicitamente) |
| CPUs | 16 |
| Node.js | v26.13.1 |
| Go | 1.27.4 |
| Python | 3.14.10 |
| Docker CLI | 29.10.1 (daemon **não** em execução) |
| Podman | 6.2.1 (rootless, funcional) |
| PostgreSQL local | não instalado no host |
| PostgreSQL descartável | `docker.io/library/postgres:18-alpine` via Podman (imagem local, digest `sha256:e36f9d…af79`) |
| SQLite | 3.5x disponível |

## Consequências para esta fase

1. As provas transacionais usaram **PostgreSQL 18.7 real** em contêiner descartável (Podman rootless), não SQLite.
2. O daemon Docker está parado; isso bloqueia validar `docker compose` agora, mas não bloqueia o desenho de distribuição.
3. Nenhuma credencial, cliente real ou banco de produção foi usado.

## Regra de preservação

Qualquer conteúdo futuro no diretório deve ser preservado; esta fase só criou `docs/governance/phase-zero/`.
