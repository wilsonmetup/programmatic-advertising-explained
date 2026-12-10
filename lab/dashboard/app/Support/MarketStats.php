<?php

// Numeri della dashboard: KPI dell'editore dalle decisioni dell'ad server (se ci sono), aste interne dal registro degli exchange.

namespace App\Support;

use Carbon\CarbonInterface;
use Illuminate\Support\Facades\DB;

class MarketStats
{
    public const DSP = ['alfa', 'beta', 'lenta'];

    public static function percentile(array $sorted, float $p): float
    {
        if ($sorted === []) {
            return 0.0;
        }

        return (float) $sorted[(int) floor((count($sorted) - 1) * $p)];
    }

    public function summary(CarbonInterface $from, int $limit = 25): array
    {
        $since = $from->copy()->utc()->format('Y-m-d H:i:s.v');
        $auctions = DB::table('auctions')->where('created_at', '>=', $since);

        $decisions = DB::table('ad_decisions')->where('created_at', '>=', $since);

        $agg = (clone $auctions)->selectRaw('COUNT(*) AS n, SUM(sold) AS sold, SUM(clearing_price) AS cpm_sum')->first();
        $n = (int) $agg->n;
        $internalWins = (clone $auctions)->where('sold', true)->groupBy('winner_dsp')
            ->selectRaw('winner_dsp, COUNT(*) AS n, SUM(clearing_price) AS cpm_sum')->get()->keyBy('winner_dsp');

        $dAgg = (clone $decisions)->selectRaw('COUNT(*) AS n, SUM(sold) AS sold, SUM(net_price) AS net_sum')->first();
        $viaAdServer = (int) $dAgg->n > 0;
        if ($viaAdServer) {
            $opportunities = (int) $dAgg->n;
            $sold = (int) $dAgg->sold;
            $revenue = ((float) $dAgg->net_sum) / 1000;
            $lat = (clone $decisions)->orderBy('latency_ms')->pluck('latency_ms')->map(fn ($v) => (float) $v)->all();
            $wins = (clone $decisions)->where('sold', true)->groupBy('winner_dsp')
                ->selectRaw('winner_dsp, COUNT(*) AS n, SUM(gross_price) AS cpm_sum')->get()->keyBy('winner_dsp');
        } else {
            $opportunities = $n;
            $sold = (int) $agg->sold;
            $revenue = ((float) $agg->cpm_sum) / 1000;
            $lat = (clone $auctions)->orderBy('latency_ms')->pluck('latency_ms')->map(fn ($v) => (float) $v)->all();
            $wins = $internalWins;
        }
        $bids = DB::table('auction_bids')->where('created_at', '>=', $since)->groupBy('dsp')
            ->selectRaw("dsp, COUNT(*) AS n, SUM(CASE WHEN outcome = 'late' THEN 1 ELSE 0 END) AS late")
            ->get()->keyBy('dsp');

        $dsp = [];
        foreach (array_unique([...self::DSP, ...$bids->keys()->all()]) as $name) {
            $b = $bids->get($name);
            $w = $wins->get($name);
            $iw = $internalWins->get($name);
            $dsp[$name] = [
                'richieste' => $b ? (int) $b->n : 0,
                'vinte' => $w ? (int) $w->n : 0,
                'vinte_interne' => $iw ? (int) $iw->n : 0,
                'speso_eur' => $w ? ((float) $w->cpm_sum) / 1000 : 0.0,
                'timeout_pct' => $b && $b->n > 0 ? 100 * $b->late / $b->n : 0.0,
            ];
        }

        return [
            'da' => $since,
            'kpi' => [
                'aste' => $n,
                'opportunita' => $opportunities,
                'via_ad_server' => $viaAdServer,
                'vendute' => $sold,
                'fill_rate' => $opportunities > 0 ? 100 * $sold / $opportunities : 0.0,
                'ricavo_eur' => $revenue,
                'ecpm_eur' => $sold > 0 ? $revenue / $sold * 1000 : 0.0,
                'latenza_p50_ms' => self::percentile($lat, 0.50),
                'latenza_p99_ms' => self::percentile($lat, 0.99),
            ],
            'dsp' => $dsp,
            'per_minuto' => $this->perMinute($since),
            'transazioni' => (clone $auctions)->orderByDesc('created_at')->orderByDesc('id')->limit($limit)
                ->get(['request_id', 'slot', 'size', 'user_id', 'floor', 'sold', 'winner_dsp', 'winner_campaign',
                    'clearing_price', 'latency_ms', 'dsp_late', 'created_at'])
                ->map(fn ($r) => [
                    'request_id' => $r->request_id, 'slot' => $r->slot, 'formato' => $r->size, 'utente' => $r->user_id,
                    'floor' => (float) $r->floor, 'venduta' => (bool) $r->sold, 'dsp' => $r->winner_dsp,
                    'campagna' => $r->winner_campaign,
                    'prezzo' => $r->clearing_price === null ? null : (float) $r->clearing_price,
                    'ms' => (float) $r->latency_ms, 'in_ritardo' => (int) $r->dsp_late, 'ora' => $r->created_at,
                ])->all(),
        ];
    }

    private function perMinute(string $since): array
    {
        $rows = DB::table('auctions')->where('created_at', '>=', $since)
            ->get(['created_at', 'sold', 'winner_dsp', 'latency_ms']);
        $buckets = [];
        foreach ($rows as $r) {
            $m = substr((string) $r->created_at, 0, 16);
            $buckets[$m] ??= ['minuto' => $m, 'aste' => 0, 'vinte' => array_fill_keys(self::DSP, 0), 'lat' => []];
            $buckets[$m]['aste']++;
            if ($r->sold && $r->winner_dsp) {
                $buckets[$m]['vinte'][$r->winner_dsp] = ($buckets[$m]['vinte'][$r->winner_dsp] ?? 0) + 1;
            }
            $buckets[$m]['lat'][] = (float) $r->latency_ms;
        }
        ksort($buckets);

        return array_values(array_map(function ($b) {
            sort($b['lat']);
            $b['p50'] = self::percentile($b['lat'], 0.50);
            $b['p99'] = self::percentile($b['lat'], 0.99);
            unset($b['lat']);

            return $b;
        }, $buckets));
    }

    public function auction(string $requestId): ?array
    {
        $a = DB::table('auctions')->where('request_id', $requestId)->first();
        if (! $a) {
            return null;
        }
        $bids = DB::table('auction_bids')->where('request_id', $requestId)->orderBy('dsp')->get()
            ->map(fn ($b) => [
                'dsp' => $b->dsp, 'campagna' => $b->campaign,
                'prezzo' => $b->price === null ? null : (float) $b->price,
                'ms' => (float) $b->latency_ms, 'esito' => $b->outcome,
            ])->all();

        return ['asta' => $a, 'offerte' => $bids];
    }
}
