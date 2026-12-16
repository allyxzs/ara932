package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 932 — Teoria da Mente (teatro de fantoches)
Personagens fictícios que modelam crenças e intenções alheias: quem
vê a mudança atualiza a crença, quem está fora fica com a falsa
crença — e a previsão de ação segue a crença, não o fato.
Simulação local rotulada: não lê mentes nem avalia pessoas reais.

Uso:
  ./bin/ara932 demo                    peça clássica da falsa crença (Lia, Rui e Bia)
  ./bin/ara932 simular cenario.json    encena o roteiro do arquivo (JSON)
  ./bin/ara932 grafico [arquivo]       mapa de crenças em SVG (padrão: stdout)
  ./bin/ara932 serve [--porta N]       teatro web em 127.0.0.1:9320
  ./bin/ara932 --version               versão
  ./bin/ara932 --help                  esta ajuda

Formato do roteiro (veja exemplo/cenario.json):
  {"titulo":"...","fatos_iniciais":[{"objeto":"bolinha","local":"cesta"}],
   "personagens":[{"nome":"Lia","quer":"bolinha"}],
   "presentes_no_inicio":["Lia"],
   "eventos":[{"tipo":"mover","objeto":"bolinha","de":"cesta","para":"caixa",
               "presentes":["Rui"],"descricao":"..."}]}
  Tipos de evento: mover (só presentes veem), mostrar (presentes veem
  o fato), contar (de/para/local_informado — pode ser mentira).
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara932", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "simular":
		if len(args) < 2 {
			return fmt.Errorf("uso: simular cenario.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada CenarioEntrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Simular(entrada)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
