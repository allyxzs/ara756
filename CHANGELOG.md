# Changelog

## 1.0.0 — 2026-12-16

- Lançamento inicial do ARA 756 · Explorador de APIs (família 7xx,
  Engenharia & Qualidade).
- Catálogo local de endpoints em JSON (método, caminho, parâmetros de
  path/query com tipo e obrigatoriedade, corpo de exemplo e schema
  simples de resposta).
- Montagem de requisições com validação (obrigatórios, tipos
  inteiro/número/booleano, parâmetro desconhecido, corpo JSON válido) e
  curl equivalente — sem chamar a API de verdade.
- Validação de respostas contra o schema: campo obrigatório ausente,
  tipo errado (inclui inteiro × número) e campo extra; `validar` sai
  com código 2 havendo problema.
- Diário de bordo: resumo do histórico local (sucessos, taxa, duração
  média, chamada mais lenta, contagem por status).
- CLI: `demo`, `catalogo`, `montar`, `validar`, `grafico`, `serve`,
  `--version`, `--help` (com `--catalogo arquivo.json` próprio).
- Interface web-objeto: mapa do tesouro pirata em pergaminho, com
  ilhas-X por endpoint, rota pontilhada, bússola e diário de bordo em
  http://127.0.0.1:7560/.
- API JSON local: `GET /api/health`, `GET /api/demo`,
  `GET /api/catalogo`, `POST /api/montar`, `POST /api/validar`.
- `assets/grafico.svg` gerado pelo próprio código, determinístico.
