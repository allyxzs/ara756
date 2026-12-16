package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.Error(w, "não encontrado", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"ok": true, "agente": "ara756", "nome": "Explorador de APIs", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, RelatorioDemoCalc())
	})
	mux.HandleFunc("/api/catalogo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, CatalogoDemo())
	})
	mux.HandleFunc("/api/montar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Metodo  string            `json:"metodo"`
			Caminho string            `json:"caminho"`
			Valores map[string]string `json:"valores"`
			Corpo   string            `json:"corpo"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&corpo); err != nil {
			http.Error(w, `JSON inválido: {"metodo":"GET","caminho":"/produtos/{id}","valores":{"id":"7"}}`, http.StatusBadRequest)
			return
		}
		cat := CatalogoDemo()
		ep, ok := cat.Buscar(corpo.Metodo, corpo.Caminho)
		if !ok {
			http.Error(w, "endpoint não está no catálogo de demonstração", http.StatusNotFound)
			return
		}
		jsonOut(w, MontarRequisicao(cat, ep, corpo.Valores, corpo.Corpo))
	})
	mux.HandleFunc("/api/validar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Metodo   string `json:"metodo"`
			Caminho  string `json:"caminho"`
			Resposta string `json:"resposta"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&corpo); err != nil {
			http.Error(w, `JSON inválido: {"metodo":"GET","caminho":"/produtos/{id}","resposta":"{...}"}`, http.StatusBadRequest)
			return
		}
		ep, ok := CatalogoDemo().Buscar(corpo.Metodo, corpo.Caminho)
		if !ok {
			http.Error(w, "endpoint não está no catálogo de demonstração", http.StatusNotFound)
			return
		}
		problemas := ValidarResposta(ep, corpo.Resposta)
		jsonOut(w, map[string]any{
			"endpoint": ep.Chave(), "valida": len(problemas) == 0, "problemas": problemas,
		})
	})
	return mux
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 756 Explorador de APIs em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
