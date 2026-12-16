// ARA 756 · Explorador de APIs — endpoints navegáveis e testáveis.
// Catálogo local de endpoints, montagem de requisições com validação de
// parâmetros, validação de respostas contra schema simples e histórico
// local de chamadas. Só biblioteca padrão, nada sai da máquina.
package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

type Parametro struct {
	Nome        string `json:"nome"`
	Local       string `json:"local"` // path | query
	Tipo        string `json:"tipo"`  // texto | inteiro | numero | booleano
	Obrigatorio bool   `json:"obrigatorio"`
	Descricao   string `json:"descricao,omitempty"`
}

type Endpoint struct {
	Metodo       string            `json:"metodo"`
	Caminho      string            `json:"caminho"`
	Descricao    string            `json:"descricao"`
	Parametros   []Parametro       `json:"parametros"`
	CorpoExemplo string            `json:"corpo_exemplo,omitempty"`
	Schema       map[string]string `json:"schema"` // campo -> tipo ("?" = opcional)
}

func (e Endpoint) Chave() string { return e.Metodo + " " + e.Caminho }

type Catalogo struct {
	Nome      string     `json:"nome"`
	Base      string     `json:"base"`
	Endpoints []Endpoint `json:"endpoints"`
}

func AnalisarCatalogo(dados []byte) (Catalogo, error) {
	var c Catalogo
	if err := json.Unmarshal(dados, &c); err != nil {
		return c, fmt.Errorf("catálogo JSON inválido: %w", err)
	}
	if len(c.Endpoints) == 0 {
		return c, fmt.Errorf("catálogo sem endpoints")
	}
	for i := range c.Endpoints {
		c.Endpoints[i].Metodo = strings.ToUpper(c.Endpoints[i].Metodo)
		if c.Endpoints[i].Schema == nil {
			c.Endpoints[i].Schema = map[string]string{}
		}
	}
	return c, nil
}

func (c Catalogo) Buscar(metodo, caminho string) (Endpoint, bool) {
	for _, e := range c.Endpoints {
		if e.Metodo == strings.ToUpper(metodo) && e.Caminho == caminho {
			return e, true
		}
	}
	return Endpoint{}, false
}

func (c Catalogo) PorMetodo() map[string]int {
	m := map[string]int{}
	for _, e := range c.Endpoints {
		m[e.Metodo]++
	}
	return m
}

// ---------- montagem de requisição ----------

type Requisicao struct {
	Metodo     string            `json:"metodo"`
	URL        string            `json:"url"`
	Cabecalhos map[string]string `json:"cabecalhos"`
	Corpo      string            `json:"corpo,omitempty"`
	Curl       string            `json:"curl"`
	Erros      []string          `json:"erros"`
}

func validarTipo(nome, tipo, valor string) string {
	switch tipo {
	case "inteiro":
		if _, err := strconv.ParseInt(valor, 10, 64); err != nil {
			return fmt.Sprintf("parâmetro %s: %q não é inteiro", nome, valor)
		}
	case "numero":
		if _, err := strconv.ParseFloat(valor, 64); err != nil {
			return fmt.Sprintf("parâmetro %s: %q não é número", nome, valor)
		}
	case "booleano":
		if valor != "true" && valor != "false" {
			return fmt.Sprintf("parâmetro %s: %q não é booleano (true/false)", nome, valor)
		}
	}
	return ""
}

// MontarRequisicao substitui parâmetros de path/query, valida tipos e
// obrigatórios e devolve a requisição pronta + o curl equivalente.
// Nunca faz a chamada: explorar é montar e conferir, localmente.
func MontarRequisicao(cat Catalogo, ep Endpoint, valores map[string]string, corpo string) Requisicao {
	req := Requisicao{
		Metodo:     ep.Metodo,
		Cabecalhos: map[string]string{"Accept": "application/json"},
		Erros:      []string{},
	}
	caminho := ep.Caminho
	query := url.Values{}
	conhecidos := map[string]bool{}
	for _, p := range ep.Parametros {
		conhecidos[p.Nome] = true
		valor, presente := valores[p.Nome]
		if !presente || valor == "" {
			if p.Obrigatorio {
				req.Erros = append(req.Erros, fmt.Sprintf("parâmetro obrigatório ausente: %s (%s)", p.Nome, p.Local))
			}
			continue
		}
		if msg := validarTipo(p.Nome, p.Tipo, valor); msg != "" {
			req.Erros = append(req.Erros, msg)
			continue
		}
		if p.Local == "path" {
			caminho = strings.ReplaceAll(caminho, "{"+p.Nome+"}", url.PathEscape(valor))
		} else {
			query.Set(p.Nome, valor)
		}
	}
	for nome := range valores {
		if !conhecidos[nome] {
			req.Erros = append(req.Erros, fmt.Sprintf("parâmetro desconhecido para %s: %s", ep.Chave(), nome))
		}
	}
	if strings.Contains(caminho, "{") {
		req.Erros = append(req.Erros, "caminho ficou com parâmetro sem preencher: "+caminho)
	}
	sort.Strings(req.Erros)
	req.URL = strings.TrimSuffix(cat.Base, "/") + caminho
	if len(query) > 0 {
		req.URL += "?" + query.Encode()
	}
	if corpo == "" {
		corpo = ep.CorpoExemplo
	}
	if corpo != "" && ep.Metodo != "GET" && ep.Metodo != "DELETE" {
		req.Corpo = corpo
		req.Cabecalhos["Content-Type"] = "application/json"
		if !json.Valid([]byte(corpo)) {
			req.Erros = append(req.Erros, "corpo não é JSON válido")
		}
	}
	req.Curl = montarCurl(req)
	return req
}

func montarCurl(req Requisicao) string {
	partes := []string{"curl", "-X", req.Metodo, "'" + req.URL + "'"}
	chaves := make([]string, 0, len(req.Cabecalhos))
	for k := range req.Cabecalhos {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	for _, k := range chaves {
		partes = append(partes, "-H", "'"+k+": "+req.Cabecalhos[k]+"'")
	}
	if req.Corpo != "" {
		partes = append(partes, "-d", "'"+strings.ReplaceAll(req.Corpo, "'", "'\\''")+"'")
	}
	return strings.Join(partes, " ")
}

// ---------- validação de resposta contra schema ----------

type Problema struct {
	Campo    string `json:"campo"`
	Tipo     string `json:"tipo"` // ausente | tipo-errado | extra
	Esperado string `json:"esperado,omitempty"`
	Recebido string `json:"recebido,omitempty"`
	Mensagem string `json:"mensagem"`
}

func tipoDoValor(v any) string {
	switch v.(type) {
	case string:
		return "texto"
	case bool:
		return "booleano"
	case float64:
		return "numero"
	case []any:
		return "lista"
	case map[string]any:
		return "objeto"
	case nil:
		return "nulo"
	}
	return "desconhecido"
}

func tipoConfere(esperado string, v any) bool {
	switch esperado {
	case "texto":
		_, ok := v.(string)
		return ok
	case "booleano":
		_, ok := v.(bool)
		return ok
	case "numero":
		_, ok := v.(float64)
		return ok
	case "inteiro":
		n, ok := v.(float64)
		return ok && n == float64(int64(n))
	case "lista":
		_, ok := v.([]any)
		return ok
	case "objeto":
		_, ok := v.(map[string]any)
		return ok
	}
	return false
}

// ValidarResposta confere um corpo JSON contra o schema simples do
// endpoint: campo obrigatório ausente, tipo errado e campo extra.
func ValidarResposta(ep Endpoint, corpo string) []Problema {
	problemas := []Problema{}
	if strings.TrimSpace(corpo) == "" {
		if len(ep.Schema) == 0 {
			return problemas
		}
		return []Problema{{Campo: "(corpo)", Tipo: "ausente",
			Mensagem: "resposta vazia, mas o schema espera campos"}}
	}
	var objeto map[string]any
	if err := json.Unmarshal([]byte(corpo), &objeto); err != nil {
		return []Problema{{Campo: "(corpo)", Tipo: "tipo-errado",
			Mensagem: "resposta não é um objeto JSON: " + err.Error()}}
	}
	campos := make([]string, 0, len(ep.Schema))
	for campo := range ep.Schema {
		campos = append(campos, campo)
	}
	sort.Strings(campos)
	for _, campo := range campos {
		esperado := ep.Schema[campo]
		opcional := strings.HasSuffix(esperado, "?")
		esperado = strings.TrimSuffix(esperado, "?")
		valor, presente := objeto[campo]
		if !presente {
			if !opcional {
				problemas = append(problemas, Problema{
					Campo: campo, Tipo: "ausente", Esperado: esperado,
					Mensagem: fmt.Sprintf("campo obrigatório %q (%s) não veio na resposta", campo, esperado),
				})
			}
			continue
		}
		if !tipoConfere(esperado, valor) {
			problemas = append(problemas, Problema{
				Campo: campo, Tipo: "tipo-errado", Esperado: esperado,
				Recebido: tipoDoValor(valor),
				Mensagem: fmt.Sprintf("campo %q: esperado %s, veio %s", campo, esperado, tipoDoValor(valor)),
			})
		}
	}
	extras := []string{}
	for campo := range objeto {
		if _, ok := ep.Schema[campo]; !ok {
			extras = append(extras, campo)
		}
	}
	sort.Strings(extras)
	for _, campo := range extras {
		problemas = append(problemas, Problema{
			Campo: campo, Tipo: "extra", Recebido: tipoDoValor(objeto[campo]),
			Mensagem: fmt.Sprintf("campo %q não está no schema (veio %s)", campo, tipoDoValor(objeto[campo])),
		})
	}
	return problemas
}

// ---------- histórico local ----------

type Registro struct {
	Quando    string `json:"quando"`
	Metodo    string `json:"metodo"`
	URL       string `json:"url"`
	Status    int    `json:"status"`
	DuracaoMs int    `json:"duracao_ms"`
}

type ResumoHistorico struct {
	Total        int         `json:"total"`
	Sucessos     int         `json:"sucessos"`
	TaxaSucesso  float64     `json:"taxa_sucesso"`
	DuracaoMedia float64     `json:"duracao_media_ms"`
	MaisLenta    string      `json:"mais_lenta"`
	PorStatus    map[int]int `json:"-"`
}

func ResumirHistorico(registros []Registro) ResumoHistorico {
	r := ResumoHistorico{Total: len(registros), PorStatus: map[int]int{}}
	if len(registros) == 0 {
		return r
	}
	soma := 0
	maisLenta := registros[0]
	for _, reg := range registros {
		r.PorStatus[reg.Status]++
		if reg.Status >= 200 && reg.Status < 300 {
			r.Sucessos++
		}
		soma += reg.DuracaoMs
		if reg.DuracaoMs > maisLenta.DuracaoMs {
			maisLenta = reg
		}
	}
	r.TaxaSucesso = float64(r.Sucessos) / float64(r.Total) * 100
	r.DuracaoMedia = float64(soma) / float64(r.Total)
	r.MaisLenta = fmt.Sprintf("%s %s (%d ms)", maisLenta.Metodo, maisLenta.URL, maisLenta.DuracaoMs)
	return r
}

func fmt1(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}
