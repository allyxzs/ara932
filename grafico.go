package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha o mapa de crenças da demo: uma linha por fantoche,
// uma célula por objeto — verde quando a crença bate com o fato,
// vermelha quando é falsa crença, cinza quando não sabe.
// Determinístico byte a byte.
func GraficoSVG() string {
	r, err := Simular(CenarioDemo())
	if err != nil {
		panic(err)
	}
	objetos := []string{}
	for _, f := range r.FatosFinais {
		objetos = append(objetos, f.Objeto)
	}
	const (
		largura     = 860
		margemEsq   = 130
		topo        = 96
		alturaLinha = 74
	)
	larguraCelula := (largura - margemEsq - 30) / len(objetos)
	altura := topo + len(r.Personagens)*alturaLinha + 64
	cores := map[string]string{"verdadeira": "#3f7d4e", "falsa": "#b03a30", "desconhecida": "#6e6257"}
	simbolos := map[string]string{"verdadeira": "✓", "falsa": "✗ falsa crença", "desconhecida": "? não sabe"}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#2a1a12"/>` + "\n")
	// cortina no topo
	for x := 0; x < largura; x += 36 {
		fmt.Fprintf(&b, `<path d="M%d 0 q18 26 36 0 z" fill="#8e2323"/>`+"\n", x)
	}
	fmt.Fprintf(&b, `<text x="28" y="52" font-family="Georgia,serif" font-size="22" fill="#f6e7c8">ARA 932 · Mapa de crenças — %s</text>`+"\n",
		html.EscapeString(r.Titulo))
	fmt.Fprintf(&b, `<text x="28" y="74" font-family="monospace" font-size="12" fill="#d8b98a">célula = o que o fantoche acredita × onde o objeto realmente está · simulação com personagens fictícios</text>`+"\n")
	for j, obj := range objetos {
		x := margemEsq + j*larguraCelula
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="15" fill="#f6e7c8" text-anchor="middle">%s</text>`+"\n",
			x+larguraCelula/2, topo-10, html.EscapeString(obj))
	}
	for i, p := range r.Personagens {
		y := topo + i*alturaLinha
		fmt.Fprintf(&b, `<circle cx="52" cy="%d" r="17" fill="#e8c39a" stroke="#5a3a22" stroke-width="2"/>`+"\n", y+26)
		fmt.Fprintf(&b, `<circle cx="46" cy="%d" r="2.6" fill="#2a1a12"/><circle cx="58" cy="%d" r="2.6" fill="#2a1a12"/>`+"\n", y+22, y+22)
		fmt.Fprintf(&b, `<path d="M45 %d q7 6 14 0" stroke="#2a1a12" fill="none" stroke-width="2"/>`+"\n", y+32)
		fmt.Fprintf(&b, `<text x="80" y="%d" font-family="Georgia,serif" font-size="17" fill="#f6e7c8">%s</text>`+"\n",
			y+32, html.EscapeString(p.Nome))
		for j, c := range p.Crencas {
			x := margemEsq + j*larguraCelula
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="56" rx="12" fill="%s" stroke="#f6e7c8" stroke-width="1.5"/>`+"\n",
				x+4, y, larguraCelula-8, cores[c.Tipo])
			acredita := c.LocalAcreditado
			if acredita == "" {
				acredita = "não sabe"
			}
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#fff8e7" text-anchor="middle">acredita: %s</text>`+"\n",
				x+larguraCelula/2, y+24, html.EscapeString(acredita))
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#ffe9c4" text-anchor="middle">real: %s · %s</text>`+"\n",
				x+larguraCelula/2, y+44, html.EscapeString(c.LocalReal), simbolos[c.Tipo])
		}
	}
	fmt.Fprintf(&b, `<text x="28" y="%d" font-family="monospace" font-size="12" fill="#d8b98a">resumo: %d verdadeira(s) · %d falsa(s) · %d desconhecida(s) — a previsão de ação segue a crença, não o fato</text>`+"\n",
		altura-22, r.Resumo.CrencasVerdadeiras, r.Resumo.CrencasFalsas, r.Resumo.CrencasDesconhecidas)
	b.WriteString("</svg>\n")
	return b.String()
}
