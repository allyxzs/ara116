package main

import (
	"fmt"
	"strings"
)

// graficoSVG determinístico: pontuação das senhas fictícias da demo.
func graficoSVG() string {
	cores := []string{"#f87171", "#fb923c", "#a3e635", "#b6ff3c"}
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"400\" viewBox=\"0 0 820 400\">\n")
	b.WriteString("  <rect width=\"820\" height=\"400\" rx=\"24\" fill=\"#17181c\"/>\n")
	b.WriteString("  <text x=\"48\" y=\"58\" fill=\"#f8fafc\" font-size=\"26\" font-weight=\"bold\" font-family=\"sans-serif\">ARA 116 · Segurança Digital Básica</text>\n")
	b.WriteString("  <text x=\"48\" y=\"86\" fill=\"#a3e635\" font-size=\"15\" font-family=\"sans-serif\">pontuação das senhas fictícias da demonstração (0–100)</text>\n")
	for i, senha := range senhasDemo {
		a := AnalisarSenha(senha)
		y := 116 + i*66
		w := a.Pontos * 380 / 100
		rotulo := senha
		if len([]rune(rotulo)) > 26 {
			rotulo = string([]rune(rotulo)[:25]) + "…"
		}
		b.WriteString(fmt.Sprintf("  <text x=\"48\" y=\"%d\" fill=\"#d4d4d8\" font-size=\"15\" font-family=\"monospace\">%s</text>\n", y+22, rotulo))
		b.WriteString(fmt.Sprintf("  <rect x=\"330\" y=\"%d\" width=\"%d\" height=\"30\" rx=\"15\" fill=\"%s\"/>\n", y, w, cores[i]))
		b.WriteString(fmt.Sprintf("  <text x=\"%d\" y=\"%d\" fill=\"#f8fafc\" font-size=\"18\" font-weight=\"bold\" font-family=\"sans-serif\">%d</text>\n", 342+w, y+22, a.Pontos))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
