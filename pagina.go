package main

// UI: dashboard escuro azul, vidro, neon azul-céu. Herói = cartão de
// feedback SBI em três colunas com nota grande; delegação abaixo.
func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 170 — Liderança Essencial</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:#e0f2fe;
background:radial-gradient(900px 500px at 85% -10%,#0c3a5e 0,transparent 60%),
radial-gradient(700px 500px at -10% 110%,#1e1b4b 0,transparent 55%),#050b18;min-height:100vh}
header{max-width:1180px;margin:0 auto;padding:28px 20px 8px;display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{margin:0;font-size:30px}h1 span{color:#38bdf8}.sub{color:#93c5fd;margin:4px 0 0}
nav{display:flex;gap:8px}nav a{color:#bae6fd;text-decoration:none;border:1px solid #38bdf855;
padding:8px 16px;border-radius:999px;background:#ffffff10;backdrop-filter:blur(8px)}
nav a:hover{background:#38bdf833}
main{max-width:1180px;margin:0 auto;padding:16px 20px 44px;display:grid;gap:18px}
.vidro{background:linear-gradient(160deg,#ffffff14,#ffffff06);border:1px solid #7dd3fc33;
border-radius:24px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 18px 40px #0008}
.heroi{display:grid;grid-template-columns:1fr 220px;gap:22px}
@media(max-width:820px){.heroi{grid-template-columns:1fr}}
.sbi{display:grid;grid-template-columns:repeat(3,1fr);gap:12px}
@media(max-width:820px){.sbi{grid-template-columns:1fr}}
label{font-size:12px;letter-spacing:.12em;text-transform:uppercase;color:#7dd3fc}
textarea,input,select{width:100%;margin-top:6px;background:#04101fbb;color:#f0f9ff;
border:1px solid #38bdf844;border-radius:14px;padding:11px;font:inherit}
textarea{min-height:84px;resize:vertical}
.nota{text-align:center;align-self:center}.nota b{font-size:84px;line-height:1;color:#38bdf8;
text-shadow:0 0 34px #38bdf888}.nota p{color:#bae6fd;margin:6px 0}
.barra{height:12px;border-radius:99px;background:#12233d;overflow:hidden}
.barra i{display:block;height:100%;background:linear-gradient(90deg,#0284c7,#38bdf8,#2dd4bf);width:0;transition:width .5s}
button{background:linear-gradient(90deg,#0284c7,#38bdf8);color:#04101f;border:0;font-weight:700;
padding:12px 22px;border-radius:999px;cursor:pointer;font:inherit}
button:hover{filter:brightness(1.15)}
#texto{font-size:19px;line-height:1.55;background:#04101f99;border-left:4px solid #38bdf8;
border-radius:12px;padding:14px 16px}
.grade{display:grid;grid-template-columns:1.2fr .8fr;gap:18px}
@media(max-width:820px){.grade{grid-template-columns:1fr}}
.del{display:grid;grid-template-columns:repeat(3,1fr);gap:12px}
@media(max-width:820px){.del{grid-template-columns:1fr}}
.item{border:1px solid #7dd3fc2a;border-radius:16px;padding:14px;margin-top:12px;background:#ffffff08}
.item b{color:#7dd3fc}.alerta{color:#fbbf24;font-size:14px}
.grande{font-size:56px;font-weight:800;color:#2dd4bf}
</style></head><body>
<header><div><h1>ARA 170 · <span>Liderança Essencial</span></h1>
<p class="sub">feedback, delegação e confiança para iniciantes · 127.0.0.1:1700 · tudo local</p></div>
<nav><a href="#feedback">Feedback SBI</a><a href="#delegar">Delegação</a><a href="#confianca">Confiança</a></nav></header>
<main>
<section class="vidro heroi" id="feedback">
<div><h2>Cartão de feedback SBI</h2>
<div class="sbi">
<div><label>S · Situação</label><textarea id="situacao">na reunião de segunda com o cliente</textarea></div>
<div><label>B · Comportamento</label><textarea id="comportamento">apresentou os números sem citar a fonte</textarea></div>
<div><label>I · Impacto</label><textarea id="impacto">o cliente questionou a credibilidade do relatório inteiro</textarea></div>
</div>
<p><label>Pedido combinável</label><input id="pedido" value="citar a fonte em cada número na próxima apresentação"></p>
<p><label>Para quem</label><input id="pessoa" value="Marina"></p>
<p id="texto">…</p><div id="alertas"></div></div>
<div class="nota"><b id="nota">–</b><p id="nivel">nota do feedback</p>
<div class="barra"><i id="barra"></i></div>
<p><button id="avaliar">Avaliar agora</button></p></div>
</section>
<div class="grade">
<section class="vidro" id="delegar"><h2>Plano de delegação</h2>
<div class="del">
<div><label>Tarefa</label><input id="tarefa" value="relatório semanal de vendas"></div>
<div><label>Responsável</label><input id="resp" value="Rafael"></div>
<div><label>Prazo (dias)</label><input id="prazo" type="number" value="5" min="0"></div>
<div><label>Autonomia 1–5</label><input id="autonomia" type="range" min="1" max="5" value="3"></div>
<div><label>Clareza 1–5</label><input id="clareza" type="range" min="1" max="5" value="4"></div>
<div><label>Suporte 1–5</label><input id="suporte" type="range" min="1" max="5" value="3"></div>
</div><div id="delegacoes"></div></section>
<section class="vidro" id="confianca"><h2>Termômetro de confiança</h2>
<div class="grande" id="conf">–</div><p id="confTexto"></p>
<p style="color:#93c5fd">Confiança não é discurso: é a taxa de combinados cumpridos.
Renegociar antes do prazo conta como cuidado, não como falha.</p></section>
</div></main>
<script>
const $=id=>document.getElementById(id);
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
async function avaliar(){
 const corpo={feedback:{pessoa:$('pessoa').value,situacao:$('situacao').value,
  comportamento:$('comportamento').value,impacto:$('impacto').value,pedido:$('pedido').value},
  delegacoes:[{tarefa:$('tarefa').value,responsavel:$('resp').value,
   autonomia:+$('autonomia').value,clareza:+$('clareza').value,suporte:+$('suporte').value,
   prazo_dias:+$('prazo').value}],
  compromissos:[{descricao:'pauta antes da reunião',cumprido:true},
   {descricao:'retorno até sexta',cumprido:true},{descricao:'revisar documento',cumprido:true},
   {descricao:'marcar 1:1',cumprido:false},{descricao:'metas do trimestre',cumprido:true}]};
 const r=await fetch('/api/avaliar',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify(corpo)});
 const d=await r.json();
 if(d.erro){$('texto').textContent='⚠ '+d.erro;return}
 $('nota').textContent=d.feedback.nota;$('nivel').textContent=d.feedback.nivel+' · geral '+d.nota_geral+'/100';
 $('barra').style.width=d.feedback.nota+'%';
 $('texto').textContent='“'+d.feedback.texto_montado+'”';
 $('alertas').innerHTML=d.feedback.alertas.map(a=>'<p class="alerta">⚠ '+esc(a)+'</p>').join('')+
  d.feedback.dicas.map(a=>'<p>💡 '+esc(a)+'</p>').join('');
 $('delegacoes').innerHTML=d.delegacoes.map(x=>'<div class="item"><b>'+esc(x.tarefa)+'</b> → '+
  esc(x.responsavel)+' · <b>'+x.nota+'/100</b> · risco '+esc(x.risco)+'<br>'+esc(x.checkins_sugeridos)+
  x.alertas.map(a=>'<div class="alerta">⚠ '+esc(a)+'</div>').join('')+'</div>').join('');
 $('conf').textContent=d.confianca.percentual+'%';
 $('confTexto').textContent=d.confianca.cumpridos+'/'+d.confianca.total+' combinados — '+d.confianca.leitura;
}
$('avaliar').onclick=avaliar;
document.querySelectorAll('input,textarea').forEach(e=>e.addEventListener('input',avaliar));
avaliar();
</script></body></html>`
}
