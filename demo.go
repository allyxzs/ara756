package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed exemplo/catalogo.json
var catalogoDemoJSON []byte

//go:embed exemplo/resposta.json
var respostaDemoJSON string

func CatalogoDemo() Catalogo {
	c, err := AnalisarCatalogo(catalogoDemoJSON)
	if err != nil {
		panic(err)
	}
	return c
}

func HistoricoDemo() []Registro {
	return []Registro{
		{"2026-12-16T08:01:00-03:00", "GET", "/produtos?categoria=moveis&limite=20", 200, 42},
		{"2026-12-16T08:02:00-03:00", "GET", "/produtos/7", 200, 18},
		{"2026-12-16T08:03:00-03:00", "POST", "/pedidos", 201, 96},
		{"2026-12-16T08:04:00-03:00", "GET", "/clientes/3", 200, 25},
		{"2026-12-16T08:05:00-03:00", "GET", "/produtos/999", 404, 11},
		{"2026-12-16T08:06:00-03:00", "DELETE", "/carrinho/9", 204, 12},
		{"2026-12-16T08:07:00-03:00", "GET", "/relatorios/vendas?de=2026-12-01&ate=2026-12-16", 500, 310},
		{"2026-12-16T08:08:00-03:00", "GET", "/produtos", 200, 39},
	}
}

type RelatorioDemo struct {
	Catalogo   string          `json:"catalogo"`
	Endpoints  int             `json:"endpoints"`
	Requisicao Requisicao      `json:"requisicao_montada"`
	Problemas  []Problema      `json:"problemas_resposta_exemplo"`
	Historico  ResumoHistorico `json:"historico"`
}

func RelatorioDemoCalc() RelatorioDemo {
	cat := CatalogoDemo()
	ep, _ := cat.Buscar("GET", "/produtos/{id}")
	return RelatorioDemo{
		Catalogo:   cat.Nome,
		Endpoints:  len(cat.Endpoints),
		Requisicao: MontarRequisicao(cat, ep, map[string]string{"id": "7"}, ""),
		Problemas:  ValidarResposta(ep, respostaDemoJSON),
		Historico:  ResumirHistorico(HistoricoDemo()),
	}
}

func (r RelatorioDemo) ResumoTexto() string {
	var b strings.Builder
	cat := CatalogoDemo()
	fmt.Fprintf(&b, "Mapa: %s (%s) — %d endpoints marcados com X\n", cat.Nome, cat.Base, len(cat.Endpoints))
	for _, ep := range cat.Endpoints {
		fmt.Fprintf(&b, "  ✕ %-28s %s\n", ep.Chave(), ep.Descricao)
	}
	fmt.Fprintf(&b, "\nRota montada para GET /produtos/{id} com id=7:\n  %s\n", r.Requisicao.Curl)
	fmt.Fprintf(&b, "\nValidação da resposta de exemplo (exemplo/resposta.json): %d problemas\n", len(r.Problemas))
	for _, p := range r.Problemas {
		fmt.Fprintf(&b, "  [%s] %s\n", p.Tipo, p.Mensagem)
	}
	h := r.Historico
	fmt.Fprintf(&b, "\nDiário de bordo: %d chamadas · %d sucessos (%s%%) · duração média %s ms\n",
		h.Total, h.Sucessos, fmt1(h.TaxaSucesso), fmt1(h.DuracaoMedia))
	fmt.Fprintf(&b, "Travessia mais lenta: %s\n", h.MaisLenta)
	return b.String()
}
