package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha, de forma determinística, as etiquetas da demo por
// categoria e os achados por severidade — como o quadro da portaria visto
// de frente, com ganchos numerados. Byte a byte igual a cada geração.
func graficoSVG() string {
	rel := relatorioDemo()
	cats := []struct {
		nome string
		n    int
		cor  string
	}{
		{"chaves privadas (não abertas)", rel.Resumo.Privadas, "#7a4a21"},
		{"chaves públicas", rel.Resumo.Publicas, "#2e6b4f"},
		{"certificados públicos", rel.Resumo.Certificados, "#31597a"},
		{"segredos potenciais (não abertos)", rel.Resumo.Segredos, "#8a3324"},
		{"arquivos SSH (não lidos)", rel.Resumo.Total - rel.Resumo.Privadas - rel.Resumo.Publicas - rel.Resumo.Certificados - rel.Resumo.Segredos, "#6b6257"},
	}
	sevs := []struct {
		nome string
		n    int
		cor  string
	}{
		{"críticos", rel.Resumo.Criticos, "#b3261e"},
		{"altos", rel.Resumo.Altos, "#c05621"},
		{"avisos", rel.Resumo.Avisos, "#b7791f"},
		{"infos", rel.Resumo.Infos, "#31597a"},
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#f4ecd9"/>` + "\n")
	b.WriteString(`<rect x="24" y="24" width="772" height="412" fill="#5b3a1e"/>` + "\n")
	b.WriteString(`<rect x="36" y="36" width="748" height="388" fill="#6f4725"/>` + "\n")
	fmt.Fprintf(&b, `<text x="60" y="78" font-family="Georgia,serif" font-size="26" fill="#f4ecd9">ARA 456 Chaveiro — quadro da demo</text>`+"\n")
	fmt.Fprintf(&b, `<text x="60" y="102" font-family="monospace" font-size="13" fill="#e8d9b8">%d etiquetas · referência %s · só metadados, chave privada nunca aberta</text>`+"\n",
		rel.Resumo.Total, html.EscapeString(rel.Referencia))
	// Ganchos numerados da fileira de cima.
	for i := 0; i < rel.Resumo.Total; i++ {
		x := 72 + i*58
		fmt.Fprintf(&b, `<circle cx="%d" cy="132" r="11" fill="none" stroke="#d9b45b" stroke-width="3"/>`+"\n", x)
		fmt.Fprintf(&b, `<text x="%d" y="137" text-anchor="middle" font-family="monospace" font-size="11" fill="#f4ecd9">%d</text>`+"\n", x, i+1)
	}
	y := 176
	for _, c := range cats {
		fmt.Fprintf(&b, `<text x="60" y="%d" font-family="monospace" font-size="13" fill="#f4ecd9">%s</text>`+"\n", y, html.EscapeString(c.nome))
		fmt.Fprintf(&b, `<rect x="430" y="%d" width="%d" height="16" fill="%s"/>`+"\n", y-13, c.n*52, c.cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#f4ecd9">%d</text>`+"\n", 438+c.n*52, y, c.n)
		y += 30
	}
	y += 14
	fmt.Fprintf(&b, `<text x="60" y="%d" font-family="Georgia,serif" font-size="18" fill="#f4ecd9">Livro de ocorrências</text>`+"\n", y)
	y += 28
	for _, s := range sevs {
		fmt.Fprintf(&b, `<text x="60" y="%d" font-family="monospace" font-size="13" fill="#f4ecd9">%s</text>`+"\n", y, html.EscapeString(s.nome))
		fmt.Fprintf(&b, `<rect x="430" y="%d" width="%d" height="16" fill="%s"/>`+"\n", y-13, s.n*52, s.cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#f4ecd9">%d</text>`+"\n", 438+s.n*52, y, s.n)
		y += 26
	}
	b.WriteString("</svg>\n")
	return b.String()
}
