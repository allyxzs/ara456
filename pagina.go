package main

// paginaHTML é o quadro de chaves da portaria: parede verde-escura, quadro
// de madeira com moldura, fileiras de ganchos de latão numerados e uma
// etiqueta de papel pendurada em cada gancho (furo, barbante, leve giro).
// Ao lado, o livro de ocorrências pautado. Sem CDN, sem fonte externa.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 456 Chaveiro — quadro da portaria</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#2b2118;
       background:#22392e;background-image:repeating-linear-gradient(0deg,rgba(255,255,255,.025) 0 2px,transparent 2px 26px)}
  header{max-width:1180px;margin:0 auto;padding:26px 20px 6px;color:#f0e6cf}
  header h1{margin:0;font-size:34px;letter-spacing:.5px}
  header h1 .num{color:#d9b45b}
  header p.slogan{margin:4px 0 0;font-style:italic;font-size:18px;color:#cfe0d2}
  .placa{margin:14px 0 0;background:#f4ecd9;border:2px solid #8a6a2f;border-radius:4px;
         padding:10px 14px;font-size:14.5px;line-height:1.5;box-shadow:0 2px 0 rgba(0,0,0,.35)}
  .placa b{color:#7a2d1d}
  main{max-width:1180px;margin:0 auto;padding:18px 20px 40px}
  .balcao{display:flex;flex-wrap:wrap;gap:10px;align-items:center;background:#31473a;
          border:1px solid #16241c;border-radius:6px;padding:12px 14px;color:#f0e6cf}
  .balcao label{font-size:15px}
  .balcao input{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:15px;padding:8px 10px;
          border:1px solid #8a6a2f;border-radius:3px;background:#fffdf4;min-width:240px}
  button{font-family:inherit;font-size:15px;padding:8px 16px;border-radius:3px;cursor:pointer;
         border:1px solid #5b3a1e;background:#d9b45b;color:#2b2118;box-shadow:0 2px 0 #5b3a1e}
  button:active{transform:translateY(1px);box-shadow:0 1px 0 #5b3a1e}
  button.secundario{background:#f4ecd9}
  .quadro{margin-top:18px;background:#5b3a1e;border:6px solid #3f2812;border-radius:6px;
          padding:18px 18px 22px;box-shadow:inset 0 0 0 2px #7a5230,0 6px 18px rgba(0,0,0,.4)}
  .quadro .titulo{color:#f4ecd9;text-align:center;font-size:15px;letter-spacing:3px;
          text-transform:uppercase;margin:0 0 4px}
  .quadro .fonte{color:#e8d9b8;text-align:center;font-family:ui-monospace,Menlo,monospace;
          font-size:13px;margin:0 0 16px;word-break:break-all}
  .ganchos{display:grid;grid-template-columns:repeat(auto-fill,minmax(158px,1fr));gap:20px 14px}
  .gancho{text-align:center}
  .argola{width:26px;height:26px;margin:0 auto;border:4px solid #d9b45b;border-radius:50%;
          background:#4a2f16;color:#f4ecd9;font-family:ui-monospace,monospace;font-size:12px;
          line-height:19px;position:relative;z-index:2}
  .barbante{width:2px;height:16px;margin:-2px auto 0;background:#c9b48a}
  .etiqueta{background:#fff8e6;border:1px solid #c9b48a;border-radius:3px;padding:18px 9px 10px;
          position:relative;box-shadow:0 3px 6px rgba(0,0,0,.35);text-align:left;
          background-image:repeating-linear-gradient(0deg,transparent 0 21px,rgba(90,120,160,.18) 21px 22px)}
  .etiqueta::before{content:"";position:absolute;top:6px;left:50%;transform:translateX(-50%);
          width:11px;height:11px;border-radius:50%;background:#6f4725;border:2px solid #a33b2a}
  .gancho:nth-child(3n) .etiqueta{transform:rotate(-1.4deg)}
  .gancho:nth-child(3n+1) .etiqueta{transform:rotate(1.1deg)}
  .etiqueta .nome{font-family:ui-monospace,Menlo,monospace;font-size:13px;font-weight:bold;
          word-break:break-all;line-height:1.35}
  .etiqueta .tipo{font-family:ui-monospace,monospace;font-size:11.5px;color:#31597a;word-break:break-all}
  .etiqueta dl{margin:8px 0 0;font-size:12.5px;line-height:1.55}
  .etiqueta dt{display:inline;color:#6b6257}
  .etiqueta dd{display:inline;margin:0;font-family:ui-monospace,monospace}
  .etiqueta dd::after{content:"\A";white-space:pre}
  .selo{display:inline-block;margin-top:7px;padding:1px 7px;border-radius:8px;font-size:11px;
        font-family:ui-monospace,monospace;border:1px solid}
  .selo.ok{color:#2e6b4f;border-color:#2e6b4f;background:#e7f2e4}
  .selo.aviso{color:#8a5a00;border-color:#b7791f;background:#fdf0d0}
  .selo.ruim{color:#8f1d16;border-color:#b3261e;background:#fbe3df}
  .selo.info{color:#31597a;border-color:#31597a;background:#e3ecf5}
  .livro{margin-top:20px;background:#fffdf4;border:1px solid #c9b48a;border-radius:4px;
         padding:16px 20px 18px;box-shadow:0 4px 12px rgba(0,0,0,.3);
         background-image:repeating-linear-gradient(0deg,transparent 0 27px,rgba(90,120,160,.22) 27px 28px)}
  .livro h2{margin:0 0 6px;font-size:21px}
  .livro .veredito{font-style:italic;margin:0 0 10px}
  .livro ul{margin:0;padding-left:20px;line-height:1.9;font-size:15px}
  .sev{font-family:ui-monospace,monospace;font-size:12px;padding:0 6px;border-radius:3px;color:#fff}
  .sev.critico{background:#b3261e}.sev.alto{background:#c05621}
  .sev.aviso{background:#b7791f}.sev.info{background:#31597a}
  .erro{background:#fbe3df;border:1px solid #b3261e;border-radius:4px;padding:10px 14px;margin-top:16px}
  footer{max-width:1180px;margin:0 auto;padding:0 20px 30px;color:#cfe0d2;font-size:13.5px;line-height:1.6}
  code{font-family:ui-monospace,Menlo,monospace}
</style>
</head>
<body>
<header>
  <h1><span class="num">ARA 456</span> Chaveiro</h1>
  <p class="slogan">Cada chave no seu gancho, nenhum segredo na etiqueta.</p>
  <div class="placa"><b>Regra da portaria:</b> o Chaveiro inventaria só metadados —
  nome, tipo, idade, permissão e expiração de certificado público.
  <b>Chave privada nunca é aberta</b>, e arquivo que pode guardar segredo
  (<code>.pem</code>, <code>.key</code>, <code>.p12</code>) também não.
  Nada sai desta máquina: o quadro mora em <code>127.0.0.1:4560</code>.</div>
</header>
<main>
  <div class="balcao">
    <label for="pasta">Pasta do quadro:</label>
    <input id="pasta" value="~/.ssh" spellcheck="false">
    <button id="escanear" type="button">Pendurar etiquetas</button>
    <button id="demo" type="button" class="secundario">Ver quadro de demonstração</button>
    <span id="resumo" aria-live="polite"></span>
  </div>
  <div id="erro" class="erro" hidden></div>
  <section class="quadro" aria-label="Quadro de ganchos">
    <p class="titulo">Quadro de chaves</p>
    <p class="fonte" id="fonte">carregando a demonstração…</p>
    <div class="ganchos" id="ganchos"></div>
  </section>
  <section class="livro" aria-label="Livro de ocorrências">
    <h2>Livro de ocorrências</h2>
    <p class="veredito" id="veredito"></p>
    <ul id="achados"></ul>
  </section>
</main>
<footer>
  Como ler: cada gancho numerado guarda uma etiqueta. Selo verde = em ordem;
  âmbar = revisar; vermelho = agir agora. Idade é desde a última modificação
  do arquivo; expiração só aparece em certificado público. O Chaveiro não
  mostra blob de chave pública, comentário, fingerprint nem assunto de
  certificado — e não tem como mostrar chave privada, porque nunca a lê.
</footer>
<script>
"use strict";
const $ = id => document.getElementById(id);
function seloDe(item, achados){
  const meus = achados.filter(a => a.gancho === item.gancho);
  if (meus.some(a => a.severidade === "critico" || a.severidade === "alto"))
    return ["ruim", "agir agora"];
  if (meus.some(a => a.severidade === "aviso")) return ["aviso", "revisar"];
  if (meus.length) return ["info", "anotado"];
  return ["ok", "em ordem"];
}
function mostrar(rel){
  $("erro").hidden = true;
  $("fonte").textContent = rel.fonte + " · referência " + rel.referencia;
  const r = rel.resumo;
  $("resumo").textContent = r.total + " etiquetas · " + r.criticos + " críticos · " +
    r.altos + " altos · " + r.avisos + " avisos";
  const caixa = $("ganchos"); caixa.textContent = "";
  for (const item of rel.itens){
    const gancho = document.createElement("div"); gancho.className = "gancho";
    const argola = document.createElement("div"); argola.className = "argola";
    argola.textContent = item.gancho;
    const barbante = document.createElement("div"); barbante.className = "barbante";
    const et = document.createElement("div"); et.className = "etiqueta";
    const nome = document.createElement("div"); nome.className = "nome"; nome.textContent = item.nome;
    const tipo = document.createElement("div"); tipo.className = "tipo";
    tipo.textContent = item.categoria + " · " + item.tipo;
    const dl = document.createElement("dl");
    const linhas = [["permissão ", item.permissao], ["idade ", item.idade_dias + " dias"],
                    ["desde ", item.modificado_em]];
    if (item.expira_em) linhas.push(["expira ", item.expira_em + " (" + item.dias_para_expirar + "d)"]);
    for (const [k,v] of linhas){
      const dt = document.createElement("dt"); dt.textContent = k;
      const dd = document.createElement("dd"); dd.textContent = v;
      dl.append(dt, dd);
    }
    const [classe, texto] = seloDe(item, rel.achados);
    const selo = document.createElement("span"); selo.className = "selo " + classe;
    selo.textContent = texto; selo.title = item.observacao;
    et.append(nome, tipo, dl, selo);
    gancho.append(argola, barbante, et);
    caixa.appendChild(gancho);
  }
  $("veredito").textContent = rel.veredito;
  const lista = $("achados"); lista.textContent = "";
  if (!rel.achados.length){
    const li = document.createElement("li");
    li.textContent = "Nenhuma ocorrência registrada neste quadro.";
    lista.appendChild(li);
  }
  for (const a of rel.achados){
    const li = document.createElement("li");
    const sev = document.createElement("span"); sev.className = "sev " + a.severidade;
    sev.textContent = a.severidade.toUpperCase();
    li.append(sev, document.createTextNode(
      " gancho " + a.gancho + " · " + a.nome + " — " + a.mensagem));
    lista.appendChild(li);
  }
}
async function pedir(url, opcoes){
  const resp = await fetch(url, opcoes);
  const dados = await resp.json();
  if (!resp.ok) throw new Error(dados.erro || ("HTTP " + resp.status));
  return dados;
}
function falhar(e){ const el = $("erro"); el.hidden = false; el.textContent = "Ocorrência: " + e.message; }
$("demo").addEventListener("click", () => pedir("/api/demo").then(mostrar).catch(falhar));
$("escanear").addEventListener("click", () =>
  pedir("/api/scan", {method:"POST", headers:{"Content-Type":"application/json"},
        body: JSON.stringify({pasta: $("pasta").value})}).then(mostrar).catch(falhar));
pedir("/api/demo").then(mostrar).catch(falhar);
</script>
</body>
</html>
`
