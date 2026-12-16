package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 170 — Liderança Essencial
Feedback SBI, delegação com autonomia na medida e confiança por combinados.

Uso:
  ara170 demo                     demonstração determinística offline
  ara170 avaliar <arquivo.json>   avalia feedback + delegações + compromissos (JSON)
  ara170 grafico [arquivo]        gráfico SVG da demo (padrão: assets/grafico.svg)
  ara170 serve [porta]            interface web em http://127.0.0.1:1700
  ara170 --version                mostra a versão
  ara170 --help                   esta ajuda

Tudo local e privado: servidor só em 127.0.0.1, sem rede externa, sem telemetria.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 170 Liderança Essencial %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "avaliar":
		if err := comandoAvaliar(args[1:]); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 1700
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func comandoAvaliar(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("informe o arquivo JSON (ex.: exemplo/plano-exemplo.json)")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	var e Entrada
	if err := json.Unmarshal(dados, &e); err != nil {
		return fmt.Errorf("JSON inválido: %w", err)
	}
	res, err := Avaliar(e)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
