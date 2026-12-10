@extends('layouts.app')
@section('title', 'Sala di controllo')
@section('nav')
<label>periodo
  <select id="range" aria-label="Periodo">
    <option value="15">ultimi 15 minuti</option>
    <option value="60" selected>ultimi 60 minuti</option>
    <option value="240">ultime 4 ore</option>
    <option value="1440">ultime 24 ore</option>
  </select>
</label>
<span id="stato" aria-live="polite">caricamento…</span>
@endsection
@section('content')
<div class="tabs" role="tablist" aria-label="Viste">
  <button role="tab" id="t-sala" aria-controls="p-sala" aria-selected="true">Sala di controllo</button>
  <button role="tab" id="t-ed" aria-controls="p-ed" aria-selected="false" tabindex="-1" data-lens="editore">Editore</button>
  <button role="tab" id="t-inv" aria-controls="p-inv" aria-selected="false" tabindex="-1" data-lens="investitore">Investitore</button>
  <button role="tab" id="t-q" aria-controls="p-q" aria-selected="false" tabindex="-1" data-lens="qualita">Qualità e filiera</button>
</div>
<main class="wrap" id="p-sala" role="tabpanel" aria-labelledby="t-sala">
  <p class="note">Vista dell'Ad Exchange, a scopo didattico: qui si vedono insieme vendite dell'editore e acquisti degli
    investitori. Nella realtà ciascuno vede solo il proprio lato. Aggiornamento ogni 5 secondi.</p>

  <section class="kpi" aria-label="Indicatori principali">
    <div class="card"><div class="l">Aste</div><div class="v" id="k-aste">—</div><div class="l">impression messe all'asta</div></div>
    <div class="card"><div class="l">Fill rate</div><div class="v" id="k-fill">—</div><div class="l" id="k-vendute">—</div></div>
    <div class="card"><div class="l">Ricavo editore</div><div class="v" id="k-ricavo">—</div><div class="l" id="k-ecpm">—</div></div>
    <div class="card"><div class="l">Spesa investitori</div><div class="v" id="k-spesa">—</div><div class="l" id="k-camp">—</div></div>
    <div class="card"><div class="l">Latenza p50 / p99</div><div class="v" id="k-lat">—</div><div class="l">tmax 100 ms</div></div>
    <div class="card"><div class="l">DSP in timeout</div><div class="v" id="k-to">—</div><div class="l" id="k-to-d">—</div></div>
  </section>

  <section class="two">
    <div class="card"><h2>Impression vinte al minuto, per DSP</h2>
      <div class="legend"><span><i class="dot" style="background:var(--alfa)"></i>alfa</span><span><i class="dot" style="background:var(--beta)"></i>beta</span><span><i class="dot" style="background:var(--lenta)"></i>lenta</span></div>
      <svg id="g-vinte" viewBox="0 0 560 210" width="100%" role="img" aria-label="Impression vinte al minuto per DSP"></svg></div>
    <div class="card"><h2>Latenza dell'asta (ms)</h2>
      <div class="legend"><span><i class="dot" style="background:var(--ink)"></i>p99</span><span><i class="dot" style="background:var(--alfa)"></i>p50</span><span><i class="dot" style="background:var(--crit)"></i>tmax</span></div>
      <svg id="g-lat" viewBox="0 0 560 210" width="100%" role="img" aria-label="Latenza dell'asta al minuto, p50 e p99"></svg></div>
  </section>

  <section class="two">
    <div class="card scroll"><h2>DSP (lato acquisto tecnico)</h2>
      <table><thead><tr><th>DSP</th><th class="n">richieste</th><th class="n">vinte</th><th class="n">speso €</th><th class="n">in timeout</th></tr></thead><tbody id="t-dsp"></tbody></table></div>
    <div class="card scroll"><h2>Campagne (Trading Desk)</h2>
      <p class="muted" style="margin:-4px 0 8px;font-size:12px">Contatori in memoria del Trading Desk: ripartono a ogni suo riavvio. I KPI qui sopra vengono dal registro MySQL e restano.</p>
      <table><thead><tr><th>campagna</th><th>investitore</th><th>DSP</th><th class="n">vinte</th><th class="n">speso / budget €</th><th class="n">eCPM €</th></tr></thead><tbody id="t-camp"></tbody></table></div>
  </section>

  <section class="card scroll"><h2>Transazioni (clic su un'asta per la radiografia)</h2>
    <table><thead><tr><th>ora</th><th>asta</th><th>slot</th><th>utente</th><th class="n">floor €</th><th>esito</th><th>campagna</th><th class="n">prezzo € CPM</th><th class="n">ms</th><th class="n">DSP in ritardo</th></tr></thead>
    <tbody id="t-tx"><tr><td colspan="10" class="muted">Nessuna asta ancora: apri http://gazzetta.local o avvia il traffico simulato.</td></tr></tbody></table>
  </section>
</main>
@include('partials.lenti')
@endsection
@push('script')
<script>
const DSP = {alfa: 'var(--alfa)', beta: 'var(--beta)', lenta: 'var(--lenta)'};
const eur = (v, d = 2) => new Intl.NumberFormat('it-IT', {minimumFractionDigits: d, maximumFractionDigits: d}).format(v);
const num = v => new Intl.NumberFormat('it-IT').format(v);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const $ = id => document.getElementById(id);
const tip = $('tip');
const toLocal = s => { const d = new Date(String(s).replace(' ', 'T') + 'Z'); return isNaN(d) ? s : d; };
const hhmm = s => { const d = toLocal(s); return d instanceof Date ? d.toLocaleTimeString('it-IT', {hour: '2-digit', minute: '2-digit'}) : s; };
const hhmmss = s => { const d = toLocal(s); return d instanceof Date ? d.toLocaleTimeString('it-IT') : s; };

function lineChart(svg, rows, series, opts) {
  const W = 560, H = 210, L = 40, R = 46, T = 10, B = 24;
  const ymax = Math.max(opts.min || 1, ...rows.flatMap(r => series.map(s => s.get(r)))) * 1.1;
  const x = i => L + (W - L - R) * (rows.length < 2 ? 0.5 : i / (rows.length - 1));
  const y = v => H - B - (H - B - T) * v / ymax;
  let g = '';
  for (let i = 0; i <= 4; i++) {
    const v = ymax * i / 4;
    g += `<line x1="${L}" x2="${W - R}" y1="${y(v)}" y2="${y(v)}" stroke="var(--grid)"/><text x="${L - 6}" y="${y(v) + 4}" text-anchor="end" font-size="10" fill="var(--ink2)">${Math.round(v)}</text>`;
  }
  if (opts.threshold && opts.threshold < ymax) {
    g += `<line x1="${L}" x2="${W - R}" y1="${y(opts.threshold)}" y2="${y(opts.threshold)}" stroke="var(--crit)" stroke-dasharray="4 3"/><text x="${W - R + 4}" y="${y(opts.threshold) + 4}" font-size="10" fill="var(--crit)">tmax</text>`;
  }
  if (!rows.length) {
    g += `<text x="${W / 2}" y="${H / 2}" text-anchor="middle" fill="var(--ink2)" font-size="13">Nessun dato nel periodo</text>`;
    svg.innerHTML = g; svg.onmousemove = null; return;
  }
  const step = Math.max(1, Math.ceil(rows.length / 6));
  rows.forEach((r, i) => { if (i % step === 0) g += `<text x="${x(i)}" y="${H - 6}" text-anchor="middle" font-size="10" fill="var(--ink2)">${hhmm(r.minuto + ':00')}</text>`; });
  const labels = series.map(s => ({name: s.name, y: y(s.get(rows[rows.length - 1])) + 4})).sort((a, b) => a.y - b.y);
  for (let i = 1; i < labels.length; i++) labels[i].y = Math.max(labels[i].y, labels[i - 1].y + 12);
  series.forEach(s => {
    const pts = rows.map((r, i) => `${x(i).toFixed(1)},${y(s.get(r)).toFixed(1)}`).join(' ');
    g += rows.length > 1 ? `<polyline fill="none" stroke="${s.color}" stroke-width="2" stroke-linejoin="round" points="${pts}"/>` : `<circle cx="${x(0)}" cy="${y(s.get(rows[0]))}" r="4" fill="${s.color}"/>`;
  });
  labels.forEach(l => { g += `<text x="${W - R + 4}" y="${l.y}" font-size="11" fill="var(--ink)">${l.name}</text>`; });
  g += `<line id="${svg.id}-x" x1="0" x2="0" y1="${T}" y2="${H - B}" stroke="var(--ink2)" visibility="hidden"/>`;
  svg.innerHTML = g;
  const cross = svg.querySelector('line[id$="-x"]');
  svg.onmousemove = e => {
    const box = svg.getBoundingClientRect();
    const px = (e.clientX - box.left) * W / box.width;
    const i = Math.max(0, Math.min(rows.length - 1, Math.round((px - L) / ((W - L - R) / Math.max(1, rows.length - 1)))));
    cross.setAttribute('x1', x(i)); cross.setAttribute('x2', x(i)); cross.setAttribute('visibility', 'visible');
    tip.innerHTML = `<b>${hhmm(rows[i].minuto + ':00')}</b><br>` + series.map(s => `<i class="dot" style="background:${s.color}"></i>${s.name}: ${opts.fmt(s.get(rows[i]))}`).join('<br>');
    tip.style.display = 'block'; tip.style.left = (e.clientX + 14) + 'px'; tip.style.top = (e.clientY + 14) + 'px';
  };
  svg.onmouseleave = () => { tip.style.display = 'none'; cross.setAttribute('visibility', 'hidden'); };
}

function render(d) {
  const k = d.kpi;
  $('k-aste').textContent = num(k.aste);
  $('k-fill').textContent = eur(k.fill_rate, 1) + '%';
  $('k-vendute').textContent = `${num(k.vendute)} vendute`;
  $('k-ricavo').textContent = '€ ' + eur(k.ricavo_eur, 4);
  $('k-ecpm').textContent = 'eCPM € ' + eur(k.ecpm_eur);
  const spesa = Object.values(d.dsp).reduce((a, x) => a + x.speso_eur, 0);
  $('k-spesa').textContent = '€ ' + eur(spesa, 4);
  $('k-camp').textContent = `${d.campagne.filter(c => c.impression_vinte > 0).length} campagne con acquisti`;
  $('k-lat').textContent = `${eur(k.latenza_p50_ms, 1)} / ${eur(k.latenza_p99_ms, 1)} ms`;
  const req = Object.values(d.dsp).reduce((a, x) => a + x.richieste, 0);
  const late = Object.values(d.dsp).reduce((a, x) => a + x.richieste * x.timeout_pct / 100, 0);
  $('k-to').textContent = req ? eur(100 * late / req, 1) + '%' : '—';
  $('k-to-d').textContent = `${num(Math.round(late))} su ${num(req)} richieste alle DSP`;

  lineChart($('g-vinte'), d.per_minuto, Object.entries(DSP).map(([n, c]) => ({name: n, color: c, get: r => r.vinte[n] || 0})), {fmt: v => num(v), min: 4});
  lineChart($('g-lat'), d.per_minuto, [
    {name: 'p99', color: 'var(--ink)', get: r => r.p99},
    {name: 'p50', color: 'var(--alfa)', get: r => r.p50},
  ], {fmt: v => eur(v, 1) + ' ms', threshold: 100, min: 110});

  $('t-dsp').innerHTML = Object.entries(d.dsp).map(([n, x]) => `<tr><td><i class="dot" style="background:${DSP[n] || 'var(--ink2)'}"></i>${esc(n)}</td><td class="n">${num(x.richieste)}</td><td class="n">${num(x.vinte)}</td><td class="n">${eur(x.speso_eur, 4)}</td><td class="n">${eur(x.timeout_pct, 1)}%</td></tr>`).join('');
  $('t-camp').innerHTML = d.campagne.length ? d.campagne.map(c => `<tr><td>${esc(c.campagna)}</td><td>${esc(c.investitore)}</td><td><i class="dot" style="background:${DSP[c.dsp] || 'var(--ink2)'}"></i>${esc(c.dsp)}</td><td class="n">${num(c.impression_vinte)}</td><td class="n">${eur(c.speso_eur, 4)} / ${eur(c.budget_eur)}</td><td class="n">${esc(c.ecpm_eur)}</td></tr>`).join('')
    : '<tr><td colspan="6" class="muted">Trading Desk non raggiungibile</td></tr>';
  if (d.transazioni.length) {
    $('t-tx').innerHTML = d.transazioni.map(t => `<tr><td>${hhmmss(t.ora)}</td><td><a href="/aste/${encodeURIComponent(t.request_id)}">${esc(t.request_id)}</a></td><td>${esc(t.slot)} <span class="muted">${esc(t.formato)}</span></td><td>${esc(t.utente || 'anonimo')}</td><td class="n">${eur(t.floor)}</td><td>${t.venduta ? `<i class="dot" style="background:${DSP[t.dsp] || 'var(--ink2)'}"></i>vince ${esc(t.dsp)}` : '<span class="muted">invenduta</span>'}</td><td>${esc(t.campagna || '—')}</td><td class="n">${t.prezzo === null ? '—' : eur(t.prezzo)}</td><td class="n">${eur(t.ms, 1)}</td><td class="n">${t.in_ritardo}</td></tr>`).join('');
  }
}

async function refresh() {
  try {
    const r = await fetch('/api/summary?minutes=' + $('range').value, {headers: {Accept: 'application/json'}});
    if (r.status === 401) { location.href = '/login'; return; }
    if (!r.ok) throw new Error('HTTP ' + r.status);
    render(await r.json());
    $('stato').textContent = 'aggiornato alle ' + new Date().toLocaleTimeString('it-IT');
  } catch (e) {
    $('stato').textContent = 'errore di aggiornamento: ' + e.message;
  }
}
$('range').addEventListener('change', refresh);
refresh();
setInterval(refresh, 5000);
</script>
@endpush
