package main

import (
	"strings"
	"testing"
)

func TestDemoAncoras(t *testing.T) {
	r := RelatorioDemoCalc()
	if r.Endpoints != 6 {
		t.Fatalf("endpoints = %d, esperava 6", r.Endpoints)
	}
	if r.Requisicao.URL != "http://127.0.0.1:9000/produtos/7" {
		t.Fatalf("URL montada = %s", r.Requisicao.URL)
	}
	if len(r.Requisicao.Erros) != 0 {
		t.Fatalf("erros inesperados: %v", r.Requisicao.Erros)
	}
	// resposta de exemplo: preco veio texto (esperado numero) e cor é extra
	if len(r.Problemas) != 2 {
		t.Fatalf("problemas = %v, esperava 2", r.Problemas)
	}
	if r.Problemas[0].Campo != "preco" || r.Problemas[0].Tipo != "tipo-errado" {
		t.Fatalf("primeiro problema = %+v", r.Problemas[0])
	}
	if r.Problemas[1].Campo != "cor" || r.Problemas[1].Tipo != "extra" {
		t.Fatalf("segundo problema = %+v", r.Problemas[1])
	}
	h := r.Historico
	if h.Total != 8 || h.Sucessos != 6 {
		t.Fatalf("histórico = %+v", h)
	}
	if h.TaxaSucesso != 75.0 {
		t.Fatalf("taxa = %v", h.TaxaSucesso)
	}
	if !strings.Contains(h.MaisLenta, "/relatorios/vendas") {
		t.Fatalf("mais lenta = %s", h.MaisLenta)
	}
	texto := r.ResumoTexto()
	for _, trecho := range []string{"6 endpoints", "curl -X GET", "75,0%", "Diário de bordo"} {
		if !strings.Contains(texto, trecho) {
			t.Fatalf("resumo sem %q:\n%s", trecho, texto)
		}
	}
}

func TestMontarQueryETipos(t *testing.T) {
	cat := CatalogoDemo()
	ep, _ := cat.Buscar("GET", "/produtos")
	req := MontarRequisicao(cat, ep, map[string]string{"categoria": "moveis", "limite": "20"}, "")
	if req.URL != "http://127.0.0.1:9000/produtos?categoria=moveis&limite=20" {
		t.Fatalf("URL = %s", req.URL)
	}
	req = MontarRequisicao(cat, ep, map[string]string{"limite": "muitos"}, "")
	if len(req.Erros) != 1 || !strings.Contains(req.Erros[0], "não é inteiro") {
		t.Fatalf("erros = %v", req.Erros)
	}
	// obrigatório ausente + desconhecido
	epRel, _ := cat.Buscar("GET", "/relatorios/vendas")
	req = MontarRequisicao(cat, epRel, map[string]string{"de": "2026-12-01", "foo": "1"}, "")
	if len(req.Erros) != 2 {
		t.Fatalf("erros = %v, esperava 2 (ate ausente, foo desconhecido)", req.Erros)
	}
}

func TestMontarPostComCorpo(t *testing.T) {
	cat := CatalogoDemo()
	ep, _ := cat.Buscar("POST", "/pedidos")
	req := MontarRequisicao(cat, ep, nil, "")
	if req.Corpo == "" || req.Cabecalhos["Content-Type"] != "application/json" {
		t.Fatalf("POST sem corpo de exemplo: %+v", req)
	}
	if !strings.Contains(req.Curl, "-d '") {
		t.Fatalf("curl sem -d: %s", req.Curl)
	}
	req = MontarRequisicao(cat, ep, nil, "{quebrado")
	if len(req.Erros) != 1 {
		t.Fatalf("corpo inválido devia dar 1 erro: %v", req.Erros)
	}
}

func TestValidarRespostaCasos(t *testing.T) {
	cat := CatalogoDemo()
	ep, _ := cat.Buscar("GET", "/produtos/{id}")
	if p := ValidarResposta(ep, `{"id":7,"nome":"x","preco":1.5,"estoque":2}`); len(p) != 0 {
		t.Fatalf("resposta boa com problemas: %v", p)
	}
	if p := ValidarResposta(ep, `{"id":7,"nome":"x","preco":1.5,"estoque":2,"promocao":true}`); len(p) != 0 {
		t.Fatalf("opcional presente não é problema: %v", p)
	}
	p := ValidarResposta(ep, `{"id":7.5,"preco":1.5}`)
	tipos := map[string]string{}
	for _, problema := range p {
		tipos[problema.Campo] = problema.Tipo
	}
	if tipos["id"] != "tipo-errado" || tipos["nome"] != "ausente" || tipos["estoque"] != "ausente" {
		t.Fatalf("problemas = %v", p)
	}
	if p := ValidarResposta(ep, "não é json"); len(p) != 1 {
		t.Fatalf("não-JSON devia dar 1 problema: %v", p)
	}
	epDelete, _ := cat.Buscar("DELETE", "/carrinho/{id}")
	if p := ValidarResposta(epDelete, ""); len(p) != 0 {
		t.Fatalf("204 vazio com schema vazio é válido: %v", p)
	}
}

func TestCatalogoInvalido(t *testing.T) {
	if _, err := AnalisarCatalogo([]byte("{")); err == nil {
		t.Fatal("JSON quebrado devia falhar")
	}
	if _, err := AnalisarCatalogo([]byte(`{"nome":"x","endpoints":[]}`)); err == nil {
		t.Fatal("catálogo vazio devia falhar")
	}
	cat := CatalogoDemo()
	if cat.PorMetodo()["GET"] != 4 || cat.PorMetodo()["POST"] != 1 {
		t.Fatalf("por método = %v", cat.PorMetodo())
	}
	if _, ok := cat.Buscar("get", "/produtos"); !ok {
		t.Fatal("busca devia ignorar caixa do método")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	for _, trecho := range []string{"ARA 756", "GET /produtos/{id}", "75,0%", "200×4"} {
		if !strings.Contains(g, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}

func TestHistoricoVazio(t *testing.T) {
	r := ResumirHistorico(nil)
	if r.Total != 0 || r.TaxaSucesso != 0 {
		t.Fatalf("histórico vazio = %+v", r)
	}
}
