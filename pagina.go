package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1176 — Neurodiversity Guide</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#2dd4bf33,transparent),radial-gradient(820px 520px at 112% 112%,#38bdf833,transparent),#04222b;color:#e6fffa}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e6fffa;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#2dd4bf,#38bdf8);color:#04202e}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#9fd8d2;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);margin-top:18px}
.big{font-size:68px;font-weight:800;line-height:1}.unit{color:#2dd4bf;font-size:24px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#9fd8d2;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #2dd4bf}
textarea{width:100%;min-height:130px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:rgba(0,0,0,.35);color:#e6fffa;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#2dd4bf,#38bdf8);color:#04202e;cursor:pointer;margin-top:12px}
.note{color:#9fd8d2;font-size:14px;line-height:1.55;margin-top:16px}
.heat{display:grid;grid-template-columns:repeat(auto-fit,minmax(120px,1fr));gap:10px}.cell{border-radius:18px;padding:16px;min-height:96px;border:1px solid rgba(255,255,255,.18)}.cell b{font-size:34px;display:block}.cell span{font-size:13px;text-transform:uppercase;letter-spacing:.06em}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1176</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2><div class="heat" id="heat"></div><p><span data-i18n="score"></span>: <strong><span id="score">–</span>% · <span id="level">–</span></strong></p></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis" id="kpis"></div>
<h2 data-i18n="items"></h2><div id="rows"></div>
<h2 data-i18n="tips"></h2><ul id="tips"></ul></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Neurodiversity Guide",subtitle:"Map where support is needed — work, school, home against focus, sensory, communication and routine — and get ranked, practical accommodations. Private and offline.",hero:"Context x need heat map",indicators:"Guide indicators",items:"Recommended accommodations",try:"Build your guide",tryhint:"Paste JSON like the example ({\"requests\":[...]}) with context, need and intensity 1-10.",analyze:"Guide me",score:"Coverage",tips:"How to use this",k_count:"Requests",k_cells:"Cells covered",k_top:"Strongest cell",sparse:"sparse",growing:"growing",mapped:"well mapped",work:"work",school:"school",home:"home",focus:"focus",sensory:"sensory",communication:"communication",routine:"routine",written_instructions:"Ask for instructions in writing",quiet_corner:"Agree a quiet corner to retreat to",noise_reduction:"Reduce noise: headphones, softer room",visual_schedule:"Use a visual schedule for the day",chunk_tasks:"Split tasks into small named chunks",predictable_agenda:"Share the agenda before meetings",stim_breaks:"Schedule movement / stim breaks",clear_roles:"Name who does what, explicitly",low_light:"Softer light, fewer visual distractions",transition_warning:"Warn before transitions, with time",checkin_buddy:"Pick a check-in buddy for hard moments",flexible_deadlines:"Negotiate flexible deadlines early",try_one:"Try one accommodation for two weeks, then review",share_plan:"Share the plan in writing with who needs it",review_week:"Review weekly: what helped, what grated",adjust_context:"Adjust per context — home is not work",ok:"Guide updated.",err:"Invalid JSON or requests.",limits:"Honest limits: a local, private organizer based only on what you write down. It does not diagnose anything and does not replace a health, education or support professional; if you are in crisis or at risk, seek qualified help or local emergency services."},
pt:{title:"Guia de Neurodiversidade",subtitle:"Mapeie onde o apoio é necessário — trabalho, escola, casa contra foco, sensorial, comunicação e rotina — e receba adaptações práticas ranqueadas. Privado e offline.",hero:"Mapa de calor contexto x necessidade",indicators:"Indicadores do guia",items:"Adaptações recomendadas",try:"Monte seu guia",tryhint:"Cole JSON como o exemplo ({\"requests\":[...]}) com context, need e intensity 1-10.",analyze:"Guiar",score:"Cobertura",tips:"Como usar",k_count:"Pedidos",k_cells:"Células cobertas",k_top:"Célula mais forte",sparse:"esparso",growing:"crescendo",mapped:"bem mapeado",work:"trabalho",school:"escola",home:"casa",focus:"foco",sensory:"sensorial",communication:"comunicação",routine:"rotina",written_instructions:"Peça instruções por escrito",quiet_corner:"Combine um canto quieto de refúgio",noise_reduction:"Reduza ruído: fones, sala mais suave",visual_schedule:"Use uma agenda visual do dia",chunk_tasks:"Divida tarefas em pedaços pequenos nomeados",predictable_agenda:"Compartilhe a pauta antes das reuniões",stim_breaks:"Agende pausas de movimento / stim",clear_roles:"Nomeie quem faz o quê, explicitamente",low_light:"Luz mais suave, menos distração visual",transition_warning:"Avise antes das transições, com tempo",checkin_buddy:"Escolha uma pessoa de apoio para momentos difíceis",flexible_deadlines:"Negocie prazos flexíveis cedo",try_one:"Teste uma adaptação por duas semanas e revise",share_plan:"Compartilhe o plano por escrito com quem precisa",review_week:"Revise semanalmente: o que ajudou, o que pesou",adjust_context:"Ajuste por contexto — casa não é trabalho",ok:"Guia atualizado.",err:"JSON ou pedidos inválidos.",limits:"Limites honestos: organizador local e privado, baseado só no que você registra. Não diagnostica nada e não substitui profissional de saúde, educação ou apoio; em crise ou risco, procure ajuda qualificada ou emergência local."},
es:{title:"Guía de Neurodiversidad",subtitle:"Mapea dónde se necesita apoyo — trabajo, escuela, casa frente a concentración, sensorial, comunicación y rutina — y recibe ajustes prácticos ordenados. Privado y sin conexión.",hero:"Mapa de calor contexto x necesidad",indicators:"Indicadores de la guía",items:"Ajustes recomendados",try:"Crea tu guía",tryhint:"Pega JSON como el ejemplo ({\"requests\":[...]}) con context, need e intensity 1-10.",analyze:"Guiarme",score:"Cobertura",tips:"Cómo usarlo",k_count:"Solicitudes",k_cells:"Celdas cubiertas",k_top:"Celda más fuerte",sparse:"disperso",growing:"creciendo",mapped:"bien mapeado",work:"trabajo",school:"escuela",home:"casa",focus:"concentración",sensory:"sensorial",communication:"comunicación",routine:"rutina",written_instructions:"Pide las instrucciones por escrito",quiet_corner:"Acuerda un rincón tranquilo de refugio",noise_reduction:"Reduce el ruido: auriculares, sala suave",visual_schedule:"Usa una agenda visual del día",chunk_tasks:"Divide tareas en trozos pequeños con nombre",predictable_agenda:"Comparte la agenda antes de reuniones",stim_breaks:"Programa pausas de movimiento / stim",clear_roles:"Nombra quién hace qué, explícitamente",low_light:"Luz más suave, menos distracción visual",transition_warning:"Avisa antes de las transiciones, con tiempo",checkin_buddy:"Elige una persona de apoyo para momentos difíciles",flexible_deadlines:"Negocia plazos flexibles pronto",try_one:"Prueba un ajuste dos semanas y revísalo",share_plan:"Comparte el plan por escrito con quien lo necesita",review_week:"Revisa cada semana: qué ayudó, qué pesó",adjust_context:"Ajusta por contexto: casa no es trabajo",ok:"Guía actualizada.",err:"JSON o solicitudes no válidas.",limits:"Límites honestos: organizador local y privado, basado solo en lo que registras. No diagnostica nada y no sustituye a un profesional de salud, educación o apoyo; en crisis o riesgo, busca ayuda cualificada o emergencias locales."}};
let lang=localStorage.getItem("ara1176-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("score").textContent=d.score;
 document.getElementById("level").textContent=t[d.level]||d.level;
 document.getElementById("kpis").innerHTML=d.kpis.map(k=>'<div class="kpi"><span>'+t[k.key]+'</span><b>'+esc(k.value)+'</b></div>').join("");
 document.getElementById("rows").innerHTML=d.items.map(it=>'<div class="row"><strong>'+esc(it.name)+'</strong><span>'+(t[it.tag]||esc(it.tag))+" · "+it.value+" · "+esc(it.detail)+'</span></div>').join("");
 document.getElementById("tips").innerHTML=d.tips.map(x=>"<li>"+t[x]+"</li>").join("");
 document.getElementById("heat").innerHTML=d.heat.map(c=>'<div class="cell" style="background:rgba(45,212,191,'+(0.08+Math.min(0.75,c.value/14)).toFixed(2)+')"><span>'+t[c.context]+" · "+t[c.need]+'</span><b>'+c.value+'</b></div>').join("");
}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1176-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/guide",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"requests": [{"context": "work", "need": "sensory", "intensity": 9}, {"context": "work", "need": "communication", "intensity": 7}, {"context": "work", "need": "focus", "intensity": 6}, {"context": "school", "need": "routine", "intensity": 8}, {"context": "school", "need": "focus", "intensity": 7}, {"context": "home", "need": "sensory", "intensity": 6}, {"context": "home", "need": "routine", "intensity": 5}, {"context": "school", "need": "communication", "intensity": 6}]},null,2);
apply();
</script></body></html>
`
