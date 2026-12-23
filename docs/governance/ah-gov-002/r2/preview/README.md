# Previews navegáveis (dados sintéticos)

Dois protótipos estáticos, sem backend, sem dados reais e sem dependências externas:

- `public.html` — experiência pública, direção **Papel & Tinta**.
- `admin.html` — agenda administrativa, direção **Sinal**.

## Abrir

Direto no navegador (recomendado para inspeção rápida):

```bash
xdg-open public.html   # ou abra o arquivo pelo navegador
xdg-open admin.html
```

Ou por HTTP local:

```bash
cd docs/governance/ah-gov-002/r2/preview
python3 -m http.server 18090 --bind 127.0.0.1
# http://127.0.0.1:18090/public.html
# http://127.0.0.1:18090/admin.html
```

Encerrar o servidor: `Ctrl-C` (ou matar o processo iniciado).

## Portas e escopo

- Porta sugerida: **18090**, somente `127.0.0.1`.
- Os arquivos também funcionam por `file://`, exceto onde o navegador restringir.
- Nada é enviado para a rede; não há chamadas de API.

## O que é real

O HTML/CSS/JS e a navegação são reais. As reservas, horários, nomes e códigos são
fictícios e rotulados como demonstração. Ações como cancelar/reagendar mostram
apenas o estado visual esperado; nenhum dado é gravado.

Capturas em `screenshots/`. Auditoria automatizada (Lighthouse/axe) em
`../evidence/lighthouse-public/` e `../evidence/lighthouse-admin/`.
