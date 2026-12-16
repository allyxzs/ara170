package main

import (
	"strings"
	"testing"
)

func TestFeedbackCompletoNotaAlta(t *testing.T) {
	r, err := Avaliar(entradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.Feedback.Nota < 85 || r.Feedback.Nivel != "exemplar" {
		t.Fatalf("feedback completo devia ser exemplar, veio %d %s", r.Feedback.Nota, r.Feedback.Nivel)
	}
	if !strings.Contains(r.Feedback.Texto, "Marina") || !strings.Contains(r.Feedback.Texto, "Meu pedido") {
		t.Fatalf("texto montado incompleto: %s", r.Feedback.Texto)
	}
}

func TestFeedbackComAbsolutoERotuloPerdeNota(t *testing.T) {
	f := Feedback{Pessoa: "João", Situacao: "na entrega de ontem do relatório mensal",
		Comportamento: "você sempre atrasa porque é desleixado demais",
		Impacto:       "o time inteiro esperou a sua parte", Pedido: "entregar até quinta"}
	av := avaliarFeedback(f)
	if len(av.Alertas) < 2 {
		t.Fatalf("esperava alertas de absoluto e rótulo, veio %v", av.Alertas)
	}
	if av.Nota >= 100 {
		t.Fatalf("nota devia cair, veio %d", av.Nota)
	}
}

func TestFeedbackVazio(t *testing.T) {
	av := avaliarFeedback(Feedback{})
	if av.Nota > 10 || len(av.Dicas) < 4 {
		t.Fatalf("feedback vazio: nota %d dicas %v", av.Nota, av.Dicas)
	}
}

func TestDelegacaoAutonomiaAltaClarezaBaixaRisco(t *testing.T) {
	av, err := avaliarDelegacao(Delegacao{Tarefa: "x", Responsavel: "y", Autonomia: 5, Clareza: 1, Suporte: 2, PrazoDias: 3})
	if err != nil {
		t.Fatal(err)
	}
	if av.Risco != "alto" || len(av.Alertas) == 0 {
		t.Fatalf("risco devia ser alto: %+v", av)
	}
}

func TestDelegacaoInvalida(t *testing.T) {
	if _, err := avaliarDelegacao(Delegacao{Tarefa: "x", Responsavel: "y", Autonomia: 9, Clareza: 3, Suporte: 3}); err == nil {
		t.Fatal("autonomia 9 devia falhar")
	}
	if _, err := avaliarDelegacao(Delegacao{Autonomia: 3, Clareza: 3, Suporte: 3}); err == nil {
		t.Fatal("sem tarefa/responsável devia falhar")
	}
}

func TestConfianca(t *testing.T) {
	c := avaliarConfianca([]Compromisso{{Cumprido: true}, {Cumprido: true}, {Cumprido: false}, {Cumprido: true}})
	if c.Percentual != 75 || c.Cumpridos != 3 {
		t.Fatalf("confiança errada: %+v", c)
	}
	if avaliarConfianca(nil).Total != 0 {
		t.Fatal("sem compromissos devia ser total 0")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não determinística")
	}
	g := graficoSVG()
	if g != graficoSVG() || !strings.Contains(g, "Liderança Essencial") {
		t.Fatal("grafico não determinístico ou sem título")
	}
	if !strings.Contains(rodarDemo(), "Nota geral") {
		t.Fatal("demo sem nota geral")
	}
}
