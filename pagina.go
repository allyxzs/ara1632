package main

const PageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Weather Station Notebook</title><style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(900px 500px at 15% -10%,#e879f933,transparent),radial-gradient(800px 480px at 95% 0%,#38bdf82b,transparent),#070b14;color:#eef2ff}
.wrap{max-width:1180px;margin:0 auto;padding:26px 18px 44px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(28px,4.6vw,48px);margin:4px 0;line-height:1.05}
.slogan{color:#b9c4e4;max-width:640px;margin:0}
.pills{display:flex;gap:8px;flex-wrap:wrap;align-items:center}
.pill{border:1px solid #ffffff2e;background:#ffffff12;color:#eef2ff;border-radius:999px;padding:8px 16px;cursor:pointer;font-weight:700}
.pill.on{background:#e879f9;color:#0a0f1c;border-color:transparent}
.badge{border:1px solid #e879f988;color:#e879f9;border-radius:999px;padding:6px 12px;font-size:13px;font-weight:700}
.layout{display:grid;grid-template-columns:340px 1fr;gap:18px;margin-top:22px}
@media(max-width:820px){.layout{grid-template-columns:1fr}}
.glass{background:linear-gradient(160deg,#ffffff14,#ffffff07);border:1px solid #ffffff22;border-radius:26px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 44px #0008}
.hero{}.hero svg{width:100%;height:auto;display:block}
.big{font-size:clamp(44px,7vw,76px);font-weight:900;line-height:1;background:linear-gradient(90deg,#e879f9,#38bdf8);-webkit-background-clip:text;background-clip:text;color:transparent}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:14px;margin-top:16px}
.card{background:#0d1424cc;border:1px solid #ffffff1f;border-radius:26px;padding:16px}
.card h3{margin:0 0 4px;font-size:18px}.muted{color:#9fb0d8;font-size:13px}
.bar{height:10px;border-radius:99px;background:#ffffff1a;margin:12px 0 8px;overflow:hidden}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#e879f9,#38bdf8);border-radius:99px}
.chip{display:inline-block;border-radius:999px;padding:3px 10px;font-size:12px;font-weight:800;background:#e879f92e;color:#e879f9}
button.act{background:linear-gradient(90deg,#e879f9,#38bdf8);color:#0a0f1c;border:0;border-radius:999px;padding:11px 22px;font-weight:900;cursor:pointer}
textarea{width:100%;min-height:150px;background:#0a1120;color:#dbe7ff;border:1px solid #ffffff2a;border-radius:16px;padding:12px;font-family:ui-monospace,monospace;font-size:13px}
.kpis{display:flex;flex-wrap:wrap;gap:18px;margin-top:10px}.kpi b{font-size:24px;display:block}
footer{color:#93a5cf;font-size:13px;margin-top:22px}
</style></head><body><div class="wrap">
<header><div><span class="badge">ARA 1632 · 127.0.0.1:16320</span><h1 data-i18n="title"></h1><p class="slogan" data-i18n="slogan"></p></div>
<div class="pills"><span class="muted" data-i18n="lang"></span>
<button class="pill" data-lang="en">EN</button><button class="pill" data-lang="pt">PT</button><button class="pill" data-lang="es">ES</button></div></header>
<div class="layout">
<section class="glass hero"><svg viewBox="0 0 320 320" role="img" aria-label="barometer dial cluster"><circle cx="105" cy="120" r="72" fill="rgba(255,255,255,0.04)" stroke="#e879f9" stroke-width="5"/><line x1="105" y1="120" x2="140" y2="79" stroke="#38bdf8" stroke-width="6" stroke-linecap="round"/><circle cx="105" cy="120" r="9" fill="#e879f9"/><circle cx="228" cy="105" r="56" fill="rgba(255,255,255,0.04)" stroke="#38bdf8" stroke-width="5"/><line x1="228" y1="105" x2="262" y2="121" stroke="#e879f9" stroke-width="6" stroke-linecap="round"/><circle cx="228" cy="105" r="9" fill="#e879f9"/><circle cx="165" cy="232" r="64" fill="rgba(255,255,255,0.04)" stroke="#e879f9" stroke-width="5"/><line x1="165" y1="232" x2="181" y2="275" stroke="#38bdf8" stroke-width="6" stroke-linecap="round"/><circle cx="165" cy="232" r="9" fill="#e879f9"/></svg><div class="muted" data-i18n="score_label"></div><div class="big" id="avg">–</div>
<div class="kpis"><div class="kpi"><span class="muted" data-i18n="items"></span><b id="kcount">–</b></div>
<div class="kpi"><span class="muted" data-i18n="top"></span><b id="ktop">–</b></div>
<div class="kpi"><span class="muted" data-i18n="lowest"></span><b id="klow">–</b></div></div></section>
<section class="glass"><div style="display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between">
<h2 data-i18n="results" style="margin:0"></h2><span class="muted" id="health"></span></div>
<div class="cards" id="cards"></div>
<h3 data-i18n="input"></h3><textarea id="inp" aria-label="JSON"></textarea>
<p><button class="act" id="analyze" data-i18n="analyze"></button> <button class="pill" id="demo" data-i18n="demo"></button></p>
<pre id="out" class="muted" style="white-space:pre-wrap"></pre></section>
</div><footer data-i18n="disclaimer"></footer></div>
<script>
const I18N=/*I18N_START*/{"en": {"demo": "Load demo", "analyze": "Analyze", "items": "Entries", "average": "Average", "top": "Top", "lowest": "Lowest", "total": "Total", "score": "Score", "group": "Group", "input": "Input JSON (editable)", "results": "Results", "health": "Local API healthy", "lang": "Language", "entries": "entries", "groups": "groups", "title": "Weather Station Notebook", "slogan": "Temperature, pressure and humidity — the barometer tells the trend.", "disclaimer": "Home notebook — pressure trend is an observation aid, not an official weather forecast; check official services for warnings.", "score_label": "Pressure", "class_high": "high pressure", "class_mid": "settled", "class_low": "low pressure", "f1": "Temperature °C", "f2": "Pressure hPa", "f3": "Humidity %"}, "pt": {"demo": "Carregar demo", "analyze": "Analisar", "items": "Registros", "average": "Média", "top": "Maior", "lowest": "Menor", "total": "Total", "score": "Índice", "group": "Grupo", "input": "JSON de entrada (editável)", "results": "Resultados", "health": "API local ativa", "lang": "Idioma", "entries": "registros", "groups": "grupos", "title": "Caderno da Estação Meteorológica", "slogan": "Temperatura, pressão e umidade — o barômetro conta a tendência.", "disclaimer": "Caderno caseiro — a tendência de pressão é apoio de observação, não previsão oficial; consulte serviços oficiais para alertas.", "score_label": "Pressão", "class_high": "alta pressão", "class_mid": "estável", "class_low": "baixa pressão", "f1": "Temperatura °C", "f2": "Pressão hPa", "f3": "Umidade %"}, "es": {"demo": "Cargar demo", "analyze": "Analizar", "items": "Registros", "average": "Promedio", "top": "Mayor", "lowest": "Menor", "total": "Total", "score": "Índice", "group": "Grupo", "input": "JSON de entrada (editable)", "results": "Resultados", "health": "API local activa", "lang": "Idioma", "entries": "registros", "groups": "grupos", "title": "Cuaderno de la Estación Meteorológica", "slogan": "Temperatura, presión y humedad — el barómetro cuenta la tendencia.", "disclaimer": "Cuaderno casero — la tendencia de presión es apoyo de observación, no pronóstico oficial; consulta servicios oficiales para alertas.", "score_label": "Presión", "class_high": "alta presión", "class_mid": "estable", "class_low": "baja presión", "f1": "Temperatura °C", "f2": "Presión hPa", "f3": "Humedad %"}}/*I18N_END*/;
const KEY="ara1632-lang";let lang=localStorage.getItem(KEY)||"en";if(!I18N[lang])lang="en";
let last=null;
function t(k){return I18N[lang][k]||k}
function applyLang(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>{e.textContent=t(e.dataset.i18n)});
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(last)render(last);}
function fmt(v){return (Math.round(v*100)/100).toString()}
function render(d){last=d;const s=d.summary;
 document.getElementById("avg").textContent=fmt(s.average);
 document.getElementById("kcount").textContent=s.count;
 document.getElementById("ktop").textContent=s.top;
 document.getElementById("klow").textContent=s.lowest;
 const max=Math.max.apply(null,d.items.map(i=>Math.abs(i.score)))||1;
 document.getElementById("cards").innerHTML=d.items.map(i=>{
  const cls=i.class_index===0?t("class_high"):i.class_index===1?t("class_mid"):t("class_low");
  const fields=i.values.map((v,j)=>"<div class=muted>"+t("f"+(j+1))+": <b>"+fmt(v)+"</b></div>").join("");
  return "<article class=card><h3>"+i.name+"</h3><div class=muted>"+t("group")+": "+i.group+"</div>"+fields+
   "<div class=bar><i style='width:"+Math.max(4,Math.abs(i.score)/max*100)+"%'></i></div>"+
   "<div><b>"+fmt(i.score)+"</b> <span class=muted>"+t("score_label")+"</span> <span class=chip>"+cls+"</span></div></article>"}).join("");
 document.getElementById("out").textContent=t("average")+": "+fmt(s.average)+" · "+t("top")+": "+s.top+" ("+fmt(s.top_score)+") · "+t("lowest")+": "+s.lowest+" ("+fmt(s.lowest_score)+") · "+s.count+" "+t("entries")+" · "+s.groups+" "+t("groups");}
async function loadDemo(){const r=await fetch("/api/demo");const d=await r.json();
 document.getElementById("inp").value=JSON.stringify(d.input,null,2);render(d);}
document.getElementById("demo").onclick=loadDemo;
document.getElementById("analyze").onclick=async()=>{try{
 const r=await fetch("/api/log",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("inp").value});
 const d=await r.json();if(d.error){document.getElementById("out").textContent=d.error;return}render(d);
}catch(e){document.getElementById("out").textContent=String(e)}};
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem(KEY,lang);applyLang()});
fetch("/api/health").then(r=>r.json()).then(h=>{document.getElementById("health").textContent=t("health")+" · "+h.agente+":"+h.porta});
applyLang();loadDemo();
</script></body></html>
`
