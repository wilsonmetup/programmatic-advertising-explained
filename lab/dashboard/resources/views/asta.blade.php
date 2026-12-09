@extends('layouts.app')
@section('title', 'Asta '.$asta->request_id)
@php
    $eur = fn ($v, $d = 2) => number_format((float) $v, $d, ',', '.');
    $label = ['won' => 'vince', 'lost' => 'perde', 'below_floor' => 'sotto il floor', 'no_bid' => 'nessuna offerta', 'late' => 'in ritardo: esclusa', 'error' => 'errore'];
    $color = ['alfa' => 'var(--alfa)', 'beta' => 'var(--beta)', 'lenta' => 'var(--lenta)'];
    $maxMs = max(160, (float) $asta->tmax * 1.5, ...array_map(fn ($b) => $b['ms'], $offerte ?: [['ms' => 0]]));
    $W = 1100; $x0 = 90; $right = 20; $cut = (float) $asta->tmax - 10;
    $sx = fn ($ms) => $x0 + ($W - $x0 - $right) * min($ms, $maxMs) / $maxMs;
    $valid = collect($offerte)->filter(fn ($b) => $b['prezzo'] !== null && in_array($b['esito'], ['won', 'lost']))->sortByDesc('prezzo')->values();
    $winner = collect($offerte)->firstWhere('esito', 'won');
@endphp
@section('nav')<a href="{{ route('dashboard') }}">← sala di controllo</a>@endsection
@section('content')
<main class="wrap">
  <h1 style="margin:0;font-size:20px">Asta {{ $asta->request_id }}</h1>
  <section class="kpi" style="grid-template-columns:repeat(4,minmax(0,1fr))">
    <div class="card"><div class="l">Slot</div><div class="v">{{ $asta->slot }}</div><div class="l">{{ $asta->size }} · {{ $asta->site }}</div></div>
    <div class="card"><div class="l">Utente</div><div class="v">{{ $asta->user_id ?: 'anonimo' }}</div><div class="l">id di prima parte del sito</div></div>
    <div class="card"><div class="l">Floor dell'editore</div><div class="v">€ {{ $eur($asta->floor) }}</div><div class="l">CPM minimo</div></div>
    <div class="card"><div class="l">Durata asta</div><div class="v">{{ $eur($asta->latency_ms, 1) }} ms</div><div class="l">tmax {{ $asta->tmax }} ms · {{ $asta->auction_type == 1 ? 'primo' : 'secondo' }} prezzo</div></div>
  </section>

  <section class="card"><h2>Le offerte nel tempo</h2>
    <svg viewBox="0 0 {{ $W }} {{ 40 + count($offerte) * 44 }}" width="100%" role="img" aria-label="Tempo di risposta e prezzo offerto da ogni DSP">
      @foreach ([0, 20, 40, 60, 80, 100, 120, 140, 160] as $t)
        @if ($t <= $maxMs)
          <line x1="{{ $sx($t) }}" x2="{{ $sx($t) }}" y1="8" y2="{{ 16 + count($offerte) * 44 }}" stroke="{{ $t == $asta->tmax ? 'var(--crit)' : 'var(--grid)' }}" @if($t == $asta->tmax) stroke-dasharray="4 3" @endif/>
          <text x="{{ $sx($t) }}" y="{{ 32 + count($offerte) * 44 }}" font-size="10" text-anchor="middle" fill="var(--ink2)">{{ $t }} ms{{ $t == $asta->tmax ? ' tmax' : '' }}</text>
        @endif
      @endforeach
      <line x1="{{ $sx($cut) }}" x2="{{ $sx($cut) }}" y1="8" y2="{{ 16 + count($offerte) * 44 }}" stroke="var(--beta)" stroke-dasharray="2 3"/>
      <text x="{{ $sx($cut) - 4 }}" y="6" font-size="10" text-anchor="end" fill="var(--ink2)" dominant-baseline="hanging">taglio dell'exchange a {{ $cut }} ms (tmax − 10 ms per rispondere)</text>
      @foreach ($offerte as $i => $b)
        @php $y = 16 + $i * 44; $late = $b['esito'] === 'late'; @endphp
        <text x="{{ $x0 - 8 }}" y="{{ $y + 14 }}" text-anchor="end" font-size="12">{{ $b['dsp'] }}</text>
        <rect x="{{ $x0 }}" y="{{ $y }}" width="{{ max(3, $sx($b['ms']) - $x0) }}" height="20" rx="3" fill="{{ $color[$b['dsp']] ?? 'var(--ink2)' }}" opacity="{{ $late ? 0.35 : 1 }}"/>
        <text x="{{ $late ? $x0 + 8 : $sx($b['ms']) + 6 }}" y="{{ $y + 14 }}" font-size="12">{{ $eur($b['ms'], 1) }} ms · {{ $b['prezzo'] === null ? 'nessun prezzo' : '€ '.$eur($b['prezzo']) }} · {{ $label[$b['esito']] ?? $b['esito'] }}</text>
      @endforeach
    </svg>
  </section>

  <section class="card"><h2>Come si forma il prezzo</h2>
    @if ($asta->sold && $winner)
      @if ($asta->auction_type == 1)
        <p>Asta al <b>primo prezzo</b>: vince <b>{{ $winner['dsp'] }}</b> con € {{ $eur($winner['prezzo']) }} e paga la propria offerta,
          <b style="color:var(--acc)">€ {{ $eur($asta->clearing_price) }}</b> CPM.</p>
      @elseif ($valid->count() > 1)
        <p>Asta al <b>secondo prezzo</b>: vince <b>{{ $winner['dsp'] }}</b> con € {{ $eur($winner['prezzo']) }};
          la seconda offerta valida è € {{ $eur($valid[1]['prezzo']) }} ({{ $valid[1]['dsp'] }}) + € 0,01 →
          paga <b style="color:var(--acc)">€ {{ $eur($asta->clearing_price) }}</b> CPM.</p>
      @else
        <p>Asta al <b>secondo prezzo</b> con un solo offerente valido: <b>{{ $winner['dsp'] }}</b> offre € {{ $eur($winner['prezzo']) }}
          ma paga il floor + € 0,01 = <b style="color:var(--acc)">€ {{ $eur($asta->clearing_price) }}</b> CPM.</p>
      @endif
      <p class="muted">Per questa singola impression: € {{ number_format($asta->clearing_price / 1000, 5, ',', '.') }}
        ({{ $asta->winner_campaign }}).</p>
    @else
      <p>Impression <b>invenduta</b>: nessuna offerta valida sopra il floor di € {{ $eur($asta->floor) }}. Il sito mostra l'annuncio della casa.</p>
    @endif
  </section>

  <section class="card scroll"><h2>Offerte</h2>
    <table><thead><tr><th>DSP</th><th>campagna</th><th class="n">offerta € CPM</th><th class="n">risposta ms</th><th>esito</th></tr></thead>
      <tbody>
      @forelse ($offerte as $b)
        <tr><td><i class="dot" style="background:{{ $color[$b['dsp']] ?? 'var(--ink2)' }}"></i>{{ $b['dsp'] }}</td><td>{{ $b['campagna'] ?? '—' }}</td>
          <td class="n">{{ $b['prezzo'] === null ? '—' : $eur($b['prezzo']) }}</td><td class="n">{{ $eur($b['ms'], 1) }}</td>
          <td><span class="status {{ $b['esito'] }}">{{ $label[$b['esito']] ?? $b['esito'] }}</span></td></tr>
      @empty
        <tr><td colspan="5" class="muted">Nessuna DSP interpellata.</td></tr>
      @endforelse
      </tbody></table>
  </section>

  <section class="card"><h2>Percorso</h2>
    <p style="font-family:ui-monospace,monospace;font-size:12px">{{ $asta->site }} → nginx → SSP → Ad Exchange → {{ $asta->dsp_asked }} DSP in parallelo ({{ $asta->dsp_answered }} risposte, {{ $asta->dsp_late }} in ritardo) → DMP per i segmenti → {{ $asta->sold ? 'win notice a '.$asta->winner_dsp.' → spesa al Trading Desk' : 'annuncio della casa' }} → MySQL (a lotti, fuori dall'asta)</p>
  </section>
</main>
@endsection
