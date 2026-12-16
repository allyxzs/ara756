package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, caminho, corpo string) (int, string) {
	t.Helper()
	var leitor *strings.Reader
	if corpo == "" {
		leitor = strings.NewReader("")
	} else {
		leitor = strings.NewReader(corpo)
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	rotas().ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func TestServidorRotas(t *testing.T) {
	codigo, corpo := pedir(t, "GET", "/api/health", "")
	if codigo != 200 || !strings.Contains(corpo, `"ok": true`) || !strings.Contains(corpo, `"porta": 7560`) {
		t.Fatalf("health = %d %s", codigo, corpo)
	}
	codigo, corpo = pedir(t, "GET", "/api/demo", "")
	if codigo != 200 || !strings.Contains(corpo, `"endpoints": 6`) {
		t.Fatalf("demo = %d %s", codigo, corpo)
	}
	codigo, corpo = pedir(t, "POST", "/api/montar",
		`{"metodo":"GET","caminho":"/produtos/{id}","valores":{"id":"7"}}`)
	if codigo != 200 || !strings.Contains(corpo, "/produtos/7") || !strings.Contains(corpo, "curl -X GET") {
		t.Fatalf("montar = %d %s", codigo, corpo)
	}
	codigo, corpo = pedir(t, "POST", "/api/validar",
		`{"metodo":"GET","caminho":"/produtos/{id}","resposta":"{\"id\":7}"}`)
	if codigo != 200 || !strings.Contains(corpo, `"valida": false`) {
		t.Fatalf("validar = %d %s", codigo, corpo)
	}
	if codigo, _ := pedir(t, "POST", "/api/montar", `{"metodo":"GET","caminho":"/nada"}`); codigo != 404 {
		t.Fatalf("endpoint desconhecido = %d, esperava 404", codigo)
	}
	if codigo, _ := pedir(t, "GET", "/api/montar", ""); codigo != http.StatusMethodNotAllowed {
		t.Fatalf("GET em /api/montar = %d, esperava 405", codigo)
	}
	if codigo, _ := pedir(t, "GET", "/nada", ""); codigo != 404 {
		t.Fatalf("rota desconhecida = %d", codigo)
	}
}

func TestPaginaEhOMapaDoTesouro(t *testing.T) {
	codigo, corpo := pedir(t, "GET", "/", "")
	if codigo != 200 {
		t.Fatalf("página = %d", codigo)
	}
	for _, trecho := range []string{"Explorador de APIs", "X MARCA O ENDPOINT", "bussola", "Diário de bordo", "/produtos/{id}"} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(corpo, "__CATALOGO__") {
		t.Fatal("placeholder do catálogo não substituído")
	}
}
