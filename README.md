# ARA 756 · Explorador de APIs

![Demonstração do navio navegando pelo mapa de endpoints](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 756: mapa do tesouro com X e bússola">

> **Endpoints navegáveis e testáveis** — X marca o endpoint. Monte a
> requisição, confira a resposta contra o schema e leia o diário de
> bordo, tudo sem sair da sua máquina (e sem chamar a API de verdade).

Ferramenta **local e privada** da família ARA 7xx (Engenharia &
Qualidade), escrita em Go só com a biblioteca padrão. O servidor escuta
apenas em `127.0.0.1:7560`; não há rede externa, contas nem telemetria.

## O que faz

- **Catálogo local de endpoints** em JSON: método, caminho, descrição,
  parâmetros de path/query (tipo, obrigatoriedade), corpo de exemplo e
  schema simples da resposta (`exemplo/catalogo.json`).
- **Montagem de requisições** com validação de verdade: parâmetro
  obrigatório ausente, tipo errado (`inteiro`, `numero`, `booleano`),
  parâmetro desconhecido e corpo que não é JSON válido viram erros
  claros — e a requisição pronta vem com o **curl equivalente**.
  Explorar é montar e conferir localmente; nada é disparado para a API.
- **Validação de respostas** contra o schema do endpoint: campo
  obrigatório ausente, tipo errado (incluindo inteiro × número, o
  clássico `"preco": "129.90"` em texto) e campo extra que ninguém
  documentou. Campo opcional se escreve com `?` (`"promocao":
  "booleano?"`).
- **Diário de bordo**: resumo do histórico local de chamadas — total,
  sucessos, taxa, duração média, chamada mais lenta e contagem por
  status.
- **Interface-objeto**: um mapa do tesouro pirata em pergaminho —
  ilhas com X por endpoint, rota pontilhada, bússola, navio na partida
  e o diário de bordo embaixo. Clique numa ilha para montar a rota.

## Demonstração

`./bin/ara756 demo` explora o catálogo fictício da loja-exemplo
(dados fixos, offline):

```text
ARA 756 · Explorador de APIs — travessia de demonstração
Mapa: loja-exemplo (http://127.0.0.1:9000) — 6 endpoints marcados com X
  ✕ GET /produtos                Lista produtos, com filtro por categoria
  ✕ GET /produtos/{id}           Detalhe de um produto
  ✕ POST /pedidos                Cria um pedido
  ✕ GET /clientes/{id}           Dados de um cliente
  ✕ DELETE /carrinho/{id}        Esvazia um carrinho
  ✕ GET /relatorios/vendas       Resumo de vendas do período

Rota montada para GET /produtos/{id} com id=7:
  curl -X GET 'http://127.0.0.1:9000/produtos/7' -H 'Accept: application/json'

Validação da resposta de exemplo (exemplo/resposta.json): 2 problemas
  [tipo-errado] campo "preco": esperado numero, veio texto
  [extra] campo "cor" não está no schema (veio texto)

Diário de bordo: 8 chamadas · 6 sucessos (75,0%) · duração média 69,1 ms
Travessia mais lenta: GET /relatorios/vendas?de=2026-12-01&ate=2026-12-16 (310 ms)
```

![Print do mapa do tesouro](assets/print.png)

![Gráfico-mapa gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências para baixar.

```sh
./bin/ara756 demo                                        # travessia de demonstração
./bin/ara756 catalogo exemplo/catalogo.json              # lista os endpoints
./bin/ara756 montar GET '/produtos/{id}' id=7            # requisição + curl (JSON)
./bin/ara756 montar GET /produtos categoria=moveis limite=20
./bin/ara756 montar POST /pedidos                        # usa o corpo de exemplo
./bin/ara756 validar GET '/produtos/{id}' exemplo/resposta.json
./bin/ara756 grafico                                     # regenera assets/grafico.svg
./bin/ara756 serve                                       # http://127.0.0.1:7560/
make check                                               # vet + testes + gráfico byte a byte
```

Para o seu catálogo: `./bin/ara756 montar --catalogo meu.json GET
'/coisas/{id}' id=3`. `validar` sai com código **2** se a resposta
tiver problema; `montar` também, se houver erro de parâmetro.

### Formato do catálogo

```json
{
  "nome": "minha-api", "base": "http://127.0.0.1:9000",
  "endpoints": [
    {"metodo": "GET", "caminho": "/produtos/{id}", "descricao": "Detalhe",
     "parametros": [{"nome": "id", "local": "path", "tipo": "inteiro",
                     "obrigatorio": true, "descricao": "id do produto"}],
     "schema": {"id": "inteiro", "nome": "texto", "preco": "numero"}}
  ]
}
```

Tipos de parâmetro e de schema: `texto`, `inteiro`, `numero`,
`booleano` (e, no schema, também `lista` e `objeto`).

## API local (JSON)

| Rota | O que faz |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara756","nome":"Explorador de APIs","porta":7560}` |
| `GET /api/demo` | relatório da travessia de demonstração |
| `GET /api/catalogo` | catálogo de demonstração completo |
| `POST /api/montar` | `{"metodo","caminho","valores":{...},"corpo"}` → requisição + curl + erros |
| `POST /api/validar` | `{"metodo","caminho","resposta":"{...}"}` → problemas da resposta |

## Testes

```sh
go test ./... -count=1   # 9 testes
make check               # go vet + testes + grafico.svg byte a byte + demo
```

Cobrem âncoras da demo, montagem com query/tipos/obrigatórios, POST
com corpo, validação de schema (ausente/tipo/extra/opcional/204
vazio), catálogo inválido, gráfico determinístico e as rotas do
servidor (health/demo/montar/validar/página/404/405).

## Privacidade

Tudo local: o catálogo é um arquivo seu, a montagem não faz chamada
nenhuma, o histórico fica na sua máquina e o servidor escuta só em
`127.0.0.1`. Se um dia você colar o curl gerado num terminal, aí sim a
chamada é sua — confira a URL antes, como manda o bom senso de
navegação.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
