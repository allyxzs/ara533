package main

// UI-objeto: folha de partitura sobre estante, com metrônomo de madeira
// ao lado (pêndulo animado + clique via WebAudio local, sem rede).
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 533 — Professor de Música</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;
background:repeating-linear-gradient(90deg,#3a2a1c 0 90px,#332517 90px 180px);color:#2b2118;min-height:100vh}
.estante{max-width:1060px;margin:0 auto;padding:26px 18px 40px}
.folha{background:#fbf6e9;border-radius:3px;box-shadow:0 18px 40px #0009, inset 0 0 60px #e8dcc0;
padding:30px 38px 26px;position:relative}
.folha:before{content:"";position:absolute;left:14px;top:0;bottom:0;width:1px;background:#d8c9a8}
h1{margin:0;text-align:center;font-size:30px;letter-spacing:.04em}
.sub{text-align:center;font-style:italic;color:#6b5b45;margin:4px 0 18px}
.pauta{position:relative;height:150px;margin:10px 6px 4px}
.linha{position:absolute;left:0;right:0;height:1.5px;background:#4a3b2a}
.clave{position:absolute;left:2px;top:18px;font-size:92px;line-height:1}
.nota{position:absolute;width:26px;height:19px;border-radius:50%;background:#2b2118;transform:rotate(-18deg)}
.nota:after{content:"";position:absolute;right:1px;top:-52px;width:2.5px;height:54px;background:#2b2118}
.rotulo{position:absolute;transform:translateX(-50%);font-size:14px;text-align:center}
.barra-final{position:absolute;right:0;top:30px;width:8px;height:64px;border-left:2px solid #2b2118;border-right:6px solid #2b2118}
.controles{display:flex;gap:14px;flex-wrap:wrap;justify-content:center;margin:16px 0 6px}
label{font-size:15px}select,input{font:inherit;padding:5px 8px;background:#fffdf4;border:1px solid #b9a888;border-radius:3px}
button{font:inherit;cursor:pointer;background:#7a4a21;color:#fbf6e9;border:0;border-radius:3px;padding:7px 16px}
button:hover{background:#8f5a2b}
.mesa{display:flex;gap:22px;flex-wrap:wrap;margin-top:20px}
.metronomo{flex:0 0 230px;text-align:center}
.caixa{width:170px;height:230px;margin:0 auto;background:linear-gradient(160deg,#8a5a2e,#5e3c1c);
clip-path:polygon(22% 0,78% 0,100% 100%,0 100%);position:relative;box-shadow:0 10px 22px #0008}
.janela{position:absolute;left:50%;top:26px;transform:translateX(-50%);width:56px;height:150px;background:#2e1f10;border-radius:4px;overflow:hidden}
.pendulo{position:absolute;left:50%;bottom:8px;width:3px;height:138px;background:#e8d9b0;transform-origin:50% 100%}
.peso{position:absolute;left:50%;top:34px;transform:translateX(-50%);width:22px;height:16px;background:#c9a227;border-radius:2px}
.bpm{font-size:34px;margin-top:10px}
.painel{flex:1;min-width:280px;background:#fffdf4;border:1px solid #d8c9a8;border-radius:3px;padding:14px 18px}
.painel h2{margin:2px 0 8px;font-size:19px}
pre{white-space:pre-wrap;font-family:inherit;margin:0;line-height:1.5}
.rodape{text-align:center;color:#d8c9a8;font-style:italic;margin-top:16px;font-size:14px}
.batida{display:inline-block;width:14px;height:14px;border-radius:50%;background:#d8c9a8;margin:0 3px;vertical-align:middle}
.batida.on{background:#c0392b}
</style></head><body><div class="estante">
<div class="folha">
<h1>Professor de Música</h1>
<p class="sub">ARA 533 · prática, teoria e repertório — tudo local, na sua estante</p>
<div class="pauta" id="pauta"><div class="clave">𝄞</div><div class="barra-final"></div></div>
<div class="controles">
<label>Tônica <select id="tonica"><option>C</option><option>D</option><option>E</option><option>F</option><option>G</option><option>A</option><option>B</option></select></label>
<label>Escala <select id="tipo"><option value="maior">maior</option><option value="menor">menor natural</option><option value="pentatonica">pentatônica</option><option value="blues">blues</option><option value="dorico">dórico</option></select></label>
<button id="desenhar">Desenhar na pauta</button>
</div>
<div class="mesa">
<div class="metronomo">
<div class="caixa"><div class="janela"><div class="pendulo" id="pendulo"><div class="peso"></div></div></div></div>
<div class="bpm"><span id="bpmVal">72</span> <small>bpm</small></div>
<div id="batidas"></div>
<input type="range" id="bpm" min="40" max="180" value="72" style="width:190px">
<div style="margin-top:8px"><button id="liga">▶ Ligar metrônomo</button></div>
<p id="metInfo" style="font-style:italic;color:#6b5b45"></p>
</div>
<div class="painel"><h2>Plano de prática &amp; semana</h2><pre id="demo">carregando…</pre></div>
</div>
</div>
<p class="rodape">Local e privado: nada sai desta máquina · porta 127.0.0.1:5330</p>
</div>
<script>
const pauta=document.getElementById('pauta');
// posição vertical por classe de nota (aproximação na pauta, dó central embaixo)
const alt={C:118,'C#':118,D:110,'D#':110,E:102,F:94,'F#':94,G:86,'G#':86,A:78,'A#':78,B:70};
async function desenhar(){
  const t=document.getElementById('tonica').value, tp=document.getElementById('tipo').value;
  const r=await fetch('/api/escala?nota='+encodeURIComponent(t)+'&tipo='+encodeURIComponent(tp));
  const dados=await r.json();
  pauta.querySelectorAll('.nota,.rotulo,.linha').forEach(e=>e.remove());
  for(let i=0;i<5;i++){const l=document.createElement('div');l.className='linha';l.style.top=(30+i*16)+'px';pauta.appendChild(l);}
  dados.notas.forEach((n,i)=>{
    const x=110+i*88, y=alt[n.nome]-(n.semitons>=12?56:0);
    const el=document.createElement('div');el.className='nota';el.style.left=x+'px';el.style.top=y+'px';pauta.appendChild(el);
    const rot=document.createElement('div');rot.className='rotulo';rot.style.left=(x+13)+'px';rot.style.top='132px';
    rot.textContent=n.nome+' · '+n.nomePt;pauta.appendChild(rot);
  });
}
document.getElementById('desenhar').onclick=desenhar; desenhar();
fetch('/api/demo').then(r=>r.json()).then(d=>{document.getElementById('demo').textContent=d.texto;});
// metrônomo: pêndulo + clique WebAudio, compasso 4/4
let timer=null,ctx=null,batida=0;
const bpmEl=document.getElementById('bpm'),pend=document.getElementById('pendulo');
const batidas=document.getElementById('batidas');
for(let i=0;i<4;i++){const s=document.createElement('span');s.className='batida';batidas.appendChild(s);}
function info(){const bpm=+bpmEl.value;document.getElementById('bpmVal').textContent=bpm;
  document.getElementById('metInfo').textContent=(60000/bpm).toFixed(1)+' ms por batida · '+(240/bpm).toFixed(2)+' s por compasso 4/4';}
bpmEl.oninput=()=>{info();if(timer)reiniciar();}; info();
function clique(forte){if(!ctx)ctx=new (window.AudioContext||window.webkitAudioContext)();
  const o=ctx.createOscillator(),g=ctx.createGain();o.frequency.value=forte?1568:1046;
  g.gain.setValueAtTime(.25,ctx.currentTime);g.gain.exponentialRampToValueAtTime(.001,ctx.currentTime+.09);
  o.connect(g).connect(ctx.destination);o.start();o.stop(ctx.currentTime+.1);}
function passo(){const bpm=+bpmEl.value,ms=60000/bpm;
  pend.style.transition='transform '+ms+'ms ease-in-out';
  pend.style.transform='rotate('+(batida%2?26:-26)+'deg)';
  [...batidas.children].forEach((s,i)=>s.classList.toggle('on',i===batida%4));
  clique(batida%4===0); batida++;}
function reiniciar(){clearInterval(timer);timer=setInterval(passo,60000/+bpmEl.value);}
document.getElementById('liga').onclick=function(){
  if(timer){clearInterval(timer);timer=null;this.textContent='▶ Ligar metrônomo';
    [...batidas.children].forEach(s=>s.classList.remove('on'));pend.style.transform='rotate(0deg)';}
  else{batida=0;passo();reiniciar();this.textContent='⏸ Desligar';}};
</script></body></html>
`
