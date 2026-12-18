package main

const paginaHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ara1668 — Entomology Notebook</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 85% -10%,#e879f933,transparent),#070a12;color:#eef2ff}
.wrap{max-width:1080px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-block;padding:5px 12px;border:1px solid #e879f9;border-radius:999px;color:#e879f9;font-weight:700}
.langs button{background:#121a2b;color:#dbe7ff;border:1px solid #2b3a58;border-radius:999px;padding:7px 14px;cursor:pointer}
.langs button.on{background:#e879f9;color:#081018;font-weight:800}h1{font-size:clamp(30px,5vw,54px);margin:12px 0 4px}.sub{color:#aebbd6;font-size:18px}
.card{background:rgba(18,26,43,.78);border:1px solid #263650;border-radius:22px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 50px #0008}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px;margin:16px 0}.big{font-size:42px;font-weight:850;color:#e879f9}
.hero-art{width:100%;height:auto;display:block}.rows{display:grid;gap:10px}.row{display:grid;grid-template-columns:minmax(120px,1fr) 2fr auto;gap:12px;align-items:center}
.bar{height:14px;background:#1b2740;border-radius:99px;overflow:hidden}.bar i{display:block;height:100%;background:linear-gradient(90deg,#e879f9,#fff3)}
label{display:grid;gap:6px;color:#c6d3ee}input{background:#0b1220;color:#fff;border:1px solid #33476d;border-radius:12px;padding:11px;font-size:17px;width:100%}
.calc{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px;align-items:end}button.go{background:#e879f9;border:0;border-radius:14px;padding:13px;font-weight:850;cursor:pointer}
footer{color:#93a5c4;padding:18px 2px}@media(max-width:560px){.row{grid-template-columns:1fr}.wrap{padding:14px}}
</style></head><body><div class="wrap"><header><span class="pill">ARA 1668 · 127.0.0.1:16680</span>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button> <button data-lang="pt">PT</button> <button data-lang="es">ES</button></nav></header>
<h1 data-i="title"></h1><p class="sub" data-i="subtitle"></p>
<section class="card"><svg class="hero-art" viewBox="0 0 640 160" role="img" aria-label="specimen pin drawer"><g fill="none" stroke="#e879f9" stroke-width="3"><g><rect x="20" y="25" width="90" height="110" rx="12"/><circle cx="65" cy="70" r="16"/><line x1="65" y1="86" x2="65" y2="122"/></g><g><rect x="125" y="25" width="90" height="110" rx="12"/><circle cx="170" cy="70" r="16"/><line x1="170" y1="86" x2="170" y2="122"/></g><g><rect x="230" y="25" width="90" height="110" rx="12"/><circle cx="275" cy="70" r="16"/><line x1="275" y1="86" x2="275" y2="122"/></g><g><rect x="335" y="25" width="90" height="110" rx="12"/><circle cx="380" cy="70" r="16"/><line x1="380" y1="86" x2="380" y2="122"/></g><g><rect x="440" y="25" width="90" height="110" rx="12"/><circle cx="485" cy="70" r="16"/><line x1="485" y1="86" x2="485" y2="122"/></g><g><rect x="545" y="25" width="90" height="110" rx="12"/><circle cx="590" cy="70" r="16"/><line x1="590" y1="86" x2="590" y2="122"/></g></g></svg><h2 data-i="demo"></h2><div class="grid">
<div><div class="big" id="count">–</div><span data-i="items"></span></div><div><div class="big" id="total">–</div><span data-i="total"></span></div>
<div><div class="big" id="average">–</div><span data-i="average"></span></div><div><div class="big" id="top" style="font-size:26px">–</div><span data-i="top"></span></div></div>
<div class="rows" id="rows"></div></section>
<section class="card" style="margin-top:16px"><h2 data-i="helper"></h2><div class="calc">
<label><span data-i="inputA"></span><input id="a" type="number" step="any" value="10"></label>
<label><span data-i="inputB"></span><input id="b" type="number" step="any" value="5"></label>
<button class="go" id="go" data-i="calculate"></button></div>
<p><span data-i="result"></span>: <strong id="out" style="color:#e879f9;font-size:26px">–</strong> <span id="level"></span></p></section>
<footer><span data-i="privacy"></span></footer></div>
<script>
const I18N={"en": {"title": "Entomology Notebook", "subtitle": "Insect orders and identification notebook", "demo": "Demo data", "items": "Records", "total": "Total", "average": "Average", "top": "Top record", "share": "Share of total", "helper": "Specimen condition index", "inputA": "Body size (mm)", "inputB": "Wing pairs", "calculate": "Calculate", "result": "Result", "low": "Low", "mid": "Moderate", "high": "High", "privacy": "Local and private: runs only on 127.0.0.1, no cloud, no telemetry.", "field1": "Specimens", "field2": "Avg size (mm)", "name": "Name", "loading": "Loading demo…", "error": "Could not load demo data."}, "pt": {"title": "Caderno de Entomologia", "subtitle": "Caderno de ordens de insetos e identificação", "demo": "Dados de demonstração", "items": "Registros", "total": "Total", "average": "Média", "top": "Registro principal", "share": "Participação no total", "helper": "Índice de condição do espécime", "inputA": "Tamanho do corpo (mm)", "inputB": "Pares de asas", "calculate": "Calcular", "result": "Resultado", "low": "Baixo", "mid": "Moderado", "high": "Alto", "privacy": "Local e privado: roda só em 127.0.0.1, sem nuvem, sem telemetria.", "field1": "Espécimes", "field2": "Tamanho médio (mm)", "name": "Nome", "loading": "Carregando demonstração…", "error": "Não foi possível carregar a demonstração."}, "es": {"title": "Cuaderno de Entomología", "subtitle": "Cuaderno de órdenes de insectos e identificación", "demo": "Datos de demostración", "items": "Registros", "total": "Total", "average": "Promedio", "top": "Registro principal", "share": "Participación en el total", "helper": "Índice de condición del espécimen", "inputA": "Tamaño del cuerpo (mm)", "inputB": "Pares de alas", "calculate": "Calcular", "result": "Resultado", "low": "Bajo", "mid": "Moderado", "high": "Alto", "privacy": "Local y privado: funciona solo en 127.0.0.1, sin nube, sin telemetría.", "field1": "Especímenes", "field2": "Tamaño medio (mm)", "name": "Nombre", "loading": "Cargando demostración…", "error": "No se pudieron cargar los datos de demostración."}};let lang=localStorage.getItem("ara1668-lang")||"en";if(!I18N[lang])lang="en";let demo=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;document.querySelectorAll("[data-i]").forEach(e=>e.textContent=I18N[lang][e.dataset.i]);
document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1668-lang",lang);apply();});
function render(){if(!demo)return;count.textContent=demo.summary.count;total.textContent=demo.summary.total;average.textContent=demo.summary.average;top.textContent=demo.summary.top;
const mx=Math.max(...demo.items.map(x=>x.value));rows.innerHTML=demo.items.map(x=>'<div class="row"><span>'+x.name+'</span><span class="bar"><i style="width:'+(x.value/mx*100)+'%"></i></span><b>'+x.value+'</b></div>').join("");}
go.onclick=()=>{const a=parseFloat(document.getElementById("a").value)||0,b=parseFloat(document.getElementById("b").value)||0;const v=a*2+b*15+(10);
out.textContent=v.toFixed(2)+" pts";level.textContent="· "+(v<40?I18N[lang].low:v<75?I18N[lang].mid:I18N[lang].high);};
fetch("/api/demo").then(r=>r.json()).then(j=>{demo=j;apply();}).catch(()=>{rows.textContent=I18N[lang].error;});apply();
</script></body></html>`
