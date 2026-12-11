{{-- Schede Editore / Investitore / Qualità: dati da /api/lenti, disegnati qui; perché e misure nel vault (programmatic-lab-piano-lezioni-4-7). --}}
@push('style')
:root{--ssp-a:#f2a600;--ssp-b:#ee7fac;--ssp-c:#6a4ce2}
[hidden]{display:none!important}
.tabs{display:flex;gap:4px;border-bottom:1px solid var(--line);background:var(--surf);padding:0 20px}
.tabs [role=tab]{font:600 13px system-ui;border:0;background:none;padding:10px 14px;border-bottom:3px solid transparent;cursor:pointer;color:var(--ink2)}
.tabs [role=tab][aria-selected=true]{color:var(--ink);border-color:var(--acc)}
.share{height:22px;display:flex;gap:2px}.share i{display:block;height:100%;border-radius:2px;min-width:2px}
.hbar{display:grid;grid-template-columns:150px 1fr 80px;gap:8px;align-items:center;margin:6px 0;font-size:13px}.hbar .t{height:16px;border-radius:0 4px 4px 0;background:var(--ink)}
.bullet{position:relative;height:12px;background:var(--grid);border-radius:2px;width:140px}.bullet i{position:absolute;left:0;top:3px;height:6px;background:var(--ink);border-radius:2px}.bullet b{position:absolute;top:-2px;width:2px;height:16px;background:var(--acc)}
.badge{font-size:12px;padding:1px 6px;border-radius:3px;border:1px solid var(--line);white-space:nowrap}.badge.ok{border-color:var(--ok);color:var(--ok)}.badge.ko{border-color:var(--crit);color:var(--crit)}
.empty{color:var(--ink2);font-size:13px}
@endpush

<main class="wrap" id="p-ed" role="tabpanel" aria-labelledby="t-ed" hidden>
  <section class="kpi" id="ed-kpi" aria-label="Indicatori dell'editore"></section>
  <section class="two">
    <div class="card"><h2>Chi vince l'opportunità finale (header bidding)</h2><div id="ed-win"></div></div>
    <div class="card"><h2>Header bidding contro waterfall</h2><div id="ed-modes"></div></div>
  </section>
  <section class="card scroll"><h2>Aste interne per SSP</h2>
    <table><thead><tr><th>SSP</th><th class="n">vinte</th><th class="n">perse</th><th class="n">senza offerte</th><th class="n">in ritardo</th><th class="n">errore</th><th class="n">non interpellata</th></tr></thead><tbody id="ed-inner"></tbody></table></section>
</main>

<main class="wrap" id="p-inv" role="tabpanel" aria-labelledby="t-inv" hidden>
  <section class="kpi" id="inv-kpi" aria-label="Indicatori degli investitori"></section>
  <section class="card scroll"><h2>Campagne: risultato e ritmo di spesa</h2>
    <table><thead><tr><th>campagna</th><th>DSP</th><th class="n">fatturate</th><th class="n">speso €</th><th class="n">visite</th><th class="n">conv.</th><th class="n">CPA €</th><th class="n">ROAS</th><th>pacing <span class="muted">(barra = speso, tacca = atteso)</span></th><th>ritmo</th></tr></thead><tbody id="inv-camp"></tbody></table>
    <p class="muted" style="font-size:12px">Contatori del Trading Desk, in memoria. Il ROAS a tre cifre è un artefatto didattico: ordine da 60 € contro una spesa di centesimi.</p></section>
</main>

<main class="wrap" id="p-q" role="tabpanel" aria-labelledby="t-q" hidden>
  <section class="kpi" id="q-kpi" style="grid-template-columns:repeat(3,minmax(0,1fr))" aria-label="Indicatori di qualità"></section>
  <section class="two">
    <div class="card scroll"><h2>ads.txt e sellers.json nella cache delle DSP</h2>
      <table><thead><tr><th>sistema</th><th>account</th><th>relazione</th><th>sellers.json</th></tr></thead><tbody id="q-ads"></tbody></table>
      <p class="muted" style="font-size:12px" id="q-upd"></p></div>
    <div class="card"><h2>Perché le DSP non hanno offerto</h2><div id="q-why"></div></div>
  </section>
  <section class="card scroll" id="q-sivt"><h2>Antifrode sul bus (SIVT): utenti che passano il filtro dei bot ma non si comportano da persone</h2>
    <div class="kpi" id="q-sivt-kpi" style="grid-template-columns:repeat(4,minmax(0,1fr));padding:0;margin-bottom:12px"></div>
    <div class="two" style="padding:0">
      <div><h2>Utenti segnalati</h2><table><thead><tr><th>utente</th><th>regola</th><th class="n">eventi segnalati</th><th class="n">€ non validi</th></tr></thead><tbody id="q-sivt-users"></tbody></table></div>
      <div><h2>Per campagna</h2><table><thead><tr><th>campagna</th><th class="n">fatturate</th><th class="n">non valide</th><th class="n">speso €</th><th class="n">€ non validi</th></tr></thead><tbody id="q-sivt-camp"></tbody></table></div>
    </div>
    <p class="muted" style="font-size:12px">Il servizio antifrode legge <code>ad.events</code> da Redpanda come consumer group e pubblica gli allarmi su <code>fraud.alerts</code>; ClickHouse consuma entrambi i topic. Regole: almeno 10 clic in un minuto, oppure CTR ≥ 50% su almeno 5 impression in dieci minuti. Le impression segnalate sono già fatturate: nella realtà diventano un rimborso.</p></section>
  <section class="card scroll"><h2>Verifica di filiera per DSP</h2>
    <table><thead><tr><th>DSP</th><th>verifica</th><th>SPO</th><th class="n">richieste</th><th class="n">non autorizzate</th><th class="n">nodo non verificabile</th><th class="n">SPO</th><th class="n">bot</th><th class="n">altro</th><th class="n">richieste per opportunità</th><th class="n">repliche</th></tr></thead><tbody id="q-dsp"></tbody></table></section>
</main>

@push('script')
<script>
(() => {
const $ = id => document.getElementById(id);
const fmt = (v, d = 2) => new Intl.NumberFormat('it-IT', {minimumFractionDigits: d, maximumFractionDigits: d}).format(v);
const int = v => new Intl.NumberFormat('it-IT').format(v);
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const tile = (l, v, sub) => `<div class="card"><div class="l">${l}</div><div class="v">${v}</div><div class="l">${sub}</div></div>`;
const DSPC = {alfa: 'var(--alfa)', beta: 'var(--beta)', lenta: 'var(--lenta)'};
const tabs = [...document.querySelectorAll('.tabs [role=tab]')];
let current = null;

function show(tab) {
  tabs.forEach(t => { const on = t === tab; t.setAttribute('aria-selected', on); t.tabIndex = on ? 0 : -1; $(t.getAttribute('aria-controls')).hidden = !on; });
  current = tab.dataset.lens || null;
  history.replaceState(null, '', tab.dataset.lens ? '#' + tab.dataset.lens : location.pathname);
  if (current) load();
}
tabs.forEach((t, i) => {
  t.addEventListener('click', () => show(t));
  t.addEventListener('keydown', e => { const d = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0; if (d) { const n = tabs[(i + d + tabs.length) % tabs.length]; n.focus(); show(n); } });
});

function publisher(e) {
  const hb = e.modalita.header_bidding;
  $('ed-kpi').innerHTML = hb ? [
    tile('Opportunità', int(hb.opportunita), 'decisioni in header bidding'),
    tile('Fill rate', fmt(hb.fill_pct, 1) + '%', `${int(hb.vendute)} vendute`),
    tile('Ricavo netto', '€ ' + fmt(hb.ricavo_eur, 4), 'eCPM netto € ' + fmt(hb.ecpm_eur)),
    tile('Commissioni SSP', fmt(hb.commissioni_pct, 1) + '%', 'del lordo pagato dalle DSP'),
    tile('Latenza p50 / p95', `${fmt(hb.latenza_p50_ms, 0)} / ${fmt(hb.latenza_p95_ms, 0)} ms`, 'decisione dell\'ad server'),
    tile('SSP che vincono', `${['ssp-a','ssp-b','ssp-c'].filter(s => e.vincitori[s] > 0).length} su 3`, ['ssp-a','ssp-b','ssp-c'].filter(s => !e.vincitori[s]).map(s => s + ' mai').join(', ') || 'tutte almeno una volta'),
  ].join('') : '<div class="card empty">Nessuna decisione in header bidding nel periodo: apri gazzetta.local o avvia il simulatore.</div>';
  const w = e.vincitori, tot = Object.values(w).reduce((a, b) => a + b, 0);
  const parts = [['ssp-a', 'var(--ssp-a)'], ['ssp-b', 'var(--ssp-b)'], ['ssp-c', 'var(--ssp-c)'], ['invendute', 'var(--grid)']];
  $('ed-win').innerHTML = tot ? `<div class="share" role="img" aria-label="${parts.map(([k]) => k + ' ' + w[k]).join(', ')}">${parts.filter(([k]) => w[k]).map(([k, c]) => `<i style="flex:${w[k]};background:${c}" data-tip="${k}: <b>${int(w[k])}</b> (${fmt(100 * w[k] / tot, 0)}%)"></i>`).join('')}</div>
    <div class="legend" style="margin-top:6px">${parts.map(([k, c]) => `<span><i class="dot" style="background:${c}"></i>${k} ${int(w[k])}</span>`).join('')}</div>` : '<p class="empty">Nessuna opportunità nel periodo.</p>';
  const modes = Object.entries(e.modalita), max = Math.max(0, ...modes.map(([, m]) => m.rpm_eur));
  $('ed-modes').innerHTML = modes.length ? modes.map(([k, m]) => `<div class="hbar"><span>${k === 'header_bidding' ? 'header bidding' : k}</span><div class="t" style="width:${max ? Math.max(1, 100 * m.rpm_eur / max) : 1}%;background:${k === 'header_bidding' ? 'var(--ink)' : 'var(--ink2)'}" data-tip="${int(m.opportunita)} opportunità · fill ${fmt(m.fill_pct, 1)}% · eCPM € ${fmt(m.ecpm_eur)} · ricavo € ${fmt(m.ricavo_eur, 4)}"></div><b>€ ${fmt(m.rpm_eur)}</b></div>`).join('')
    + `<p class="muted" style="font-size:12px">Ricavo netto ogni 1000 opportunità (RPM): confrontabile anche con volumi diversi. Il confronto giusto resta sullo stesso traffico: <code>MODE=waterfall</code> e <code>MODE=header_bidding</code> col simulatore, stesso seme.</p>`
    : '<p class="empty">Nessuna decisione nel periodo.</p>';
  const inner = Object.entries(e.aste_interne);
  $('ed-inner').innerHTML = inner.length ? inner.map(([s, x]) => `<tr><td><i class="dot" style="background:var(--${esc(s)}, var(--ink2))"></i>${esc(s)}</td>${['won','lost','no_fill','late','error','not_asked'].map(k => `<td class="n">${int(x[k] || 0)}</td>`).join('')}</tr>`).join('') : '<tr><td colspan="7" class="muted">Nessuna asta interna nel periodo.</td></tr>';
}

function buyer(i) {
  $('inv-kpi').innerHTML = [
    tile('Impression fatturate', int(i.impression), 'alla billing notice, non alla vittoria'),
    tile('Viewable', fmt(i.viewable_pct, 0) + '%', `${int(i.viewable)} su ${int(i.misurabili)} misurabili`),
    tile('vCPM', '€ ' + fmt(i.vcpm_eur), 'spesa / viewable × 1000'),
    tile('CTR', fmt(i.ctr_pct, 1) + '%', `${int(i.clic)} clic`),
    tile('Conversioni', int(i.conversioni), 'Trading Desk, dall\'ultimo riavvio'),
    tile('Spesa', '€ ' + fmt(i.speso_eur, 4), 'somma delle impression fatturate'),
  ].join('');
  $('inv-camp').innerHTML = i.campagne.length ? i.campagne.map(c => {
    const even = c.pacing === 'even', spent = Number(c.speso_eur) || 0, exp = Number(c.atteso_eur) || 0, scale = Math.max(spent, exp) * 1.25 || 1;
    const bullet = even ? `<div class="bullet" role="img" aria-label="speso ${fmt(spent, 4)} contro atteso ${fmt(exp, 4)}" data-tip="speso € ${fmt(spent, 4)} · atteso € ${fmt(exp, 4)}"><i style="width:${100 * spent / scale}%"></i><b style="left:${100 * exp / scale}%"></b></div>` : '<span class="muted">asap</span>';
    const r = c.ritmo === 'underpacing' ? '<span class="badge ko">▼ underpacing</span>' : c.ritmo === 'overpacing' ? '<span class="badge ko">▲ overpacing</span>' : c.ritmo === 'in linea' ? '<span class="badge ok">✓ in linea</span>' : '—';
    return `<tr><td>${esc(c.campagna)}</td><td><i class="dot" style="background:${DSPC[c.dsp] || 'var(--ink2)'}"></i>${esc(c.dsp)}</td><td class="n">${int(c.impression_vinte)}</td><td class="n">${fmt(spent, 4)}</td><td class="n">${int(c.visite || 0)}</td><td class="n">${int(c.conversioni || 0)}</td><td class="n">${esc(c.cpa_eur ?? '—')}</td><td class="n">${esc(c.roas ?? '—')}</td><td>${bullet}</td><td>${r}</td></tr>`;
  }).join('') : '<tr><td colspan="10" class="muted">Trading Desk non raggiungibile.</td></tr>';
}

const WHY = [['spo', 'SPO (percorso rivenditore)'], ['non_autorizzato', 'non autorizzate (ads.txt)'], ['nodo_non_verificabile', 'nodo non verificabile'], ['givt', 'bot (GIVT)']];
function quality(q) {
  const tot = q.rifiutate_totale || {};
  $('q-kpi').innerHTML = [
    tile('Bot scartati dall\'ad server', q.givt_filtrate === null ? '—' : int(q.givt_filtrate), q.givt_filtrate === null ? 'ad server non raggiungibile' : 'prima dell\'asta, mai fatturati'),
    tile('ssp-x si spaccia per gazzetta.local', `${int(q.contraffatte.vendute)} vendute`, `su ${int(q.contraffatte.tentate)} aste tentate: ogni vendita è una DSP con la verifica spenta`),
    tile('File pubblici in cache', q.filiera ? (q.filiera.fonti_mancanti ? `<span class="badge ko">✕ ${q.filiera.fonti_mancanti} mancanti</span>` : '<span class="badge ok">✓ completi</span>') : '—', q.filiera ? 'cache della DSP alfa' : 'DSP non raggiungibile'),
  ].join('');
  const f = q.filiera;
  if (f) {
    const lines = Object.entries(f.ads_txt || {}).flatMap(([site, ls]) => ls.map(l => ({site, ...l})));
    const seller = (asi, sid) => ((f.sellers || {})[asi]?.sellers || []).find(s => s.seller_id === sid);
    $('q-ads').innerHTML = lines.map(l => { const s = seller(l.dominio, l.account); return `<tr><td><i class="dot" style="background:var(--${esc(l.dominio.replace('.example', ''))}, var(--ink2))"></i>${esc(l.dominio)}</td><td>${esc(l.account)}</td><td>${esc(l.relazione)}</td><td>${s ? `<span class="badge ok">✓ ${esc(s.seller_type)}</span>` : '<span class="badge ko">✕ assente</span>'}</td></tr>`; }).join('')
      + Object.keys(f.sellers || {}).filter(asi => asi.startsWith('ssp-') && !lines.some(l => l.dominio === asi)).map(asi => `<tr><td>${esc(asi)}</td><td>${esc((f.sellers[asi].sellers || []).map(s => s.seller_id).join(', '))}</td><td class="muted">assente da ads.txt</td><td><span class="badge ko">✕ non autorizzato</span></td></tr>`).join('');
    $('q-upd').textContent = f.aggiornata && !f.aggiornata.startsWith('0001') ? 'Ultimo caricamento completo: ' + new Date(f.aggiornata).toLocaleTimeString('it-IT') + '. Le DSP non scaricano i file durante l\'asta.' : 'Cache mai caricata per intero.';
  } else {
    $('q-ads').innerHTML = '<tr><td colspan="4" class="muted">DSP non raggiungibile.</td></tr>'; $('q-upd').textContent = '';
  }
  const max = Math.max(0, ...WHY.map(([k]) => tot[k] || 0));
  $('q-why').innerHTML = WHY.map(([k, l]) => `<div class="hbar"><span>${l}</span><div class="t" style="width:${max ? Math.max(.5, 100 * (tot[k] || 0) / max) : .5}%" data-tip="${l}: <b>${int(tot[k] || 0)}</b>"></div><b>${int(tot[k] || 0)}</b></div>`).join('')
    + '<p class="muted" style="font-size:12px">Somma sulle DSP dall\'ultimo riavvio. I bot dichiarati non arrivano alle DSP: li ferma prima l\'ad server.</p>';
  const ds = Object.entries(q.dsp);
  $('q-dsp').innerHTML = ds.length ? ds.map(([n, s]) => { const r = s.rifiutate || {}; const other = Object.entries(r).filter(([k]) => !WHY.some(([w]) => w === k)).reduce((a, [, v]) => a + v, 0);
    return `<tr><td><i class="dot" style="background:${DSPC[n] || 'var(--ink2)'}"></i>${esc(n)}</td><td>${s.verifica_filiera ? '<span class="badge ok">✓ attiva</span>' : '<span class="badge ko">✕ spenta</span>'}</td><td>${s.spo ? '✓ attiva' : 'spenta'}</td><td class="n">${int(s.richieste || 0)}</td><td class="n">${int(r.non_autorizzato || 0)}</td><td class="n">${int(r.nodo_non_verificabile || 0)}</td><td class="n">${int(r.spo || 0)}</td><td class="n">${int(r.givt || 0)}</td><td class="n">${int(other)}</td>${dup(s.duplicazione)}</tr>`; }).join('')
    : '<tr><td colspan="11" class="muted">Nessuna DSP raggiungibile.</td></tr>';
  sivt(q.sivt || {});
}

const dup = x => x && x.opportunita ? `<td class="n" data-tip="${int(x.richieste)} richieste per ${int(x.opportunita)} opportunità (source.tid): ${int(x.variazioni)} dallo stesso tid per un altro percorso">${fmt(x.richieste / x.opportunita, 1)}</td><td class="n">${int(x.repliche)}</td>` : '<td class="n">—</td><td class="n">—</td>';

function sivt(s) {
  if (!s.disponibile) {
    $('q-sivt-kpi').innerHTML = '<div class="card empty">ClickHouse non raggiungibile: l\'antifrode continua a lavorare sul bus, qui non si vede.</div>';
    $('q-sivt-users').innerHTML = $('q-sivt-camp').innerHTML = '';
    return;
  }
  const b = s.bus, same = b.aste_mysql === b.aste_clickhouse;
  $('q-sivt-kpi').innerHTML = [
    tile('Utenti segnalati', int(s.utenti.length), s.utenti.length ? 'comportamento da click-farm' : 'nessun comportamento sospetto'),
    tile('Impression non valide', `${int(s.impression_invalide)} su ${int(s.impression)}`, `€ ${fmt(s.invalido_eur, 4)} su € ${fmt(s.speso_eur, 4)} fatturati (${fmt(s.invalido_pct, 1)}%)`),
    tile('Clic non validi', `${int(s.clic_invalidi)} su ${int(s.clic)}`, s.clic ? `${fmt(100 * s.clic_invalidi / s.clic, 0)}% dei clic` : 'nessun clic'),
    tile('Aste: registro e bus', same ? '<span class="badge ok">✓ ' + int(b.aste_mysql) + '</span>' : `<span class="badge ko">${int(b.aste_mysql)} ≠ ${int(b.aste_clickhouse)}</span>`, 'MySQL e ClickHouse nello stesso periodo'),
  ].join('');
  $('q-sivt-users').innerHTML = s.utenti.length ? s.utenti.map(u => `<tr><td>${esc(u.utente)}</td><td>${esc(u.regola === 'ctr_anomalo' ? 'CTR anomalo' : u.regola === 'raffica_clic' ? 'raffica di clic' : u.regola)}</td><td class="n">${int(u.eventi)}</td><td class="n">${fmt(u.invalido_eur, 4)}</td></tr>`).join('')
    : '<tr><td colspan="4" class="muted">Nessun utente segnalato nel periodo. Per vederne: <code>CLICKFARM_RATE=5</code> col simulatore.</td></tr>';
  $('q-sivt-camp').innerHTML = s.campagne.length ? s.campagne.map(c => `<tr><td>${esc(c.campagna)}</td><td class="n">${int(c.impression)}</td><td class="n">${int(c.invalide)}</td><td class="n">${fmt(c.speso_eur, 4)}</td><td class="n">${c.invalido_eur ? '<b>' + fmt(c.invalido_eur, 4) + '</b>' : fmt(0, 4)}</td></tr>`).join('')
    : '<tr><td colspan="5" class="muted">Nessuna impression nel periodo.</td></tr>';
}

async function load() {
  try {
    const r = await fetch('/api/lenti?minutes=' + $('range').value, {headers: {Accept: 'application/json'}});
    if (r.status === 401) { location.href = '/login'; return; }
    if (!r.ok) throw new Error('HTTP ' + r.status);
    const d = await r.json();
    publisher(d.editore); buyer(d.investitore); quality(d.qualita);
    $('stato').textContent = 'aggiornato alle ' + new Date().toLocaleTimeString('it-IT');
  } catch (e) {
    $('stato').textContent = 'errore di aggiornamento: ' + e.message;
  }
}
$('range').addEventListener('change', () => current && load());
setInterval(() => current && load(), 5000);
const fromHash = () => { const t = tabs.find(x => x.dataset.lens && '#' + x.dataset.lens === location.hash) || tabs[0]; if (t.getAttribute('aria-selected') !== 'true') show(t); };
window.addEventListener('hashchange', fromHash);
fromHash();
document.addEventListener('mousemove', e => { const t = e.target.closest?.('[data-tip]'); const tip = $('tip'); if (!t) { if (tip.dataset.lens) { tip.style.display = 'none'; delete tip.dataset.lens; } return; } tip.dataset.lens = 1; tip.innerHTML = t.dataset.tip; tip.style.display = 'block'; tip.style.left = (e.clientX + 14) + 'px'; tip.style.top = (e.clientY + 14) + 'px'; });
})();
</script>
@endpush
