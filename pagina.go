package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Food Photography Planner · ara1984</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#a78bfa33,transparent),#0e0b16;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(26px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#a78bfa}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#a78bfa;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero svg{max-width:100%;height:auto}.hero p{color:#a78bfa;font-weight:700;margin:8px 0 0}
.form{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
input[type=checkbox]{width:26px;height:26px;accent-color:#a78bfa}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#a78bfa;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#a78bfa;border:1.5px solid #a78bfa;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#a78bfa14;border:1px solid #a78bfa55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:24px;color:#a78bfa;word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:7fr minmax(280px,5fr);gap:18px;align-items:start}@media(max-width:760px){.wrap{grid-template-columns:1fr}}.hero{order:2;text-align:center}.form{grid-template-columns:repeat(auto-fit,minmax(170px,1fr))!important}
</style></head><body>
<header><div><h1><span class="num">ara1984</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="460" height="200" role="img" aria-label="hero"><rect x="18" y="14" width="284" height="172" rx="18" fill="#141021" stroke="#3b2f5e" stroke-width="3"/><circle cx="150" cy="100" r="62" fill="#1e1836" stroke="#a78bfa" stroke-width="4"/><circle cx="150" cy="100" r="42" fill="none" stroke="#a78bfa" stroke-width="2" opacity="0.6"/><circle cx="132" cy="90" r="11" fill="#f472b6" opacity="0.85"/><circle cx="164" cy="84" r="11" fill="#4ade80" opacity="0.85"/><circle cx="150" cy="114" r="11" fill="#facc15" opacity="0.85"/><circle cx="172" cy="110" r="11" fill="#fb923c" opacity="0.85"/><circle cx="126" cy="116" r="11" fill="#38bdf8" opacity="0.85"/><circle cx="248" cy="52" r="24" fill="#1e1836" stroke="#a78bfa" stroke-width="3"/><circle cx="248" cy="140" r="17" fill="#1e1836" stroke="#facc15" stroke-width="3"/><rect x="52" y="34" width="7" height="128" rx="3.5" fill="#9fb0c7"/><rect x="238" y="96" width="7" height="66" rx="3.5" fill="#9fb0c7"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Food Photography Planner", "subtitle": "Styling, light and shot list planner", "hero": "The table from above, ready", "run": "Plan the shoot", "demo": "Load demo", "result": "Shoot plan", "note": "Starting points only — meter your real scene.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "v_yes": "Yes", "v_no": "No", "f_dish": "Dish", "f_light": "Light", "f_angle": "Angle", "f_props": "Props", "f_shots": "Shots wanted", "opt_pasta": "Pasta", "opt_burger": "Burger", "opt_salad_bowl": "Salad bowl", "opt_soup": "Soup", "opt_dessert": "Dessert", "opt_coffee": "Coffee", "opt_breakfast": "Breakfast", "opt_tacos": "Tacos", "opt_window_north": "North window", "opt_window_side": "Side window", "opt_golden_hour": "Golden hour", "opt_overhead_softbox": "Overhead softbox", "opt_candlelight": "Candlelight", "opt_overhead": "Overhead (90°)", "opt_45_degrees": "45 degrees", "opt_eye_level": "Eye level", "opt_macro": "Macro", "r_dish": "Dish", "r_shot_list": "Shot list", "r_aperture": "Aperture", "r_iso": "ISO", "r_shutter": "Shutter", "r_white_balance_k": "White balance (K)", "r_total_minutes": "Total minutes", "r_styling_checklist": "Styling checklist", "r_warnings": "Warnings", "s_hero": "Hero shot", "s_overhead_flatlay": "Overhead flat lay", "s_detail_texture": "Texture detail", "s_process_hands": "Process / hands", "s_lifestyle_table": "Lifestyle table", "s_ingredient_story": "Ingredient story", "s_steam_moment": "Steam moment", "s_bite_cross_section": "Bite / cross-section", "s_garnish_last": "Garnish last, right before the hero shot", "s_wipe_rims": "Wipe plate rims and glass edges", "s_odd_numbers": "Style in odd numbers (3 or 5 elements)", "s_negative_space": "Leave negative space for text/crop", "s_twirl_pasta": "Twirl pasta into a tall nest; sauce on top, not drowned", "s_stack_burger": "Pin the burger stack; cheese drip facing camera", "s_mist_greens": "Mist greens lightly for freshness", "s_swirl_soup": "Swirl cream on soup at the last second", "s_dust_dessert": "Dust dessert through a sieve for even cover", "s_foam_coffee": "Pour latte art fresh; shoot within a minute", "s_yolk_breakfast": "Keep yolks glossy; break one on camera", "s_stand_tacos": "Stand tacos upright with filling facing out", "w_too_many_props": "Many props: the dish may get lost — remove one.", "w_candle_low_light": "Candlelight is dim: tripod and fast lens territory.", "w_macro_shallow": "Macro depth is razor thin: focus-stack or stop down.", "w_golden_window_short": "Golden hour window is short: pre-style before it starts."}, "pt": {"title": "Food Photography Planner", "subtitle": "Planejador de styling, luz e lista de fotos", "hero": "A mesa de cima, pronta", "run": "Planejar o ensaio", "demo": "Carregar demo", "result": "Plano do ensaio", "note": "Só pontos de partida — fotometre sua cena real.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "v_yes": "Sim", "v_no": "Não", "f_dish": "Prato", "f_light": "Luz", "f_angle": "Ângulo", "f_props": "Props", "f_shots": "Fotos desejadas", "opt_pasta": "Massa", "opt_burger": "Hambúrguer", "opt_salad_bowl": "Tigela de salada", "opt_soup": "Sopa", "opt_dessert": "Sobremesa", "opt_coffee": "Café", "opt_breakfast": "Café da manhã", "opt_tacos": "Tacos", "opt_window_north": "Janela norte", "opt_window_side": "Janela lateral", "opt_golden_hour": "Hora dourada", "opt_overhead_softbox": "Softbox superior", "opt_candlelight": "Luz de vela", "opt_overhead": "De cima (90°)", "opt_45_degrees": "45 graus", "opt_eye_level": "Nível dos olhos", "opt_macro": "Macro", "r_dish": "Prato", "r_shot_list": "Lista de fotos", "r_aperture": "Abertura", "r_iso": "ISO", "r_shutter": "Velocidade", "r_white_balance_k": "Balanço de branco (K)", "r_total_minutes": "Minutos totais", "r_styling_checklist": "Checklist de styling", "r_warnings": "Alertas", "s_hero": "Foto principal", "s_overhead_flatlay": "Flat lay de cima", "s_detail_texture": "Detalhe de textura", "s_process_hands": "Processo / mãos", "s_lifestyle_table": "Mesa lifestyle", "s_ingredient_story": "História dos ingredientes", "s_steam_moment": "Momento do vapor", "s_bite_cross_section": "Mordida / corte", "s_garnish_last": "Guarnição por último, logo antes da foto principal", "s_wipe_rims": "Limpe bordas do prato e do copo", "s_odd_numbers": "Monte em números ímpares (3 ou 5 elementos)", "s_negative_space": "Deixe espaço negativo para texto/corte", "s_twirl_pasta": "Enrole a massa em ninho alto; molho por cima, sem afogar", "s_stack_burger": "Prenda a pilha do hambúrguer; queijo escorrendo para a câmera", "s_mist_greens": "Borrife as folhas levemente para frescor", "s_swirl_soup": "Faça o redemoinho de creme na sopa no último segundo", "s_dust_dessert": "Polvilhe a sobremesa com peneira para cobertura uniforme", "s_foam_coffee": "Despeje o latte art na hora; fotografe em um minuto", "s_yolk_breakfast": "Mantenha as gemas brilhantes; rompa uma em câmera", "s_stand_tacos": "Mantenha tacos em pé com recheio para fora", "w_too_many_props": "Muitos props: o prato pode se perder — remova um.", "w_candle_low_light": "Luz de vela é fraca: território de tripé e lente clara.", "w_macro_shallow": "Profundidade macro é finíssima: empilhe foco ou feche a abertura.", "w_golden_window_short": "A janela da hora dourada é curta: monte tudo antes dela começar."}, "es": {"title": "Food Photography Planner", "subtitle": "Planificador de estilismo, luz y lista de fotos", "hero": "La mesa desde arriba, lista", "run": "Planificar la sesión", "demo": "Cargar demo", "result": "Plan de la sesión", "note": "Solo puntos de partida — mide tu escena real.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "v_yes": "Sí", "v_no": "No", "f_dish": "Plato", "f_light": "Luz", "f_angle": "Ángulo", "f_props": "Props", "f_shots": "Fotos deseadas", "opt_pasta": "Pasta", "opt_burger": "Hamburguesa", "opt_salad_bowl": "Cuenco de ensalada", "opt_soup": "Sopa", "opt_dessert": "Postre", "opt_coffee": "Café", "opt_breakfast": "Desayuno", "opt_tacos": "Tacos", "opt_window_north": "Ventana norte", "opt_window_side": "Ventana lateral", "opt_golden_hour": "Hora dorada", "opt_overhead_softbox": "Softbox cenital", "opt_candlelight": "Luz de velas", "opt_overhead": "Cenital (90°)", "opt_45_degrees": "45 grados", "opt_eye_level": "Nivel de los ojos", "opt_macro": "Macro", "r_dish": "Plato", "r_shot_list": "Lista de fotos", "r_aperture": "Apertura", "r_iso": "ISO", "r_shutter": "Velocidad", "r_white_balance_k": "Balance de blancos (K)", "r_total_minutes": "Minutos totales", "r_styling_checklist": "Checklist de estilismo", "r_warnings": "Avisos", "s_hero": "Foto principal", "s_overhead_flatlay": "Flat lay cenital", "s_detail_texture": "Detalle de textura", "s_process_hands": "Proceso / manos", "s_lifestyle_table": "Mesa lifestyle", "s_ingredient_story": "Historia de ingredientes", "s_steam_moment": "Momento del vapor", "s_bite_cross_section": "Bocado / corte", "s_garnish_last": "Guarnición al final, justo antes de la foto principal", "s_wipe_rims": "Limpia bordes del plato y del vaso", "s_odd_numbers": "Monta en números impares (3 o 5 elementos)", "s_negative_space": "Deja espacio negativo para texto/recorte", "s_twirl_pasta": "Enrolla la pasta en nido alto; salsa encima, sin ahogar", "s_stack_burger": "Sujeta la pila de la hamburguesa; queso cayendo hacia la cámara", "s_mist_greens": "Rocía las hojas ligeramente para frescura", "s_swirl_soup": "Haz el remolino de crema en la sopa en el último segundo", "s_dust_dessert": "Espolvorea el postre con tamiz para cobertura uniforme", "s_foam_coffee": "Vierte el latte art al momento; fotografía en un minuto", "s_yolk_breakfast": "Mantén las yemas brillantes; rompe una en cámara", "s_stand_tacos": "Mantén los tacos de pie con relleno hacia fuera", "w_too_many_props": "Muchos props: el plato puede perderse — quita uno.", "w_candle_low_light": "La luz de velas es débil: territorio de trípode y lente luminosa.", "w_macro_shallow": "La profundidad macro es finísima: apila enfoque o cierra la apertura.", "w_golden_window_short": "La ventana de la hora dorada es corta: monta todo antes de que empiece."}};
var FIELDS=[{"id": "dish", "type": "select", "options": ["pasta", "burger", "salad_bowl", "soup", "dessert", "coffee", "breakfast", "tacos"], "default": "pasta"}, {"id": "light", "type": "select", "options": ["window_north", "window_side", "golden_hour", "overhead_softbox", "candlelight"], "default": "window_side"}, {"id": "angle", "type": "select", "options": ["overhead", "45_degrees", "eye_level", "macro"], "default": "45_degrees"}, {"id": "props", "type": "number", "options": null, "default": 4}, {"id": "shots", "type": "number", "options": null, "default": 6}];
var lang=localStorage.getItem("ara1984-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type=fd.type==="checkbox"?"checkbox":"number";inp.step="any";}
    inp.id="in-"+fd.id;
    if(fd.type==="checkbox")inp.checked=!!fd.default;else inp.value=fd.default;
    lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);
    if(el)vals[fd.id]=fd.type==="checkbox"?el.checked:el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined){
    var el=document.getElementById("in-"+fd.id);
    if(fd.type==="checkbox")el.checked=vals[fd.id];else el.value=vals[fd.id];}});
}
function trCode(x){
  var prefs=["w_","s_","v_","opt_","f_"];
  for(var i=0;i<prefs.length;i++){var k=prefs[i]+x;if(t(k)!==k)return t(k);}
  return String(x).replace(/_/g," ");
}
function fmt(v){
  if(Array.isArray(v))return v.map(trCode).join(" · ");
  if(typeof v==="boolean")return v?t("v_yes"):t("v_no");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  if(typeof v==="string")return trCode(v);
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  if(data.error){var e=document.createElement("div");e.className="warn";e.textContent=data.error;out.appendChild(e);return;}
  Object.keys(data).forEach(function(k){
    if((k==="warnings"||k==="suggestions")&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"||k==="suggestions"){d.className="warn";
      d.textContent=(t("r_"+k)!=="r_"+k?t("r_"+k):k)+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!=="r_"+k?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);
    p[fd.id]=fd.type==="select"?el.value:(fd.type==="checkbox"?el.checked:Number(el.value));});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1984-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
