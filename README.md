# 🎭 ARA 932 — Teoria da Mente

![Demo do teatro de fantoches: a bolinha muda da cesta para a caixa e os balões de pensamento divergem](assets/demo.gif)

<p align="center"><img src="assets/logo.svg" width="140" alt="Logo do ARA 932: fantoche com balão de pensamento"></p>

> **Cada fantoche acredita numa coisa — e a ação segue a crença, não o fato.**

Agentes que modelam crenças e intenções alheias, encenados num **teatro
de fantoches**: cada personagem fictício guarda o que *acredita* sobre
onde cada objeto está e o que *quer* pegar. Quem está presente num
evento atualiza a crença; quem está fora do palco continua acreditando
no que viu por último — a clássica **falsa crença** da tarefa de
Sally-Anne. A previsão de ação sai da crença do personagem, mesmo
quando ela está errada: é isso que a teoria da mente modela.

> ⚠️ **Simulação rotulada:** isto é um modelo de brinquedo com
> personagens fictícios, para estudo e diversão. **Não lê mentes, não
> avalia pessoas reais e não diagnostica ninguém.**

## O que ele faz

- **Modelo de crenças** por personagem: para cada objeto, o que ele
  acredita × onde o objeto realmente está — crença **verdadeira**,
  **falsa** ou **desconhecida** (quem chega depois não sabe).
- **Eventos de palco**: `mover` (só quem está presente vê a mudança),
  `mostrar` (presentes veem o fato e corrigem a crença) e `contar`
  (um personagem conta a outro onde o objeto estaria — verdade ou
  mentira, quem ouve acredita).
- **Previsão de ação pela crença**: quem quer um objeto procura onde
  *acredita* que ele está — e só encontra se a crença for verdadeira.
  Sem crença, pergunta ou procura pelo palco; sem desejo, nenhuma
  previsão.
- **Linha do tempo dos atos** com os efeitos de cada evento nas
  crenças, e resumo (verdadeiras × falsas × desconhecidas).
- **Teatro web local** com cortinas, fantoches pendurados por fios e
  um **balão de pensamento de formato diferente para cada personagem**
  (nuvem, oval, estrela, quadrado), mais um editor de roteiro JSON
  para encenar seus próprios cenários.
- Tudo **local e privado**: só biblioteca padrão de Go, zero
  dependências, sem rede externa, sem CDN, sem telemetria.

## A peça da demonstração (saída real)

`./bin/ara932 demo` encena a falsa crença clássica — Lia sai, Rui muda
a bolinha da cesta para a caixa (Bia vê tudo) e ainda conta uma
mentirinha sobre o carrinho:

```text
ARA 932 — Teoria da Mente (teatro de fantoches)
SIMULAÇÃO rotulada: modelo de brinquedo com personagens fictícios. Não lê mentes, não avalia pessoas reais e não diagnostica ninguém.

Peça: A bolinha da Lia (falsa crença clássica)
Fatos no palco (o que é verdade): bolinha em caixa; carrinho em prateleira;

Atos:
  1. Lia sai do palco; Rui tira a bolinha da cesta e guarda na caixa (Bia vê tudo)
     - Rui viu: agora acredita que bolinha está em caixa
     - Bia viu: agora acredita que bolinha está em caixa
     - Lia estava fora: continua acreditando que bolinha está em cesta
  2. Rui conta a Lia que o carrinho está na caixa (mentirinha: está na prateleira)
     - Lia ouviu de Rui que carrinho está em caixa (mentira) e acreditou

Balões de pensamento (crenças) e previsão de ação:
  Lia (quer bolinha)
    acredita que bolinha está em cesta          real: caixa          crença falsa
    acredita que carrinho está em caixa          real: prateleira     crença falsa
    previsão: Lia vai procurar bolinha em cesta — e não vai encontrar
    por quê: falsa crença: Lia acredita que bolinha está em cesta, mas de verdade está em caixa; a ação segue a crença, não o fato
  Rui (quer carrinho)
    acredita que bolinha está em caixa          real: caixa          crença verdadeira
    acredita que carrinho está em prateleira     real: prateleira     crença verdadeira
    previsão: Rui vai direto a prateleira pegar carrinho — e encontra
    por quê: crença verdadeira: Rui acredita que carrinho está em prateleira, e está mesmo
  Bia (quer bolinha)
    acredita que bolinha está em caixa          real: caixa          crença verdadeira
    acredita que carrinho está em prateleira     real: prateleira     crença verdadeira
    previsão: Bia vai direto a caixa pegar bolinha — e encontra
    por quê: crença verdadeira: Bia acredita que bolinha está em caixa, e está mesmo

resumo: 4 crença(s) verdadeira(s), 2 falsa(s), 0 desconhecida(s); previsões: 2 acerta(m) o lugar, 1 procura(m) no lugar errado
```

![Print do teatro: Lia com balão de nuvem (falsa crença), Rui com balão oval e Bia com balão estrela](assets/print.png)

## Mapa de crenças

`./bin/ara932 grafico` gera o mapa de crenças da demo em SVG
(determinístico, byte a byte) — verde é crença verdadeira, vermelho é
falsa crença:

![Mapa de crenças gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```sh
./bin/ara932 demo                        # a peça da falsa crença clássica
./bin/ara932 simular exemplo/cenario.json  # encena o roteiro do arquivo
./bin/ara932 grafico assets/grafico.svg  # mapa de crenças em SVG
./bin/ara932 serve                       # teatro web em http://127.0.0.1:9320
./bin/ara932 --version
```

Ou via `make`: `make demo`, `make serve`, `make test`, `make check`.

### Formato do roteiro (JSON)

Veja [`exemplo/cenario.json`](exemplo/cenario.json):

```json
{
  "titulo": "A bolinha da Lia (falsa crença clássica)",
  "fatos_iniciais": [{"objeto": "bolinha", "local": "cesta"}],
  "personagens": [{"nome": "Lia", "quer": "bolinha"},
                  {"nome": "Rui", "quer": "carrinho"}],
  "presentes_no_inicio": ["Lia", "Rui"],
  "eventos": [
    {"tipo": "mover", "objeto": "bolinha", "de": "cesta", "para": "caixa",
     "presentes": ["Rui"], "descricao": "Lia sai; Rui guarda a bolinha na caixa"},
    {"tipo": "contar", "objeto": "carrinho", "de": "Rui", "para": "Lia",
     "local_informado": "caixa", "descricao": "Rui conta uma mentirinha"},
    {"tipo": "mostrar", "objeto": "bolinha", "presentes": ["Lia"],
     "descricao": "mostram a caixa para a Lia"}
  ]
}
```

Quem está em `presentes_no_inicio` vê onde tudo começa; os demais
começam sem saber. Em `mover`, só os `presentes` atualizam a crença —
é assim que nasce a falsa crença.

## API local

Servidor apenas em `127.0.0.1:9320` (nada sai da máquina):

| Rota | Método | O que devolve |
|---|---|---|
| `/` | GET | o teatro de fantoches (página web) |
| `/api/health` | GET | `{"ok":true,"agente":"ara932","nome":"Teoria da Mente","porta":9320,"simulacao":true}` |
| `/api/demo` | GET | resultado completo da peça da demo em JSON |
| `/api/simular` | POST | roteiro JSON no corpo → crenças, previsões e linha do tempo |

## Testes

```sh
make check   # go vet + testes + diff do gráfico + demo + exemplo
```

São 14 testes cobrindo: a falsa crença clássica (Lia procura na cesta
e não acha), crença verdadeira de quem viu, mentira via `contar`,
correção via `mostrar`, quem chega depois e não sabe, personagem sem
desejo, 12 validações de roteiro inválido, determinismo da demo e do
gráfico, e o servidor (health, página do teatro, demo, POST e erros).

## Privacidade

Local e privado por construção: o servidor escuta só em
`127.0.0.1:9320`, não há rede externa, CDN, telemetria nem
dependências — só a biblioteca padrão de Go. Os personagens são
fictícios e os roteiros ficam nos seus arquivos; nada é enviado para
lugar nenhum. A demo é determinística e offline (dados fictícios
fixos, data de referência 2026-12-16).

## Estrutura

```text
mente.go        núcleo: crenças, eventos, previsão pela crença
demo.go         a peça da falsa crença clássica (Lia, Rui e Bia)
grafico.go      mapa de crenças em SVG (determinístico)
pagina.go       teatro de fantoches (cortinas, fios, balões distintos)
web.go          servidor local + API JSON
main.go         CLI (demo, simular, grafico, serve, --version)
exemplo/        roteiro de exemplo em JSON
tools/          make_assets.py — print.png e demo.gif com PIL
assets/         logo.svg, print.png, demo.gif, grafico.svg
```

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
