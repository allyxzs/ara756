package main

import (
	"encoding/json"
	"strings"
)

// PaginaHTML é o mapa do tesouro: pergaminho, rota pontilhada, ilhas com
// X por endpoint, bússola e diário de bordo. HTML/CSS/JS inline, offline.
func PaginaHTML() string {
	cat := CatalogoDemo()
	dados, _ := json.Marshal(cat)
	return strings.Replace(paginaModelo, "__CATALOGO__", string(dados), 1)
}

const paginaModelo = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 756 · Explorador de APIs — o mapa do tesouro</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, 'Times New Roman', serif; color:#5d3d17;
         background:#c9a86a; }
  .pergaminho { max-width:1100px; margin:24px auto; padding:30px 38px 34px;
    background: radial-gradient(ellipse at 30% 20%, #f7eac6, #ecd9ab 70%, #ddc084);
    border:3px solid #a97c3f; border-radius:14px;
    box-shadow: inset 0 0 60px rgba(138,90,36,.45), 0 16px 36px rgba(60,40,10,.4); }
  h1 { text-align:center; margin:0; font-size:36px; letter-spacing:.03em; }
  .sub { text-align:center; font-family:monospace; letter-spacing:.18em;
         color:#8a5a24; margin:8px 0 4px; font-size:13.5px; }
  .mapa { position:relative; height:340px; margin-top:14px;
          border:2px dashed #c4a05e; border-radius:10px; overflow:hidden;
          background:
            radial-gradient(ellipse 180px 60px at 18% 62%, #d9bd7f 60%, transparent 61%),
            radial-gradient(ellipse 200px 66px at 50% 38%, #d9bd7f 60%, transparent 61%),
            radial-gradient(ellipse 190px 62px at 82% 58%, #d9bd7f 60%, transparent 61%); }
  .rota { position:absolute; inset:0; width:100%; height:100%; }
  .ilha { position:absolute; transform:translate(-50%,-50%); text-align:center;
          cursor:pointer; background:none; border:none; font-family:monospace; }
  .ilha .xis { display:block; font-size:30px; font-weight:bold; color:#8f1d14;
               line-height:1; text-shadow:1px 1px 0 #f7eac6; }
  .ilha .rotulo { display:block; margin-top:2px; font-size:12.5px; font-weight:bold;
                  color:#33566e; background:rgba(247,234,198,.85);
                  padding:1px 6px; border-radius:4px; }
  .ilha:hover .xis, .ilha.ativa .xis { color:#c22e1f; transform:scale(1.25); }
  .bussola { position:absolute; left:26px; top:18px; width:84px; height:84px;
             border:2px solid #8a5a24; border-radius:50%; }
  .bussola::before { content:"N"; position:absolute; left:50%; top:-22px;
                     transform:translateX(-50%); font-size:18px; }
  .bussola i { position:absolute; left:50%; top:6px; width:0; height:0;
    border-left:8px solid transparent; border-right:8px solid transparent;
    border-bottom:34px solid #8f1d14; transform:translateX(-50%); }
  .bussola b { position:absolute; left:50%; bottom:6px; width:0; height:0;
    border-left:8px solid transparent; border-right:8px solid transparent;
    border-top:34px solid #33566e; transform:translateX(-50%); }
  .navio { position:absolute; left:6%; bottom:16px; font-size:15px;
           font-family:monospace; color:#5d3d17; }
  .colunas { display:grid; grid-template-columns:1fr 1fr; gap:20px; margin-top:20px; }
  .quadro { background:rgba(247,234,198,.75); border:2px solid #a97c3f;
            border-radius:10px; padding:16px 18px; }
  .quadro h2 { margin:0 0 8px; font-size:20px; }
  .quadro label { display:block; font-family:monospace; font-size:13px; margin:8px 0 3px; }
  .quadro input, .quadro textarea { width:100%; padding:8px 10px;
    border:2px solid #a97c3f; border-radius:6px; background:#fffaf0;
    font-family:monospace; font-size:13.5px; color:#5d3d17; }
  .quadro textarea { height:110px; }
  button.acao { margin-top:12px; font-family:monospace; font-size:15px;
    padding:10px 22px; border-radius:8px; border:3px solid #5d3d17; cursor:pointer;
    background:linear-gradient(#e8cf96,#c9a86a); color:#5d3d17;
    box-shadow:0 3px 0 #5d3d17; }
  button.acao:active { transform:translateY(2px); box-shadow:0 1px 0 #5d3d17; }
  pre { background:#3a2a12; color:#f2e2ba; padding:14px 16px; border-radius:8px;
        font-size:13px; overflow-x:auto; white-space:pre-wrap; word-break:break-all; }
  .erros { color:#8f1d14; font-family:monospace; font-size:13.5px; }
  .diario { margin-top:20px; }
  footer { text-align:center; font-family:monospace; font-size:13px;
           color:#8a5a24; padding-bottom:30px; }
  @media (max-width: 840px) { .colunas { grid-template-columns:1fr; } }
</style>
</head>
<body>
  <main class="pergaminho">
    <h1>ARA 756 · Explorador de APIs</h1>
    <p class="sub">ENDPOINTS NAVEGÁVEIS E TESTÁVEIS · X MARCA O ENDPOINT · 127.0.0.1:7560</p>
    <section class="mapa" id="mapa">
      <svg class="rota" viewBox="0 0 1000 340" preserveAspectRatio="none">
        <path d="M80 290 C 180 200, 150 150, 240 150 S 430 230, 520 190 S 760 130, 860 190"
              fill="none" stroke="#8f1d14" stroke-width="3.5"
              stroke-dasharray="2 11" stroke-linecap="round"/>
      </svg>
      <div class="bussola"><i></i><b></b></div>
      <div class="navio">⛵ partida: o seu terminal</div>
    </section>

    <section class="colunas">
      <div class="quadro">
        <h2 id="titulo-endpoint">Escolha uma ilha no mapa</h2>
        <p id="descricao-endpoint">Clique num X para montar a requisição daquele endpoint.
        Nada é chamado de verdade: montar e conferir acontece aqui, localmente.</p>
        <div id="parametros"></div>
        <label for="corpo">corpo (JSON, quando o método pede)</label>
        <textarea id="corpo" placeholder='{"cliente": 3, "itens": [7]}'></textarea>
        <button class="acao" id="btn-montar">🧭 traçar a rota (montar)</button>
        <div class="erros" id="erros"></div>
        <pre id="curl">curl …</pre>
      </div>
      <div class="quadro">
        <h2>Conferir o tesouro (validar resposta)</h2>
        <p>Cole a resposta que a API devolveu e confira contra o schema
        do endpoint escolhido: campo ausente, tipo errado e campo extra.</p>
        <label for="resposta">resposta (JSON)</label>
        <textarea id="resposta">{"id": 7, "nome": "luminária", "preco": "129.90", "estoque": 14, "cor": "preta"}</textarea>
        <button class="acao" id="btn-validar">🗝 conferir o baú</button>
        <div id="problemas"></div>
      </div>
    </section>

    <section class="quadro diario">
      <h2>Diário de bordo (demo)</h2>
      <p id="diario">carregando…</p>
    </section>
  </main>
  <footer>local e privado · sem rede externa · sem telemetria · Go só stdlib</footer>
<script>
  var catalogo = __CATALOGO__;
  var atual = catalogo.endpoints[1];
  var mapa = document.getElementById('mapa');
  var posicoes = [[16,58],[34,36],[52,60],[68,34],[84,56],[60,82]];
  catalogo.endpoints.forEach(function(ep, i) {
    var b = document.createElement('button');
    b.className = 'ilha';
    b.style.left = posicoes[i % posicoes.length][0] + '%';
    b.style.top = posicoes[i % posicoes.length][1] + '%';
    b.innerHTML = '<span class="xis">✕</span><span class="rotulo">'
      + ep.metodo + ' ' + ep.caminho + '</span>';
    b.onclick = function() { escolher(ep, b); };
    mapa.appendChild(b);
    if (ep === atual) b.classList.add('ativa');
  });
  function escolher(ep, botao) {
    atual = ep;
    document.querySelectorAll('.ilha').forEach(function(x){ x.classList.remove('ativa'); });
    if (botao) botao.classList.add('ativa');
    document.getElementById('titulo-endpoint').textContent = ep.metodo + ' ' + ep.caminho;
    document.getElementById('descricao-endpoint').textContent = ep.descricao
      + ' · schema: ' + JSON.stringify(ep.schema);
    var caixa = document.getElementById('parametros');
    caixa.innerHTML = '';
    (ep.parametros || []).forEach(function(p) {
      var rotulo = document.createElement('label');
      rotulo.textContent = p.nome + ' (' + p.local + ', ' + p.tipo
        + (p.obrigatorio ? ', obrigatório' : ', opcional') + ') — ' + (p.descricao || '');
      var campo = document.createElement('input');
      campo.id = 'param-' + p.nome;
      campo.placeholder = p.nome;
      caixa.appendChild(rotulo); caixa.appendChild(campo);
    });
    document.getElementById('corpo').value = ep.corpo_exemplo || '';
  }
  escolher(atual, null);
  document.getElementById('btn-montar').onclick = async function() {
    var valores = {};
    (atual.parametros || []).forEach(function(p) {
      var v = document.getElementById('param-' + p.nome).value;
      if (v) valores[p.nome] = v;
    });
    var r = await fetch('/api/montar', {method:'POST',
      headers:{'Content-Type':'application/json'},
      body: JSON.stringify({metodo: atual.metodo, caminho: atual.caminho,
        valores: valores, corpo: document.getElementById('corpo').value})});
    var d = await r.json();
    document.getElementById('curl').textContent = d.curl || JSON.stringify(d);
    document.getElementById('erros').innerHTML =
      (d.erros || []).map(function(e){ return '⚠ ' + e; }).join('<br>');
  };
  document.getElementById('btn-validar').onclick = async function() {
    var r = await fetch('/api/validar', {method:'POST',
      headers:{'Content-Type':'application/json'},
      body: JSON.stringify({metodo: atual.metodo, caminho: atual.caminho,
        resposta: document.getElementById('resposta').value})});
    var d = await r.json();
    var caixa = document.getElementById('problemas');
    if (!d.problemas || !d.problemas.length) {
      caixa.innerHTML = '<p>🏆 Baú conferido: a resposta bate com o schema.</p>';
    } else {
      caixa.innerHTML = '<ul>' + d.problemas.map(function(p){
        return '<li class="erros">[' + p.tipo + '] ' + p.mensagem + '</li>';
      }).join('') + '</ul>';
    }
  };
  fetch('/api/demo').then(function(r){ return r.json(); }).then(function(d) {
    var h = d.historico;
    document.getElementById('diario').textContent =
      h.total + ' chamadas · ' + h.sucessos + ' sucessos ('
      + h.taxa_sucesso.toFixed(1).replace('.', ',') + '%) · duração média '
      + h.duracao_media_ms.toFixed(1).replace('.', ',') + ' ms · mais lenta: ' + h.mais_lenta;
  });
</script>
</body>
</html>
`
