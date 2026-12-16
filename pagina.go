package main

// Página do teatro de fantoches: boca de cena de madeira, cortinas
// vermelhas nas laterais, tábuas do palco, fantoches pendurados por
// fios e um balão de pensamento de formato diferente para cada
// personagem (nuvem, oval, estrela). Os dados vêm da API local
// (/api/demo ou POST /api/simular) — sem CDN, sem rede externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 932 — Teatro de Fantoches · Teoria da Mente</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;background:#1d110a;color:#f6e7c8;font-family:Georgia,'Times New Roman',serif;
    background-image:radial-gradient(circle at 50% -10%,#3a2415 0,transparent 60%)}
  .teatro{max-width:1020px;margin:26px auto;padding:0 0 26px;border:8px solid #5a3a22;border-radius:14px;
    background:#2a1a12;box-shadow:0 20px 55px rgba(0,0,0,.6),inset 0 0 0 2px #c9a45c;overflow:hidden}
  .frontao{text-align:center;padding:18px 20px 10px;border-bottom:3px solid #c9a45c;
    background:linear-gradient(180deg,#4a2c18,#3a2113)}
  .frontao h1{margin:0;font-size:29px;letter-spacing:2px;text-transform:uppercase}
  .frontao p{margin:6px 0 0;font-style:italic;color:#e3c491}
  .aviso{font-family:ui-monospace,Menlo,monospace;font-size:12.5px;color:#ffd9a0;
    background:rgba(201,164,92,.13);border:1px dashed #c9a45c;border-radius:6px;
    padding:8px 12px;margin:14px 22px 0}
  .palco{position:relative;margin:16px 22px 0;border:4px solid #3a2113;border-radius:8px;overflow:hidden;
    background:linear-gradient(180deg,#241610 0,#2e1c11 62%,#4a2c18 62.2%,#5a3a22 100%)}
  .cortina{position:absolute;top:0;bottom:0;width:74px;z-index:3;pointer-events:none;
    background:repeating-linear-gradient(90deg,#7d1d1d 0 12px,#a52a2a 12px 22px,#6d1818 22px 34px);
    box-shadow:inset -14px 0 22px rgba(0,0,0,.55)}
  .cortina.esq{left:0;border-radius:0 0 46px 0}
  .cortina.dir{right:0;transform:scaleX(-1);border-radius:0 0 46px 0}
  .bambolina{position:absolute;top:0;left:0;right:0;height:34px;z-index:3;pointer-events:none;
    background:repeating-linear-gradient(90deg,#7d1d1d 0 14px,#a52a2a 14px 26px,#6d1818 26px 40px);
    border-bottom:4px solid #c9a45c;border-radius:0 0 50% 50%/0 0 18px 18px}
  .fantoches{display:flex;justify-content:space-evenly;align-items:flex-end;gap:8px;
    padding:52px 84px 0;min-height:330px}
  .fantoche{width:240px;text-align:center;position:relative}
  .fio{width:2px;height:44px;margin:0 auto;background:repeating-linear-gradient(180deg,#d8b98a 0 5px,transparent 5px 9px)}
  .balao{min-height:92px;margin:0 auto 8px;padding:14px 16px;color:#2a1a12;font-size:14.5px;
    display:flex;align-items:center;justify-content:center;text-align:center;line-height:1.35}
  .balao.nuvem{background:#fff8e7;border-radius:48% 52% 55% 45%/58% 60% 40% 42%;
    box-shadow:0 4px 0 rgba(0,0,0,.25)}
  .balao.oval{background:#eaf2e2;border-radius:50%;border:2px solid #3f7d4e}
  .balao.estrela{background:#fdeec9;padding:24px 30px;
    clip-path:polygon(50% 0,61% 12%,76% 5%,79% 20%,94% 20%,90% 35%,100% 46%,90% 56%,96% 72%,81% 74%,80% 90%,65% 84%,52% 98%,40% 85%,25% 93%,22% 77%,6% 78%,11% 62%,0 50%,11% 39%,5% 24%,20% 23%,21% 7%,36% 14%)}
  .balao.quadrado{background:#e8eef7;border:2px dashed #2e6f8e;border-radius:6px}
  .balao b{color:#8e2323}
  .cabeca{width:74px;height:74px;margin:0 auto;border-radius:50%;background:#e8c39a;
    border:3px solid #5a3a22;position:relative;box-shadow:inset -8px -10px 0 rgba(0,0,0,.12)}
  .cabeca::before{content:"";position:absolute;left:16px;top:26px;width:8px;height:10px;border-radius:50%;
    background:#2a1a12;box-shadow:26px 0 0 #2a1a12}
  .cabeca::after{content:"";position:absolute;left:24px;top:44px;width:22px;height:12px;
    border-bottom:4px solid #2a1a12;border-radius:0 0 22px 22px}
  .cabelo{position:absolute;left:-4px;right:-4px;top:-8px;height:30px;border-radius:50% 50% 40% 40%}
  .corpo{width:96px;height:86px;margin:-6px auto 0;border-radius:44px 44px 10px 10px;
    border:3px solid rgba(0,0,0,.35);box-shadow:inset 0 -16px 0 rgba(0,0,0,.22)}
  .nome{font-size:19px;letter-spacing:1px;margin-top:8px}
  .quer{font-family:ui-monospace,monospace;font-size:12px;color:#e3c491}
  .chao{height:44px;background:repeating-linear-gradient(90deg,#5a3a22 0 88px,#4a2c18 88px 92px);
    border-top:4px solid #3a2113}
  .atos{margin:18px 22px 0}
  .atos h2,.roteiro h2{letter-spacing:2px;text-transform:uppercase;font-size:15px;color:#c9a45c;margin:0 0 8px}
  .atos ol{margin:0;padding-left:22px;line-height:1.55}
  .atos li{margin:6px 0}
  .atos .efeito{font-family:ui-monospace,monospace;font-size:12.5px;color:#d8b98a}
  .previsoes{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:12px;margin:16px 22px 0}
  .placa{background:#f6e7c8;color:#2a1a12;border:3px solid #5a3a22;border-radius:8px;padding:12px 14px;
    box-shadow:0 6px 0 rgba(0,0,0,.3)}
  .placa h3{margin:0 0 6px;font-size:16px}
  .placa p{margin:4px 0;font-size:14px;line-height:1.4}
  .placa .selo{font-family:ui-monospace,monospace;font-size:11.5px;font-weight:bold;letter-spacing:1px}
  .selo.ok{color:#2f6b3c}.selo.erro{color:#a52a2a}
  .resumo{margin:16px 22px 0;font-family:ui-monospace,monospace;font-size:13.5px;color:#e3c491}
  .roteiro{margin:22px 22px 0}
  textarea{width:100%;min-height:210px;background:#170d07;color:#f0dcb4;border:1px solid #5a3a22;
    border-radius:6px;font-family:ui-monospace,monospace;font-size:12.5px;padding:10px}
  button{margin-top:10px;background:#a52a2a;color:#fff8e7;border:2px solid #6d1818;border-radius:6px;
    font-family:Georgia,serif;font-size:16px;letter-spacing:1px;padding:9px 22px;cursor:pointer}
  button:hover{background:#bf3535}
  .erro{color:#ff9d8f;font-family:ui-monospace,monospace;font-size:13px;margin-top:8px;white-space:pre-wrap}
  footer{margin:22px 22px 0;font-size:12.5px;color:#b98f5f;font-style:italic;text-align:center}
</style>
</head>
<body>
<div class="teatro">
  <div class="frontao">
    <h1>🎭 Teatro de Fantoches · ARA 932</h1>
    <p>Teoria da Mente — cada fantoche acredita numa coisa; a ação segue a crença, não o fato.</p>
  </div>
  <div class="aviso">SIMULAÇÃO rotulada: modelo de brinquedo com personagens fictícios.
    Não lê mentes, não avalia pessoas reais e não diagnostica ninguém. Tudo roda só nesta máquina.</div>
  <div class="palco">
    <div class="bambolina"></div>
    <div class="cortina esq"></div>
    <div class="cortina dir"></div>
    <div class="fantoches" id="fantoches"></div>
    <div class="chao"></div>
  </div>
  <div class="atos"><h2>Os atos da peça</h2><ol id="atos"></ol></div>
  <div class="previsoes" id="previsoes"></div>
  <div class="resumo" id="resumo"></div>
  <div class="roteiro">
    <h2>Escreva seu roteiro (JSON) e encene</h2>
    <textarea id="entrada" spellcheck="false"></textarea>
    <button id="encenar" type="button">Levantar a cortina (simular)</button>
    <div class="erro" id="erro"></div>
  </div>
  <footer>ARA 932 · Teoria da Mente · 127.0.0.1:9320 · sem rede externa, sem telemetria</footer>
</div>
<script>
var formatos = ["nuvem", "oval", "estrela", "quadrado"];
var coresRoupa = ["#b03a30", "#2e6f8e", "#3f7d4e", "#b07d2b", "#6b4a8e"];
var coresCabelo = ["#5a3a22", "#2a1a12", "#b07d2b", "#8e8e8e", "#a52a2a"];

function esc(s) {
  return String(s == null ? "" : s).replace(/[&<>"']/g, function (c) {
    return {"&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"}[c];
  });
}

function balaoDe(p) {
  var partes = [];
  p.crencas.forEach(function (c) {
    if (c.tipo === "desconhecida") {
      partes.push("não sei onde está <b>" + esc(c.objeto) + "</b>…");
    } else {
      partes.push(esc(c.objeto) + " está em <b>" + esc(c.local_acreditado) + "</b>");
    }
  });
  return "💭 " + partes.join(" · ");
}

function render(r) {
  var palco = document.getElementById("fantoches");
  palco.innerHTML = r.personagens.map(function (p, i) {
    return '<div class="fantoche">' +
      '<div class="balao ' + formatos[i % formatos.length] + '"><span>' + balaoDe(p) + "</span></div>" +
      '<div class="fio"></div>' +
      '<div class="cabeca"><div class="cabelo" style="background:' + coresCabelo[i % coresCabelo.length] + '"></div></div>' +
      '<div class="corpo" style="background:' + coresRoupa[i % coresRoupa.length] + '"></div>' +
      '<div class="nome">' + esc(p.nome) + "</div>" +
      '<div class="quer">quer: ' + esc(p.quer || "—") + "</div></div>";
  }).join("");
  document.getElementById("atos").innerHTML = r.linha_do_tempo.map(function (passo) {
    var efeitos = passo.efeitos.map(function (e) {
      return '<div class="efeito">– ' + esc(e) + "</div>";
    }).join("");
    return "<li>" + esc(passo.descricao) + efeitos + "</li>";
  }).join("");
  document.getElementById("previsoes").innerHTML = r.personagens.map(function (p) {
    var selo = "";
    if (p.previsao.local_procurado) {
      selo = p.previsao.vai_encontrar
        ? '<span class="selo ok">✓ VAI ENCONTRAR (crença verdadeira)</span>'
        : '<span class="selo erro">✗ NÃO VAI ENCONTRAR (falsa crença)</span>';
    }
    return '<div class="placa"><h3>Previsão — ' + esc(p.nome) + "</h3>" +
      "<p>" + esc(p.previsao.acao) + "</p><p><i>" + esc(p.previsao.explicacao) + "</i></p>" + selo + "</div>";
  }).join("");
  document.getElementById("resumo").textContent =
    "fatos no palco: " + r.fatos_finais.map(function (f) { return f.objeto + " em " + f.local; }).join("; ") +
    " · crenças: " + r.resumo.crencas_verdadeiras + " verdadeira(s), " +
    r.resumo.crencas_falsas + " falsa(s), " + r.resumo.crencas_desconhecidas + " desconhecida(s)";
}

function mostrarErro(msg) { document.getElementById("erro").textContent = msg; }

fetch("/api/demo").then(function (resp) { return resp.json(); }).then(render)
  .catch(function (e) { mostrarErro("não consegui carregar a demo: " + e); });

document.getElementById("encenar").addEventListener("click", function () {
  mostrarErro("");
  var corpo;
  try { corpo = JSON.parse(document.getElementById("entrada").value); }
  catch (e) { mostrarErro("JSON inválido: " + e.message); return; }
  fetch("/api/simular", {method: "POST", headers: {"Content-Type": "application/json"},
    body: JSON.stringify(corpo)})
    .then(function (resp) { return resp.json().then(function (j) { return {ok: resp.ok, j: j}; }); })
    .then(function (r) {
      if (!r.ok) { mostrarErro(r.j.erro || "erro desconhecido"); return; }
      render(r.j);
    })
    .catch(function (e) { mostrarErro("falha ao simular: " + e); });
});

document.getElementById("entrada").value = JSON.stringify({
  titulo: "A bolinha da Lia (falsa crença clássica)",
  fatos_iniciais: [{objeto: "bolinha", local: "cesta"}, {objeto: "carrinho", local: "prateleira"}],
  personagens: [{nome: "Lia", quer: "bolinha"}, {nome: "Rui", quer: "carrinho"}, {nome: "Bia", quer: "bolinha"}],
  presentes_no_inicio: ["Lia", "Rui", "Bia"],
  eventos: [
    {tipo: "mover", objeto: "bolinha", de: "cesta", para: "caixa", presentes: ["Rui", "Bia"],
     descricao: "Lia sai; Rui guarda a bolinha na caixa (Bia vê)"},
    {tipo: "contar", objeto: "carrinho", de: "Rui", para: "Lia", local_informado: "caixa",
     descricao: "Rui conta a Lia que o carrinho está na caixa (mentirinha)"}
  ]
}, null, 2);
</script>
</body>
</html>
`
