package main

import (
	"fmt"
	"strings"
)

// Núcleo do ARA 170 — Liderança Essencial.
// Feedback no modelo SBI (Situação, Comportamento, Impacto) + pedido,
// plano de delegação com autonomia/clareza/suporte e termômetro de
// confiança a partir de compromissos cumpridos. Só stdlib, offline.

type Feedback struct {
	Pessoa        string `json:"pessoa"`
	Situacao      string `json:"situacao"`
	Comportamento string `json:"comportamento"`
	Impacto       string `json:"impacto"`
	Pedido        string `json:"pedido"`
}

type Delegacao struct {
	Tarefa      string `json:"tarefa"`
	Responsavel string `json:"responsavel"`
	Autonomia   int    `json:"autonomia"` // 1..5
	Clareza     int    `json:"clareza"`   // 1..5
	Suporte     int    `json:"suporte"`   // 1..5
	PrazoDias   int    `json:"prazo_dias"`
}

type Compromisso struct {
	Descricao string `json:"descricao"`
	Cumprido  bool   `json:"cumprido"`
}

type Entrada struct {
	Feedback     Feedback      `json:"feedback"`
	Delegacoes   []Delegacao   `json:"delegacoes"`
	Compromissos []Compromisso `json:"compromissos"`
}

type AvalFeedback struct {
	Nota    int      `json:"nota"`
	Nivel   string   `json:"nivel"`
	Texto   string   `json:"texto_montado"`
	Alertas []string `json:"alertas"`
	Dicas   []string `json:"dicas"`
}

type AvalDelegacao struct {
	Tarefa      string   `json:"tarefa"`
	Responsavel string   `json:"responsavel"`
	Nota        int      `json:"nota"`
	Risco       string   `json:"risco"`
	Checkins    string   `json:"checkins_sugeridos"`
	Alertas     []string `json:"alertas"`
}

type Confianca struct {
	Total      int    `json:"total"`
	Cumpridos  int    `json:"cumpridos"`
	Percentual int    `json:"percentual"`
	Leitura    string `json:"leitura"`
}

type Resultado struct {
	Feedback    AvalFeedback    `json:"feedback"`
	Delegacoes  []AvalDelegacao `json:"delegacoes"`
	NotaDelegar int             `json:"nota_delegacao"`
	Confianca   Confianca       `json:"confianca"`
	NotaGeral   int             `json:"nota_geral"`
	Resumo      string          `json:"resumo"`
}

var absolutos = []string{"sempre", "nunca", "toda vez", "ninguém", "todo mundo"}
var rotulos = []string{"preguiçoso", "incompetente", "desleixado", "irresponsável", "difícil", "lento"}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func pontosCampo(texto string, minimo, maximo int) int {
	n := len([]rune(strings.TrimSpace(texto)))
	if n == 0 {
		return 0
	}
	if n >= minimo {
		return maximo
	}
	return maximo * n / minimo
}

func avaliarFeedback(f Feedback) AvalFeedback {
	alertas := []string{}
	dicas := []string{}
	nota := pontosCampo(f.Situacao, 20, 25) + pontosCampo(f.Comportamento, 20, 25) +
		pontosCampo(f.Impacto, 15, 25) + pontosCampo(f.Pedido, 10, 15)
	tom := 10
	junto := strings.ToLower(f.Situacao + " " + f.Comportamento + " " + f.Impacto + " " + f.Pedido)
	for _, a := range absolutos {
		if strings.Contains(junto, a) {
			tom -= 4
			alertas = append(alertas, fmt.Sprintf("absoluto %q generaliza — troque pelo fato concreto", a))
		}
	}
	for _, r := range rotulos {
		if strings.Contains(junto, r) {
			tom -= 5
			alertas = append(alertas, fmt.Sprintf("rótulo %q ataca a pessoa, não o comportamento", r))
		}
	}
	nota += clamp(tom, 0, 10)
	if strings.TrimSpace(f.Situacao) == "" {
		dicas = append(dicas, "abra com a situação: quando e onde aconteceu")
	}
	if strings.TrimSpace(f.Comportamento) == "" {
		dicas = append(dicas, "descreva o comportamento observável, sem interpretar intenção")
	}
	if strings.TrimSpace(f.Impacto) == "" {
		dicas = append(dicas, "diga o impacto concreto no trabalho ou nas pessoas")
	}
	if strings.TrimSpace(f.Pedido) == "" {
		dicas = append(dicas, "feche com um pedido claro e combinável")
	}
	if len(dicas) == 0 {
		dicas = append(dicas, "estrutura SBI completa — ouça a resposta antes de concluir")
	}
	nivel := "frágil"
	switch {
	case nota >= 85:
		nivel = "exemplar"
	case nota >= 65:
		nivel = "sólido"
	case nota >= 40:
		nivel = "em construção"
	}
	pessoa := strings.TrimSpace(f.Pessoa)
	if pessoa == "" {
		pessoa = "colega"
	}
	texto := fmt.Sprintf("%s, na situação em que %s, quando você %s, o impacto foi %s. Meu pedido: %s.",
		pessoa, limpa(f.Situacao), limpa(f.Comportamento), limpa(f.Impacto), limpa(f.Pedido))
	return AvalFeedback{Nota: clamp(nota, 0, 100), Nivel: nivel, Texto: texto, Alertas: alertas, Dicas: dicas}
}

func limpa(s string) string {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "."))
	if s == "" {
		return "…"
	}
	return s
}

func avaliarDelegacao(d Delegacao) (AvalDelegacao, error) {
	if strings.TrimSpace(d.Tarefa) == "" || strings.TrimSpace(d.Responsavel) == "" {
		return AvalDelegacao{}, fmt.Errorf("delegação precisa de tarefa e responsável")
	}
	for nome, v := range map[string]int{"autonomia": d.Autonomia, "clareza": d.Clareza, "suporte": d.Suporte} {
		if v < 1 || v > 5 {
			return AvalDelegacao{}, fmt.Errorf("%s deve ficar entre 1 e 5 (veio %d)", nome, v)
		}
	}
	if d.PrazoDias < 0 {
		return AvalDelegacao{}, fmt.Errorf("prazo_dias não pode ser negativo")
	}
	alertas := []string{}
	nota := d.Clareza*11 + d.Suporte*7 // até 90
	if d.PrazoDias > 0 {
		nota += 10
	} else {
		alertas = append(alertas, "sem prazo combinado, a tarefa vira 'quando der'")
	}
	// Autonomia alta com clareza baixa é o risco clássico do iniciante.
	if d.Autonomia >= 4 && d.Clareza <= 2 {
		nota -= 25
		alertas = append(alertas, "autonomia alta com clareza baixa: risco de retrabalho e frustração")
	}
	if d.Autonomia <= 2 && d.Suporte <= 2 {
		nota -= 10
		alertas = append(alertas, "pouca autonomia e pouco suporte: a pessoa fica travada esperando você")
	}
	if d.Clareza <= 2 {
		alertas = append(alertas, "defina o que é 'pronto' com um exemplo ou critério verificável")
	}
	nota = clamp(nota, 0, 100)
	risco, checkins := "baixo", "um check-in no meio do prazo e um na entrega"
	switch {
	case nota < 45:
		risco, checkins = "alto", "check-ins curtos a cada 2 dias até a clareza subir"
	case nota < 70:
		risco, checkins = "médio", "check-in semanal com pauta de bloqueios"
	}
	return AvalDelegacao{Tarefa: d.Tarefa, Responsavel: d.Responsavel, Nota: nota,
		Risco: risco, Checkins: checkins, Alertas: alertas}, nil
}

func avaliarConfianca(cs []Compromisso) Confianca {
	c := Confianca{Total: len(cs)}
	for _, x := range cs {
		if x.Cumprido {
			c.Cumpridos++
		}
	}
	if c.Total > 0 {
		c.Percentual = c.Cumpridos * 100 / c.Total
	}
	switch {
	case c.Total == 0:
		c.Leitura = "sem compromissos registrados — confiança se constrói cumprindo combinados pequenos"
	case c.Percentual >= 90:
		c.Leitura = "confiança alta: palavra e entrega andam juntas"
	case c.Percentual >= 70:
		c.Leitura = "confiança em construção: renegocie antes de furar o prazo"
	default:
		c.Leitura = "confiança abalada: prometa menos, entregue tudo, avise cedo"
	}
	return c
}

func Avaliar(e Entrada) (Resultado, error) {
	fb := avaliarFeedback(e.Feedback)
	avs := []AvalDelegacao{}
	soma := 0
	for _, d := range e.Delegacoes {
		av, err := avaliarDelegacao(d)
		if err != nil {
			return Resultado{}, err
		}
		avs = append(avs, av)
		soma += av.Nota
	}
	notaDel := 0
	if len(avs) > 0 {
		notaDel = soma / len(avs)
	}
	conf := avaliarConfianca(e.Compromissos)
	geral := fb.Nota
	partes := 1
	if len(avs) > 0 {
		geral += notaDel
		partes++
	}
	if conf.Total > 0 {
		geral += conf.Percentual
		partes++
	}
	geral /= partes
	return Resultado{
		Feedback: fb, Delegacoes: avs, NotaDelegar: notaDel, Confianca: conf,
		NotaGeral: geral,
		Resumo: fmt.Sprintf("feedback %d/100 (%s) · delegação %d/100 · confiança %d%% · geral %d/100",
			fb.Nota, fb.Nivel, notaDel, conf.Percentual, geral),
	}, nil
}
