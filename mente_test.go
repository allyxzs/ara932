package main

import (
	"strings"
	"testing"
)

func estadoDe(t *testing.T, r Resultado, nome string) EstadoPersonagem {
	t.Helper()
	for _, p := range r.Personagens {
		if p.Nome == nome {
			return p
		}
	}
	t.Fatalf("personagem %s não encontrado", nome)
	return EstadoPersonagem{}
}

func crencaDe(t *testing.T, p EstadoPersonagem, objeto string) Crenca {
	t.Helper()
	for _, c := range p.Crencas {
		if c.Objeto == objeto {
			return c
		}
	}
	t.Fatalf("%s sem crença sobre %s", p.Nome, objeto)
	return Crenca{}
}

func TestFalsaCrencaClassica(t *testing.T) {
	r, err := Simular(CenarioDemo())
	if err != nil {
		t.Fatal(err)
	}
	lia := estadoDe(t, r, "Lia")
	c := crencaDe(t, lia, "bolinha")
	if c.Tipo != "falsa" || c.LocalAcreditado != "cesta" || c.LocalReal != "caixa" {
		t.Errorf("Lia deveria ter falsa crença cesta×caixa, veio %+v", c)
	}
	// A previsão segue a crença, não o fato: procura na cesta e não acha.
	if lia.Previsao.LocalProcurado != "cesta" || lia.Previsao.VaiEncontrar {
		t.Errorf("previsão da Lia errada: %+v", lia.Previsao)
	}
	if !strings.Contains(lia.Previsao.Explicacao, "falsa crença") {
		t.Errorf("explicação deveria citar falsa crença: %q", lia.Previsao.Explicacao)
	}
}

func TestCrencaVerdadeiraQuemViu(t *testing.T) {
	r, err := Simular(CenarioDemo())
	if err != nil {
		t.Fatal(err)
	}
	bia := estadoDe(t, r, "Bia") // viu a mudança
	c := crencaDe(t, bia, "bolinha")
	if c.Tipo != "verdadeira" || c.LocalAcreditado != "caixa" {
		t.Errorf("Bia deveria acreditar na caixa, veio %+v", c)
	}
	if bia.Previsao.LocalProcurado != "caixa" || !bia.Previsao.VaiEncontrar {
		t.Errorf("previsão da Bia errada: %+v", bia.Previsao)
	}
	rui := estadoDe(t, r, "Rui")
	if rui.Previsao.LocalProcurado != "prateleira" || !rui.Previsao.VaiEncontrar {
		t.Errorf("previsão do Rui errada: %+v", rui.Previsao)
	}
	if r.Resumo.CrencasVerdadeiras != 4 || r.Resumo.CrencasFalsas != 2 || r.Resumo.CrencasDesconhecidas != 0 {
		t.Errorf("resumo inesperado: %+v", r.Resumo)
	}
	if r.Resumo.PrevisoesQueAcertam != 2 || r.Resumo.PrevisoesQueErram != 1 {
		t.Errorf("previsões inesperadas: %+v", r.Resumo)
	}
}

func TestContarMentiraCriaFalsaCrenca(t *testing.T) {
	r, err := Simular(CenarioDemo())
	if err != nil {
		t.Fatal(err)
	}
	c := crencaDe(t, estadoDe(t, r, "Lia"), "carrinho")
	if c.Tipo != "falsa" || c.LocalAcreditado != "caixa" || c.LocalReal != "prateleira" {
		t.Errorf("mentirinha do Rui deveria gerar falsa crença, veio %+v", c)
	}
}

func TestMostrarCorrigeCrenca(t *testing.T) {
	c := CenarioDemo()
	c.Eventos = append(c.Eventos, Evento{
		Tipo: "mostrar", Objeto: "bolinha", Presentes: []string{"Lia"},
		Descricao: "mostram a caixa para a Lia",
	})
	r, err := Simular(c)
	if err != nil {
		t.Fatal(err)
	}
	lia := estadoDe(t, r, "Lia")
	if crencaDe(t, lia, "bolinha").Tipo != "verdadeira" {
		t.Errorf("depois de mostrar, a crença da Lia deveria ser verdadeira")
	}
	if lia.Previsao.LocalProcurado != "caixa" || !lia.Previsao.VaiEncontrar {
		t.Errorf("previsão corrigida errada: %+v", lia.Previsao)
	}
}

func TestQuemChegaDepoisNaoSabe(t *testing.T) {
	c := CenarioEntrada{
		Titulo:        "Visita tardia",
		FatosIniciais: []Fato{{Objeto: "chave", Local: "gaveta"}},
		Personagens: []Personagem{
			{Nome: "Ana", Quer: "chave"},
			{Nome: "Theo", Quer: "chave"},
		},
		PresentesNoInicio: []string{"Ana"}, // Theo não estava
	}
	r, err := Simular(c)
	if err != nil {
		t.Fatal(err)
	}
	theo := estadoDe(t, r, "Theo")
	if crencaDe(t, theo, "chave").Tipo != "desconhecida" {
		t.Errorf("Theo deveria não saber onde está a chave")
	}
	if theo.Previsao.LocalProcurado != "" || !strings.Contains(theo.Previsao.Acao, "não sabe") {
		t.Errorf("previsão de quem não sabe errada: %+v", theo.Previsao)
	}
	if r.Resumo.CrencasDesconhecidas != 1 {
		t.Errorf("resumo: %+v", r.Resumo)
	}
}

func TestSemDesejoSemPrevisao(t *testing.T) {
	c := CenarioEntrada{
		FatosIniciais:     []Fato{{Objeto: "livro", Local: "estante"}},
		Personagens:       []Personagem{{Nome: "Nina"}},
		PresentesNoInicio: []string{"Nina"},
	}
	r, err := Simular(c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Personagens[0].Previsao.Acao, "não declarou desejo") {
		t.Errorf("previsão inesperada: %+v", r.Personagens[0].Previsao)
	}
}

func TestValidacoes(t *testing.T) {
	base := CenarioDemo()
	casos := map[string]func(*CenarioEntrada){
		"sem personagens": func(c *CenarioEntrada) { c.Personagens = nil },
		"sem objetos":     func(c *CenarioEntrada) { c.FatosIniciais = nil },
		"objeto repetido": func(c *CenarioEntrada) {
			c.FatosIniciais = append(c.FatosIniciais, Fato{Objeto: "bolinha", Local: "mesa"})
		},
		"personagem repetido": func(c *CenarioEntrada) {
			c.Personagens = append(c.Personagens, Personagem{Nome: "Lia"})
		},
		"desejo desconhecido": func(c *CenarioEntrada) { c.Personagens[0].Quer = "tesouro" },
		"presente desconhecido": func(c *CenarioEntrada) {
			c.PresentesNoInicio = []string{"Fantasma"}
		},
		"mover de local errado": func(c *CenarioEntrada) { c.Eventos[0].De = "telhado" },
		"mover sem destino":     func(c *CenarioEntrada) { c.Eventos[0].Para = "" },
		"contar para si mesmo":  func(c *CenarioEntrada) { c.Eventos[1].Para = "Rui" },
		"contar sem local":      func(c *CenarioEntrada) { c.Eventos[1].LocalInformado = "" },
		"tipo desconhecido":     func(c *CenarioEntrada) { c.Eventos[0].Tipo = "teleportar" },
		"objeto do evento desconhecido": func(c *CenarioEntrada) {
			c.Eventos[0].Objeto = "dragao"
		},
	}
	for nome, mutar := range casos {
		c := base
		// cópias profundas das fatias que os casos mexem
		c.FatosIniciais = append([]Fato{}, base.FatosIniciais...)
		c.Personagens = append([]Personagem{}, base.Personagens...)
		c.PresentesNoInicio = append([]string{}, base.PresentesNoInicio...)
		c.Eventos = append([]Evento{}, base.Eventos...)
		mutar(&c)
		if _, err := Simular(c); err == nil {
			t.Errorf("%s: esperava erro, veio nil", nome)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, err := Simular(CenarioDemo())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Simular(CenarioDemo())
	if err != nil {
		t.Fatal(err)
	}
	if a.Titulo != b.Titulo || a.Resumo != b.Resumo || len(a.LinhaDoTempo) != 2 {
		t.Errorf("demo não determinística: %+v × %+v", a.Resumo, b.Resumo)
	}
	if !a.Simulacao || !strings.Contains(a.Aviso, "fictícios") {
		t.Errorf("demo precisa do rótulo de simulação: %+v", a.Aviso)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := GraficoSVG(), GraficoSVG()
	if g1 != g2 {
		t.Error("grafico.svg não é determinístico")
	}
	for _, trecho := range []string{"<svg", "Lia", "falsa crença", "acredita: cesta", "real: caixa"} {
		if !strings.Contains(g1, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}
