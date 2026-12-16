package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha o mapa do tesouro: ilhas-endpoint ligadas pela rota
// pontilhada, bússola e as barras do diário de bordo. Determinístico.
func GraficoSVG() string {
	cat := CatalogoDemo()
	hist := ResumirHistorico(HistoricoDemo())
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"460\" viewBox=\"0 0 820 460\">\n")
	b.WriteString("<rect width=\"820\" height=\"460\" fill=\"#e8d5a8\"/>\n")
	// pergaminho com bordas queimadas
	b.WriteString("<rect x=\"18\" y=\"18\" width=\"784\" height=\"424\" rx=\"10\" fill=\"#f2e2ba\" stroke=\"#a97c3f\" stroke-width=\"3\"/>\n")
	b.WriteString("<rect x=\"30\" y=\"30\" width=\"760\" height=\"400\" rx=\"8\" fill=\"none\" stroke=\"#c4a05e\" stroke-dasharray=\"6 5\"/>\n")
	b.WriteString("<text x=\"410\" y=\"72\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"27\" fill=\"#5d3d17\">ARA 756 · Explorador de APIs</text>\n")
	fmt.Fprintf(&b, "<text x=\"410\" y=\"98\" text-anchor=\"middle\" font-family=\"monospace\" font-size=\"14\" fill=\"#8a5a24\">mapa de %s · %d endpoints · X marca o endpoint</text>\n", cat.Nome, len(cat.Endpoints))
	// rota pontilhada serpenteando pelas ilhas
	posicoes := [][2]int{{140, 190}, {280, 150}, {420, 205}, {545, 150}, {665, 200}, {610, 300}}
	b.WriteString("<path d=\"M90 320 C 140 250, 110 210, 140 190 S 240 140, 280 150 S 390 215, 420 205 S 520 140, 545 150 S 650 180, 665 200 S 640 280, 610 300\" fill=\"none\" stroke=\"#8f1d14\" stroke-width=\"3\" stroke-dasharray=\"2 9\" stroke-linecap=\"round\"/>\n")
	cores := map[string]string{"GET": "#33566e", "POST": "#3d5a45", "DELETE": "#8f1d14", "PUT": "#8a5a00", "PATCH": "#8a5a00"}
	for i, ep := range cat.Endpoints {
		if i >= len(posicoes) {
			break
		}
		x, y := posicoes[i][0], posicoes[i][1]
		// ilha
		fmt.Fprintf(&b, "<ellipse cx=\"%d\" cy=\"%d\" rx=\"62\" ry=\"30\" fill=\"#d9bd7f\" stroke=\"#a97c3f\" stroke-width=\"2\"/>\n", x, y+16)
		fmt.Fprintf(&b, "<path d=\"M%d %d q6 -26 20 -30 M%d %d q-4 -24 -18 -28\" stroke=\"#3d5a45\" stroke-width=\"4\" fill=\"none\" stroke-linecap=\"round\"/>\n", x-34, y+8, x-34, y+8)
		// X do tesouro
		fmt.Fprintf(&b, "<path d=\"M%d %d l16 16 M%d %d l-16 16\" stroke=\"#8f1d14\" stroke-width=\"5\" stroke-linecap=\"round\"/>\n", x+16, y-14, x+32, y-14)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" text-anchor=\"middle\" font-family=\"monospace\" font-size=\"13\" font-weight=\"bold\" fill=\"%s\">%s</text>\n", x, y+44, cores[ep.Metodo], ep.Chave())
	}
	// navio na partida
	b.WriteString("<g stroke=\"#5d3d17\" stroke-width=\"3\" fill=\"#f7efda\"><path d=\"M62 330 h56 l-10 16 h-36 z\" fill=\"#8a5a24\"/><line x1=\"90\" y1=\"330\" x2=\"90\" y2=\"292\"/><path d=\"M90 294 l26 30 h-26 z\"/><path d=\"M90 300 l-20 24 h20 z\"/></g>\n")
	// bússola
	b.WriteString("<g transform=\"translate(120,128)\"><circle r=\"34\" fill=\"none\" stroke=\"#8a5a24\" stroke-width=\"2\"/><path d=\"M0 -32 L7 0 L0 32 L-7 0 Z\" fill=\"#8f1d14\"/><path d=\"M-32 0 L0 7 L32 0 L0 -7 Z\" fill=\"#33566e\"/><text y=\"-40\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"16\" fill=\"#5d3d17\">N</text></g>\n")
	// diário de bordo: barras por status
	fmt.Fprintf(&b, "<text x=\"90\" y=\"392\" font-family=\"monospace\" font-size=\"13\" fill=\"#5d3d17\">diário: %d chamadas · %s%% de sucesso · média %s ms</text>\n",
		hist.Total, fmt1(hist.TaxaSucesso), fmt1(hist.DuracaoMedia))
	statusOrdenados := []int{200, 201, 204, 404, 500}
	x := 90
	for _, status := range statusOrdenados {
		n := hist.PorStatus[status]
		if n == 0 {
			continue
		}
		cor := "#3d5a45"
		if status >= 400 {
			cor = "#8f1d14"
		}
		fmt.Fprintf(&b, "<rect x=\"%d\" y=\"402\" width=\"%d\" height=\"16\" fill=\"%s\"/>\n", x, n*36, cor)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"414\" font-family=\"monospace\" font-size=\"11\" fill=\"#f2e2ba\">%d×%d</text>\n", x+5, status, n)
		x += n*36 + 10
	}
	b.WriteString("</svg>\n")
	return b.String()
}
