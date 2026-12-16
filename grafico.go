package main

import "fmt"

// Gráfico SVG determinístico gerado pelo próprio código a partir da demo.
func graficoSVG() string {
	r, _ := Avaliar(entradaDemo())
	barras := []struct {
		rotulo string
		valor  int
		cor    string
	}{
		{"Feedback SBI", r.Feedback.Nota, "#38bdf8"},
		{"Delegação", r.NotaDelegar, "#818cf8"},
		{"Confiança", r.Confianca.Percentual, "#2dd4bf"},
		{"Nota geral", r.NotaGeral, "#e0f2fe"},
	}
	s := `<svg xmlns="http://www.w3.org/2000/svg" width="760" height="360" viewBox="0 0 760 360">` + "\n"
	s += `<rect width="760" height="360" rx="24" fill="#050b18"/>` + "\n"
	s += `<text x="36" y="52" font-family="sans-serif" font-size="26" font-weight="bold" fill="#e0f2fe">ARA 170 · Liderança Essencial</text>` + "\n"
	s += `<text x="36" y="80" font-family="sans-serif" font-size="15" fill="#7dd3fc">demo 2026-12-16 · feedback, delegação e confiança (0–100)</text>` + "\n"
	for i, b := range barras {
		y := 120 + i*56
		larg := b.valor * 46 / 10 // até 460px
		s += fmt.Sprintf(`<text x="36" y="%d" font-family="sans-serif" font-size="16" fill="#cbd5e1">%s</text>`+"\n", y+20, b.rotulo)
		s += fmt.Sprintf(`<rect x="200" y="%d" width="460" height="26" rx="13" fill="#12233d"/>`+"\n", y)
		s += fmt.Sprintf(`<rect x="200" y="%d" width="%d" height="26" rx="13" fill="%s"/>`+"\n", y, larg, b.cor)
		s += fmt.Sprintf(`<text x="676" y="%d" font-family="sans-serif" font-size="20" font-weight="bold" fill="#f0f9ff">%d</text>`+"\n", y+21, b.valor)
	}
	s += "</svg>\n"
	return s
}
