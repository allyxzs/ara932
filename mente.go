package main

import (
	"fmt"
	"sort"
	"strings"
)

// ARA 932 — Teoria da Mente.
//
// Modelo de brinquedo, rotulado como simulação: personagens fictícios
// guardam crenças sobre onde cada objeto está. Quem está presente num
// evento atualiza a crença; quem está fora continua acreditando no que
// viu por último (a clássica falsa crença). A previsão de ação sai da
// crença do personagem — não do fato — que é o coração da teoria da
// mente. Nada aqui lê mentes nem avalia pessoas reais.

const avisoSimulacao = "SIMULAÇÃO rotulada: modelo de brinquedo com personagens fictícios. " +
	"Não lê mentes, não avalia pessoas reais e não diagnostica ninguém."

// Fato é onde um objeto realmente está no palco.
type Fato struct {
	Objeto string `json:"objeto"`
	Local  string `json:"local"`
}

// Personagem é um fantoche fictício: tem um desejo (o objeto que quer
// pegar) e crenças próprias sobre os objetos.
type Personagem struct {
	Nome string `json:"nome"`
	Quer string `json:"quer"` // objeto desejado; vazio = sem desejo declarado
}

// Evento muda o palco ou as crenças.
//   - "mover":   objeto vai para Para; só quem está em Presentes vê e atualiza a crença.
//   - "mostrar": quem está em Presentes vê onde o objeto realmente está.
//   - "contar":  De conta a Para que o objeto está em LocalInformado
//     (pode ser verdade ou mentira — quem ouve acredita).
type Evento struct {
	Tipo           string   `json:"tipo"`
	Descricao      string   `json:"descricao"`
	Objeto         string   `json:"objeto"`
	De             string   `json:"de,omitempty"`              // mover: local de origem esperado; contar: quem conta
	Para           string   `json:"para,omitempty"`            // mover: novo local; contar: quem ouve
	LocalInformado string   `json:"local_informado,omitempty"` // contar: local dito (certo ou não)
	Presentes      []string `json:"presentes,omitempty"`
}

// CenarioEntrada é o roteiro da peça.
type CenarioEntrada struct {
	Titulo            string       `json:"titulo"`
	FatosIniciais     []Fato       `json:"fatos_iniciais"`
	Personagens       []Personagem `json:"personagens"`
	PresentesNoInicio []string     `json:"presentes_no_inicio"`
	Eventos           []Evento     `json:"eventos"`
}

// Crenca é o que um personagem acredita sobre um objeto, comparado ao fato.
type Crenca struct {
	Objeto          string `json:"objeto"`
	LocalAcreditado string `json:"local_acreditado"` // "" = não sabe
	LocalReal       string `json:"local_real"`
	Tipo            string `json:"tipo"` // verdadeira | falsa | desconhecida
}

// Previsao é a ação prevista a partir da crença (não do fato).
type Previsao struct {
	Objeto         string `json:"objeto,omitempty"`
	LocalProcurado string `json:"local_procurado,omitempty"`
	VaiEncontrar   bool   `json:"vai_encontrar"`
	Acao           string `json:"acao"`
	Explicacao     string `json:"explicacao"`
}

// EstadoPersonagem junta desejo, crenças finais e previsão.
type EstadoPersonagem struct {
	Nome     string   `json:"nome"`
	Quer     string   `json:"quer,omitempty"`
	Crencas  []Crenca `json:"crencas"`
	Previsao Previsao `json:"previsao"`
}

// Passo é um ato da linha do tempo com seus efeitos nas crenças.
type Passo struct {
	Numero    int      `json:"numero"`
	Descricao string   `json:"descricao"`
	Efeitos   []string `json:"efeitos"`
}

// Resumo conta os tipos de crença ao fim da peça.
type Resumo struct {
	CrencasVerdadeiras   int `json:"crencas_verdadeiras"`
	CrencasFalsas        int `json:"crencas_falsas"`
	CrencasDesconhecidas int `json:"crencas_desconhecidas"`
	PrevisoesQueAcertam  int `json:"previsoes_que_acertam"`
	PrevisoesQueErram    int `json:"previsoes_que_erram"`
}

// Resultado é a saída completa da simulação.
type Resultado struct {
	Titulo       string             `json:"titulo"`
	Simulacao    bool               `json:"simulacao"`
	Aviso        string             `json:"aviso"`
	FatosFinais  []Fato             `json:"fatos_finais"`
	Personagens  []EstadoPersonagem `json:"personagens"`
	LinhaDoTempo []Passo            `json:"linha_do_tempo"`
	Resumo       Resumo             `json:"resumo"`
}

// Simular roda o roteiro inteiro e devolve crenças finais e previsões.
func Simular(c CenarioEntrada) (Resultado, error) {
	if len(c.Personagens) == 0 {
		return Resultado{}, fmt.Errorf("cenário sem personagens")
	}
	if len(c.FatosIniciais) == 0 {
		return Resultado{}, fmt.Errorf("cenário sem objetos (fatos_iniciais vazio)")
	}
	fatos := map[string]string{}
	objetos := []string{}
	for _, f := range c.FatosIniciais {
		if strings.TrimSpace(f.Objeto) == "" || strings.TrimSpace(f.Local) == "" {
			return Resultado{}, fmt.Errorf("fato inicial precisa de objeto e local")
		}
		if _, dup := fatos[f.Objeto]; dup {
			return Resultado{}, fmt.Errorf("objeto repetido: %s", f.Objeto)
		}
		fatos[f.Objeto] = f.Local
		objetos = append(objetos, f.Objeto)
	}
	sort.Strings(objetos)

	nomes := map[string]bool{}
	crencas := map[string]map[string]string{} // personagem -> objeto -> local acreditado
	for _, p := range c.Personagens {
		if strings.TrimSpace(p.Nome) == "" {
			return Resultado{}, fmt.Errorf("personagem sem nome")
		}
		if nomes[p.Nome] {
			return Resultado{}, fmt.Errorf("personagem repetido: %s", p.Nome)
		}
		nomes[p.Nome] = true
		if p.Quer != "" {
			if _, ok := fatos[p.Quer]; !ok {
				return Resultado{}, fmt.Errorf("%s quer objeto desconhecido: %s", p.Nome, p.Quer)
			}
		}
		crencas[p.Nome] = map[string]string{}
	}
	checarPresentes := func(presentes []string) error {
		vistos := map[string]bool{}
		for _, nome := range presentes {
			if !nomes[nome] {
				return fmt.Errorf("presente desconhecido: %s", nome)
			}
			if vistos[nome] {
				return fmt.Errorf("presente repetido: %s", nome)
			}
			vistos[nome] = true
		}
		return nil
	}
	if err := checarPresentes(c.PresentesNoInicio); err != nil {
		return Resultado{}, err
	}
	// Quem está no palco no início vê onde tudo está; quem chega depois, não sabe.
	for _, nome := range c.PresentesNoInicio {
		for obj, local := range fatos {
			crencas[nome][obj] = local
		}
	}

	passos := []Passo{}
	for i, ev := range c.Eventos {
		efeitos := []string{}
		if _, ok := fatos[ev.Objeto]; !ok {
			return Resultado{}, fmt.Errorf("evento %d: objeto desconhecido: %s", i+1, ev.Objeto)
		}
		switch ev.Tipo {
		case "mover":
			if ev.Para == "" {
				return Resultado{}, fmt.Errorf("evento %d (mover): falta o novo local em \"para\"", i+1)
			}
			if ev.De != "" && ev.De != fatos[ev.Objeto] {
				return Resultado{}, fmt.Errorf("evento %d (mover): %s está em %q, não em %q",
					i+1, ev.Objeto, fatos[ev.Objeto], ev.De)
			}
			if err := checarPresentes(ev.Presentes); err != nil {
				return Resultado{}, fmt.Errorf("evento %d: %w", i+1, err)
			}
			fatos[ev.Objeto] = ev.Para
			for _, nome := range ev.Presentes {
				crencas[nome][ev.Objeto] = ev.Para
				efeitos = append(efeitos, fmt.Sprintf("%s viu: agora acredita que %s está em %s", nome, ev.Objeto, ev.Para))
			}
			for _, p := range c.Personagens {
				if !contem(ev.Presentes, p.Nome) {
					efeitos = append(efeitos, fmt.Sprintf("%s estava fora: continua acreditando que %s está em %s",
						p.Nome, ev.Objeto, ouDesconhecido(crencas[p.Nome][ev.Objeto])))
				}
			}
		case "mostrar":
			if err := checarPresentes(ev.Presentes); err != nil {
				return Resultado{}, fmt.Errorf("evento %d: %w", i+1, err)
			}
			if len(ev.Presentes) == 0 {
				return Resultado{}, fmt.Errorf("evento %d (mostrar): ninguém presente para ver", i+1)
			}
			for _, nome := range ev.Presentes {
				crencas[nome][ev.Objeto] = fatos[ev.Objeto]
				efeitos = append(efeitos, fmt.Sprintf("%s viu %s em %s e atualizou a crença", nome, ev.Objeto, fatos[ev.Objeto]))
			}
		case "contar":
			if !nomes[ev.De] {
				return Resultado{}, fmt.Errorf("evento %d (contar): quem conta é desconhecido: %s", i+1, ev.De)
			}
			if !nomes[ev.Para] {
				return Resultado{}, fmt.Errorf("evento %d (contar): quem ouve é desconhecido: %s", i+1, ev.Para)
			}
			if ev.De == ev.Para {
				return Resultado{}, fmt.Errorf("evento %d (contar): %s não conta para si mesmo", i+1, ev.De)
			}
			if ev.LocalInformado == "" {
				return Resultado{}, fmt.Errorf("evento %d (contar): falta local_informado", i+1)
			}
			crencas[ev.Para][ev.Objeto] = ev.LocalInformado
			verdade := "verdade"
			if ev.LocalInformado != fatos[ev.Objeto] {
				verdade = "mentira"
			}
			efeitos = append(efeitos, fmt.Sprintf("%s ouviu de %s que %s está em %s (%s) e acreditou",
				ev.Para, ev.De, ev.Objeto, ev.LocalInformado, verdade))
		default:
			return Resultado{}, fmt.Errorf("evento %d: tipo desconhecido %q (use mover, mostrar ou contar)", i+1, ev.Tipo)
		}
		desc := ev.Descricao
		if desc == "" {
			desc = descreverEvento(ev)
		}
		passos = append(passos, Passo{Numero: i + 1, Descricao: desc, Efeitos: efeitos})
	}

	res := Resultado{
		Titulo: c.Titulo, Simulacao: true, Aviso: avisoSimulacao,
		LinhaDoTempo: passos,
	}
	if res.Titulo == "" {
		res.Titulo = "Cenário sem título"
	}
	for _, obj := range objetos {
		res.FatosFinais = append(res.FatosFinais, Fato{Objeto: obj, Local: fatos[obj]})
	}
	for _, p := range c.Personagens {
		estado := EstadoPersonagem{Nome: p.Nome, Quer: p.Quer}
		for _, obj := range objetos {
			acreditado := crencas[p.Nome][obj]
			tipo := "desconhecida"
			switch {
			case acreditado == "":
				res.Resumo.CrencasDesconhecidas++
			case acreditado == fatos[obj]:
				tipo = "verdadeira"
				res.Resumo.CrencasVerdadeiras++
			default:
				tipo = "falsa"
				res.Resumo.CrencasFalsas++
			}
			estado.Crencas = append(estado.Crencas, Crenca{
				Objeto: obj, LocalAcreditado: acreditado, LocalReal: fatos[obj], Tipo: tipo,
			})
		}
		estado.Previsao = prever(p, crencas[p.Nome], fatos)
		if p.Quer != "" && estado.Previsao.LocalProcurado != "" {
			if estado.Previsao.VaiEncontrar {
				res.Resumo.PrevisoesQueAcertam++
			} else {
				res.Resumo.PrevisoesQueErram++
			}
		}
		res.Personagens = append(res.Personagens, estado)
	}
	return res, nil
}

// prever prevê a ação a partir da crença do personagem sobre o objeto
// desejado — mesmo quando a crença está errada. É a tarefa de falsa
// crença: quem não viu a mudança procura no lugar antigo.
func prever(p Personagem, crencas map[string]string, fatos map[string]string) Previsao {
	if p.Quer == "" {
		return Previsao{
			Acao:       fmt.Sprintf("%s não declarou desejo: nenhuma ação prevista", p.Nome),
			Explicacao: "sem desejo declarado, o modelo não prevê procura",
		}
	}
	acreditado := crencas[p.Quer]
	real := fatos[p.Quer]
	if acreditado == "" {
		return Previsao{
			Objeto:     p.Quer,
			Acao:       fmt.Sprintf("%s quer %s, mas não sabe onde está: vai perguntar ou procurar pelo palco", p.Nome, p.Quer),
			Explicacao: fmt.Sprintf("crença desconhecida sobre %s (de verdade está em %s)", p.Quer, real),
		}
	}
	if acreditado == real {
		return Previsao{
			Objeto: p.Quer, LocalProcurado: acreditado, VaiEncontrar: true,
			Acao:       fmt.Sprintf("%s vai direto a %s pegar %s — e encontra", p.Nome, acreditado, p.Quer),
			Explicacao: fmt.Sprintf("crença verdadeira: %s acredita que %s está em %s, e está mesmo", p.Nome, p.Quer, acreditado),
		}
	}
	return Previsao{
		Objeto: p.Quer, LocalProcurado: acreditado, VaiEncontrar: false,
		Acao: fmt.Sprintf("%s vai procurar %s em %s — e não vai encontrar", p.Nome, p.Quer, acreditado),
		Explicacao: fmt.Sprintf("falsa crença: %s acredita que %s está em %s, mas de verdade está em %s; a ação segue a crença, não o fato",
			p.Nome, p.Quer, acreditado, real),
	}
}

func descreverEvento(ev Evento) string {
	switch ev.Tipo {
	case "mover":
		return fmt.Sprintf("%s muda para %s", ev.Objeto, ev.Para)
	case "mostrar":
		return fmt.Sprintf("mostram onde %s está", ev.Objeto)
	case "contar":
		return fmt.Sprintf("%s conta a %s onde %s estaria", ev.De, ev.Para, ev.Objeto)
	}
	return ev.Tipo
}

func contem(lista []string, item string) bool {
	for _, x := range lista {
		if x == item {
			return true
		}
	}
	return false
}

func ouDesconhecido(s string) string {
	if s == "" {
		return "(não sabe onde)"
	}
	return s
}
