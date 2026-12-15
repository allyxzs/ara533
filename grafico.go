package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: barras dos minutos de prática da semana de exemplo,
// gerado pelo próprio código, determinístico byte a byte.
func GraficoSVG() string {
	const W, H, base, topo = 820, 460, 380, 70
	max := 0
	for _, d := range SemanaDemo {
		if d.Min > max {
			max = d.Min
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	b.WriteString(`<rect width="820" height="460" fill="#f7f1df"/>` + "\n")
	b.WriteString(`<text x="40" y="42" font-family="Georgia,serif" font-size="24" fill="#2b2118">ARA 533 — minutos de prática na semana</text>` + "\n")
	// pauta decorativa
	for i := 0; i < 5; i++ {
		y := 56 + i*7
		fmt.Fprintf(&b, `<line x1="40" y1="%d" x2="780" y2="%d" stroke="#b9a888" stroke-width="1"/>`+"\n", y, y)
	}
	largura, passo, x0 := 64, 102, 56
	for i, d := range SemanaDemo {
		h := 0
		if max > 0 {
			h = d.Min * (base - topo - 30) / max
		}
		x := x0 + i*passo
		cor := "#7a4a21"
		if d.Min == 0 {
			cor = "#cbbfa3"
			h = 3
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="4" fill="%s"/>`+"\n", x, base-h, largura, h, cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="#2b2118">%d min</text>`+"\n", x+largura/2, base-h-8, d.Min)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="#2b2118">%s</text>`+"\n", x+largura/2, base+24, d.Dia)
	}
	fmt.Fprintf(&b, `<line x1="40" y1="%d" x2="780" y2="%d" stroke="#2b2118" stroke-width="2"/>`+"\n", base, base)
	b.WriteString(`<text x="40" y="438" font-family="Georgia,serif" font-size="14" fill="#6b5b45">Semana de exemplo local · total 200 min · meta 150 min (30 min × 5 dias)</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
