package main

import "fmt"

// CenarioDemo é a tarefa clássica de falsa crença, encenada com três
// fantoches fictícios: Lia sai, Rui muda a bolinha de lugar (Bia vê),
// e ainda conta uma mentirinha sobre o carrinho. Determinístico e
// offline — data de referência fixa: 2026-12-16.
func CenarioDemo() CenarioEntrada {
	return CenarioEntrada{
		Titulo: "A bolinha da Lia (falsa crença clássica)",
		FatosIniciais: []Fato{
			{Objeto: "bolinha", Local: "cesta"},
			{Objeto: "carrinho", Local: "prateleira"},
		},
		Personagens: []Personagem{
			{Nome: "Lia", Quer: "bolinha"},
			{Nome: "Rui", Quer: "carrinho"},
			{Nome: "Bia", Quer: "bolinha"},
		},
		PresentesNoInicio: []string{"Lia", "Rui", "Bia"},
		Eventos: []Evento{
			{
				Tipo: "mover", Objeto: "bolinha", De: "cesta", Para: "caixa",
				Presentes: []string{"Rui", "Bia"},
				Descricao: "Lia sai do palco; Rui tira a bolinha da cesta e guarda na caixa (Bia vê tudo)",
			},
			{
				Tipo: "contar", Objeto: "carrinho", De: "Rui", Para: "Lia",
				LocalInformado: "caixa",
				Descricao:      "Rui conta a Lia que o carrinho está na caixa (mentirinha: está na prateleira)",
			},
		},
	}
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 932 — Teoria da Mente (teatro de fantoches)")
	fmt.Println(avisoSimulacao)
	fmt.Println()
	fmt.Println("Peça:", r.Titulo)
	fmt.Print("Fatos no palco (o que é verdade):")
	for _, f := range r.FatosFinais {
		fmt.Printf(" %s em %s;", f.Objeto, f.Local)
	}
	fmt.Println()
	fmt.Println()
	fmt.Println("Atos:")
	for _, p := range r.LinhaDoTempo {
		fmt.Printf("  %d. %s\n", p.Numero, p.Descricao)
		for _, e := range p.Efeitos {
			fmt.Printf("     - %s\n", e)
		}
	}
	fmt.Println()
	fmt.Println("Balões de pensamento (crenças) e previsão de ação:")
	for _, p := range r.Personagens {
		fmt.Printf("  %s (quer %s)\n", p.Nome, ouDesconhecido(p.Quer))
		for _, c := range p.Crencas {
			fmt.Printf("    acredita que %s está em %-14s real: %-14s crença %s\n",
				c.Objeto, ouDesconhecido(c.LocalAcreditado), c.LocalReal, c.Tipo)
		}
		fmt.Printf("    previsão: %s\n", p.Previsao.Acao)
		fmt.Printf("    por quê: %s\n", p.Previsao.Explicacao)
	}
	fmt.Println()
	fmt.Printf("resumo: %d crença(s) verdadeira(s), %d falsa(s), %d desconhecida(s); "+
		"previsões: %d acerta(m) o lugar, %d procura(m) no lugar errado\n",
		r.Resumo.CrencasVerdadeiras, r.Resumo.CrencasFalsas, r.Resumo.CrencasDesconhecidas,
		r.Resumo.PrevisoesQueAcertam, r.Resumo.PrevisoesQueErram)
}

func rodarDemo() error {
	r, err := Simular(CenarioDemo())
	if err != nil {
		return err
	}
	imprimirResultado(r)
	return nil
}
