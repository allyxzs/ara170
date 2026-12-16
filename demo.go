package main

import "fmt"

// Demo determinística offline — dados fictícios, referência fixa 2026-12-16.
func entradaDemo() Entrada {
	return Entrada{
		Feedback: Feedback{
			Pessoa:        "Marina",
			Situacao:      "na reunião de segunda com o cliente",
			Comportamento: "apresentou os números sem citar a fonte",
			Impacto:       "o cliente questionou a credibilidade do relatório inteiro",
			Pedido:        "citar a fonte em cada número na próxima apresentação",
		},
		Delegacoes: []Delegacao{
			{Tarefa: "relatório semanal de vendas", Responsavel: "Rafael", Autonomia: 3, Clareza: 4, Suporte: 3, PrazoDias: 5},
			{Tarefa: "organizar a pauta da retro", Responsavel: "Beatriz", Autonomia: 5, Clareza: 2, Suporte: 2, PrazoDias: 3},
			{Tarefa: "revisar o onboarding", Responsavel: "Caio", Autonomia: 2, Clareza: 5, Suporte: 4, PrazoDias: 7},
		},
		Compromissos: []Compromisso{
			{Descricao: "enviar a pauta antes da reunião", Cumprido: true},
			{Descricao: "dar retorno da entrevista até sexta", Cumprido: true},
			{Descricao: "revisar o documento do Rafael", Cumprido: true},
			{Descricao: "marcar o 1:1 com a Beatriz", Cumprido: false},
			{Descricao: "compartilhar as metas do trimestre", Cumprido: true},
		},
	}
}

func rodarDemo() string {
	r, _ := Avaliar(entradaDemo())
	s := "ARA 170 — Liderança Essencial · demo offline (referência 2026-12-16, dados fictícios)\n"
	s += fmt.Sprintf("Feedback SBI para Marina: %d/100 (%s)\n  \"%s\"\n", r.Feedback.Nota, r.Feedback.Nivel, r.Feedback.Texto)
	for _, d := range r.Delegacoes {
		s += fmt.Sprintf("Delegação · %s → %s: %d/100 (risco %s; %s)\n", d.Tarefa, d.Responsavel, d.Nota, d.Risco, d.Checkins)
		for _, a := range d.Alertas {
			s += "  ⚠ " + a + "\n"
		}
	}
	s += fmt.Sprintf("Confiança: %d/%d compromissos (%d%%) — %s\n", r.Confianca.Cumpridos, r.Confianca.Total, r.Confianca.Percentual, r.Confianca.Leitura)
	s += fmt.Sprintf("Nota geral de liderança: %d/100\n", r.NotaGeral)
	return s
}
