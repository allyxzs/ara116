package main

// Página única, sem CDN: grafite escuro, vidro, neon lima, medidor de
// força de senha como número-herói. A senha digitada só vai para
// 127.0.0.1, não é guardada nem registrada.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 116 · Segurança Digital Básica</title>
<style>
  * { box-sizing: border-box; margin: 0; }
  body { font-family: "Segoe UI", system-ui, sans-serif; color: #f4f4f5; min-height: 100vh;
    background: radial-gradient(900px 480px at 88% -12%, rgba(182,255,60,.14) 0%, transparent 60%),
                linear-gradient(165deg, #1c1d22, #121317 75%); padding: 26px 18px 44px; }
  .wrap { max-width: 1120px; margin: 0 auto; }
  header { display: flex; flex-wrap: wrap; gap: 14px; align-items: flex-end; justify-content: space-between; }
  h1 { font-size: clamp(27px, 4vw, 40px); letter-spacing: -.5px; }
  h1 .n { color: #b6ff3c; text-shadow: 0 0 22px rgba(182,255,60,.55); }
  .sub { color: #a1a1aa; margin-top: 6px; max-width: 620px; line-height: 1.5; }
  nav { display: flex; gap: 8px; }
  nav button { background: rgba(255,255,255,.06); color: #e4e4e7; border: 1px solid rgba(182,255,60,.3);
    padding: 9px 18px; border-radius: 999px; cursor: pointer; font-size: 14px; }
  nav button.ativo { background: #b6ff3c; color: #1a2e05; font-weight: 800; }
  .grade { display: grid; grid-template-columns: 380px 1fr; gap: 18px; margin-top: 22px; }
  @media (max-width: 860px) { .grade { grid-template-columns: 1fr; } }
  .vidro { background: rgba(255,255,255,.05); border: 1px solid rgba(255,255,255,.12);
    border-radius: 24px; padding: 24px; backdrop-filter: blur(14px);
    box-shadow: 0 18px 44px rgba(0,0,0,.45); }
  .medidor { text-align: center; }
  .pontos { font-size: 110px; font-weight: 800; line-height: 1; color: #b6ff3c;
    text-shadow: 0 0 36px rgba(182,255,60,.45); }
  .pontos small { font-size: 28px; color: #a1a1aa; }
  .nivel { font-size: 22px; font-weight: 700; margin-top: 4px; }
  .barra { height: 16px; border-radius: 999px; background: rgba(255,255,255,.09);
    margin-top: 18px; overflow: hidden; }
  .barra div { height: 100%; width: 0; border-radius: 999px; transition: width .5s, background .5s;
    background: linear-gradient(90deg, #f87171, #fbbf24, #b6ff3c); }
  .tempo { color: #a1a1aa; margin-top: 12px; line-height: 1.5; }
  .campo { display: flex; gap: 10px; margin-top: 6px; }
  input[type=password], input[type=text] { flex: 1; background: rgba(0,0,0,.45); color: #fafafa;
    border: 1px solid rgba(182,255,60,.35); border-radius: 16px; padding: 15px 16px;
    font-size: 17px; font-family: ui-monospace, monospace; }
  .olho { background: rgba(255,255,255,.07); color: #e4e4e7; border: 1px solid rgba(255,255,255,.18);
    border-radius: 16px; padding: 0 18px; cursor: pointer; font-size: 14px; }
  .rotulo { color: #b6ff3c; font-size: 12px; font-weight: 800; letter-spacing: 1.8px;
    text-transform: uppercase; margin: 18px 0 10px; }
  .rotulo:first-child { margin-top: 0; }
  ul.lista { list-style: none; display: grid; gap: 9px; line-height: 1.5; }
  ul.lista li { background: rgba(0,0,0,.28); border-radius: 14px; padding: 11px 14px; }
  .mau { color: #fca5a5; } .bom { color: #bef264; }
  .privacidade { color: #a1a1aa; font-size: 13.5px; line-height: 1.55; margin-top: 16px;
    border: 1px dashed rgba(182,255,60,.4); border-radius: 14px; padding: 12px 14px; }
  .habito { display: flex; gap: 12px; align-items: flex-start; background: rgba(0,0,0,.28);
    border-radius: 16px; padding: 14px; margin-bottom: 10px; cursor: pointer; }
  .habito input { width: 20px; height: 20px; accent-color: #b6ff3c; margin-top: 2px; }
  .habito b { display: block; } .habito span { color: #a1a1aa; font-size: 14px; line-height: 1.45; }
  .habito .peso { margin-left: auto; color: #b6ff3c; font-weight: 800; white-space: nowrap; }
  .placar { display: flex; align-items: baseline; gap: 14px; margin-bottom: 16px; }
  .placar .num { font-size: 58px; font-weight: 800; line-height: 1; }
  textarea { width: 100%; min-height: 110px; background: rgba(0,0,0,.45); color: #fafafa;
    border: 1px solid rgba(182,255,60,.35); border-radius: 16px; padding: 14px;
    font-size: 15px; font-family: inherit; resize: vertical; }
  .acao { margin-top: 14px; background: linear-gradient(90deg, #b6ff3c, #84cc16); color: #1a2e05;
    border: 0; border-radius: 999px; padding: 14px 26px; font-size: 15px; font-weight: 800; cursor: pointer; }
  .oculto { display: none; }
  footer { color: #71717a; font-size: 13px; margin-top: 26px; text-align: center; }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1><span class="n">116</span> · Segurança Digital Básica</h1>
      <p class="sub">Senhas, golpes e hábitos seguros para todos. Teste uma senha (só local), marque seus hábitos e cole uma mensagem suspeita para farejar golpe.</p>
    </div>
    <nav>
      <button class="ativo" data-aba="senha">Senha</button>
      <button data-aba="habitos">Hábitos</button>
      <button data-aba="golpe">Farejar golpe</button>
    </nav>
  </header>

  <section id="aba-senha" class="grade">
    <div class="vidro medidor">
      <div class="pontos"><span id="pontos">—</span><small>/100</small></div>
      <div class="nivel" id="nivel">digite uma senha de teste</div>
      <div class="barra"><div id="barra"></div></div>
      <p class="tempo" id="tempo"></p>
    </div>
    <div class="vidro">
      <div class="rotulo">Senha para testar (inventada, de preferência)</div>
      <div class="campo">
        <input type="password" id="senha" placeholder="ex.: rio pedra nuvem bicicleta 42" autocomplete="off">
        <button class="olho" id="olho">mostrar</button>
      </div>
      <div class="rotulo">O que a análise achou</div>
      <ul class="lista" id="achados"><li>Comprimento vence complexidade: frase-senha longa ganha de senha curta e esquisita.</li></ul>
      <p class="privacidade">Privacidade: a senha digitada vai só para 127.0.0.1 (esta máquina), não é guardada, não é registrada e some ao fechar a página. Mesmo assim, prefira testar uma senha inventada — e nunca digite sua senha real em site nenhum que prometa “testar”.</p>
    </div>
  </section>

  <section id="aba-habitos" class="oculto" style="margin-top:22px">
    <div class="vidro">
      <div class="placar"><span class="num" id="hab-pontos">0</span><span id="hab-nivel">marque o que você já faz</span></div>
      <div id="hab-lista"></div>
    </div>
  </section>

  <section id="aba-golpe" class="oculto" style="margin-top:22px">
    <div class="vidro">
      <div class="rotulo">Cole a mensagem suspeita</div>
      <textarea id="mensagem" placeholder="Ex.: URGENTE: sua conta será bloqueada! Clique aqui e informe o código de verificação."></textarea>
      <button class="acao" id="farejar">Farejar sinais de golpe</button>
      <div class="placar" style="margin-top:20px"><span class="num" id="risco">—</span><span id="risco-nivel"></span></div>
      <ul class="lista" id="sinais"></ul>
      <p class="privacidade" id="conselho">Isto procura sinais conhecidos — não é veredito. Na dúvida, confirme por outro canal antes de clicar ou pagar.</p>
    </div>
  </section>

  <footer>ARA 116 roda só em 127.0.0.1:1160 · nada sai da sua máquina · estimativa educacional, não garantia</footer>
</div>
<script>
const $ = (id) => document.getElementById(id);
document.querySelectorAll("nav button").forEach((b) => b.onclick = () => {
  document.querySelectorAll("nav button").forEach((x) => x.classList.remove("ativo"));
  b.classList.add("ativo");
  ["senha", "habitos", "golpe"].forEach((a) => $("aba-" + a).classList.toggle("oculto", a !== b.dataset.aba));
});
$("olho").onclick = () => {
  const campo = $("senha");
  campo.type = campo.type === "password" ? "text" : "password";
  $("olho").textContent = campo.type === "password" ? "mostrar" : "esconder";
};
let espera;
$("senha").addEventListener("input", () => {
  clearTimeout(espera);
  espera = setTimeout(async () => {
    const senha = $("senha").value;
    if (!senha) return;
    const resp = await fetch("/api/avaliar", { method: "POST",
      headers: { "content-type": "application/json" }, body: JSON.stringify({ senha }) });
    const a = await resp.json();
    $("pontos").textContent = a.pontos;
    $("pontos").style.color = a.pontos < 45 ? "#f87171" : a.pontos < 65 ? "#fbbf24" : "#b6ff3c";
    $("nivel").textContent = a.nivel + " · " + a.comprimento + " caracteres · ~" + Math.round(a.entropia_bits) + " bits";
    $("barra").style.width = a.pontos + "%";
    $("tempo").textContent = "Força bruta offline (estimativa grosseira): " + a.tempo_estimado + ".";
    $("achados").innerHTML =
      (a.problemas || []).map((p) => '<li class="mau">✗ ' + p + "</li>").join("") +
      (a.acertos || []).map((p) => '<li class="bom">✓ ' + p + "</li>").join("") +
      a.dicas.map((d) => "<li>" + d + "</li>").join("");
  }, 250);
});
fetch("/api/demo").then((r) => r.json()).then((d) => {
  $("hab-lista").innerHTML = d.habitos.map((h) =>
    '<label class="habito"><input type="checkbox" value="' + h.id + '"><span><b>' + h.texto +
    "</b><span>" + h.porque + '</span></span><span class="peso">+' + h.peso + "</span></label>").join("");
  document.querySelectorAll("#hab-lista input").forEach((c) => c.onchange = async () => {
    const feitos = [...document.querySelectorAll("#hab-lista input:checked")].map((x) => x.value);
    const resp = await fetch("/api/habitos", { method: "POST",
      headers: { "content-type": "application/json" }, body: JSON.stringify({ feitos }) });
    const r = await resp.json();
    $("hab-pontos").textContent = r.pontos;
    $("hab-nivel").textContent = "/100 — " + r.nivel;
  });
});
$("farejar").onclick = async () => {
  const resp = await fetch("/api/mensagem", { method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ texto: $("mensagem").value }) });
  const r = await resp.json();
  $("risco").textContent = r.risco;
  $("risco").style.color = r.risco === 0 ? "#b6ff3c" : r.risco < 40 ? "#fbbf24" : "#f87171";
  $("risco-nivel").textContent = "/100 de risco — " + r.nivel;
  $("sinais").innerHTML = (r.sinais || []).map((s) => '<li class="mau">⚠ ' + s + "</li>").join("");
  $("conselho").textContent = r.conselho;
};
</script>
</body>
</html>
`
