package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const versao = "1.0.0"
const porta = 7560

func uso() {
	fmt.Print(`ARA 756 — Explorador de APIs (mapa do tesouro)
Endpoints navegáveis e testáveis, sem sair da máquina: catálogo local,
montagem de requisições, validação de respostas e diário de bordo.

Uso:
  ara756 demo                              exploração determinística de exemplo
  ara756 catalogo [arquivo.json]           lista os endpoints do catálogo
  ara756 montar <METODO> <caminho> [k=v…]  monta a requisição + curl
  ara756 montar --catalogo arq.json GET '/produtos/{id}' id=7
  ara756 validar <METODO> <caminho> <resposta.json>
  ara756 grafico [arquivo]                 gera assets/grafico.svg (ou stdout)
  ara756 serve                             mapa em http://127.0.0.1:7560
  ara756 --version | --help

Sem --catalogo, usa o catálogo de demonstração embutido.
validar sai com código 2 se a resposta tiver problema.
`)
}

func carregarCatalogo(args []string) (Catalogo, []string, error) {
	restantes := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--catalogo" && i+1 < len(args) {
			dados, err := os.ReadFile(args[i+1])
			if err != nil {
				return Catalogo{}, nil, err
			}
			cat, err := AnalisarCatalogo(dados)
			return cat, append(restantes, args[i+2:]...), err
		}
		restantes = append(restantes, args[i])
	}
	return CatalogoDemo(), restantes, nil
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara756", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Println("ARA 756 · Explorador de APIs — travessia de demonstração")
		fmt.Print(RelatorioDemoCalc().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("mapa do tesouro escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "catalogo":
		cat := CatalogoDemo()
		if len(args) > 1 {
			dados, err := os.ReadFile(args[1])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			cat, err = AnalisarCatalogo(dados)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		fmt.Printf("Mapa: %s (%s) — %d endpoints\n", cat.Nome, cat.Base, len(cat.Endpoints))
		for _, ep := range cat.Endpoints {
			fmt.Printf("  ✕ %-28s %s\n", ep.Chave(), ep.Descricao)
		}
	case "montar":
		cat, resto, err := carregarCatalogo(args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if len(resto) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara756 montar <METODO> <caminho> [k=v…]")
			os.Exit(1)
		}
		ep, ok := cat.Buscar(resto[0], resto[1])
		if !ok {
			fmt.Fprintf(os.Stderr, "endpoint fora do mapa: %s %s\n", resto[0], resto[1])
			os.Exit(1)
		}
		valores := map[string]string{}
		corpo := ""
		for _, par := range resto[2:] {
			if strings.HasPrefix(par, "corpo=") {
				corpo = strings.TrimPrefix(par, "corpo=")
			} else if k, v, achou := strings.Cut(par, "="); achou {
				valores[k] = v
			}
		}
		req := MontarRequisicao(cat, ep, valores, corpo)
		saida, _ := json.MarshalIndent(req, "", "  ")
		fmt.Println(string(saida))
		if len(req.Erros) > 0 {
			os.Exit(2)
		}
	case "validar":
		cat, resto, err := carregarCatalogo(args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if len(resto) < 3 {
			fmt.Fprintln(os.Stderr, "uso: ara756 validar <METODO> <caminho> <resposta.json>")
			os.Exit(1)
		}
		ep, ok := cat.Buscar(resto[0], resto[1])
		if !ok {
			fmt.Fprintf(os.Stderr, "endpoint fora do mapa: %s %s\n", resto[0], resto[1])
			os.Exit(1)
		}
		dados, err := os.ReadFile(resto[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		problemas := ValidarResposta(ep, string(dados))
		if len(problemas) == 0 {
			fmt.Printf("🏆 %s: resposta bate com o schema.\n", ep.Chave())
			return
		}
		fmt.Printf("%s: %d problemas na resposta\n", ep.Chave(), len(problemas))
		for _, p := range problemas {
			fmt.Printf("  [%s] %s\n", p.Tipo, p.Mensagem)
		}
		os.Exit(2)
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
