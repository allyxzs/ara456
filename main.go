package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const ajuda = `ARA 456 Chaveiro — cada chave no seu gancho, nenhum segredo na etiqueta.

Inventário local de chaves SSH e certificados, SOMENTE metadados
(nome, tipo, idade, permissão, expiração de certificado público).
Chave privada e arquivo que pode guardar segredo nunca são abertos.

Uso:
  bin/ara456 demo [--json]        quadro fictício determinístico
  bin/ara456 scan [pasta] [--json]
                                  inventaria a pasta (padrão: ~/.ssh)
  bin/ara456 serve                quadro da portaria em http://127.0.0.1:4560
  bin/ara456 grafico [caminho]    regenera o SVG (padrão: assets/grafico.svg)
  bin/ara456 help                 esta ajuda
`

func imprimir(rel Relatorio, comoJSON bool) error {
	if comoJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rel)
	}
	fmt.Print(textoRelatorio(rel))
	return nil
}

func rodar(args []string) int {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return 2
	}
	comoJSON := false
	var resto []string
	for _, a := range args[1:] {
		if a == "--json" {
			comoJSON = true
		} else {
			resto = append(resto, a)
		}
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(ajuda)
		return 0
	case "demo":
		if len(resto) > 0 {
			fmt.Fprintln(os.Stderr, "demo não recebe argumentos")
			return 2
		}
		if err := imprimir(relatorioDemo(), comoJSON); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "scan":
		pasta := "~/.ssh"
		if len(resto) == 1 {
			pasta = resto[0]
		} else if len(resto) > 1 {
			fmt.Fprintln(os.Stderr, "scan recebe no máximo uma pasta")
			return 2
		}
		rel, err := escanear(pasta, time.Now().UTC())
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		if err := imprimir(rel, comoJSON); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "serve":
		if len(resto) > 0 || comoJSON {
			fmt.Fprintln(os.Stderr, "serve não recebe argumentos (porta fixa 127.0.0.1:4560)")
			return 2
		}
		if err := servir(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		return 0
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(resto) == 1 {
			caminho = resto[0]
		} else if len(resto) > 1 {
			fmt.Fprintln(os.Stderr, "grafico recebe no máximo um caminho")
			return 2
		}
		if err := os.WriteFile(caminho, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		fmt.Println("gráfico escrito em", caminho)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		return 2
	}
}

func main() { os.Exit(rodar(os.Args[1:])) }
