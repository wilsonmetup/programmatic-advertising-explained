<?php

// Le tre lenti della dashboard: editore (decisioni dell'ad server), investitore (eventi e Trading Desk), qualità (verifiche delle DSP).

namespace App\Support;

use Carbon\CarbonInterface;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;

class Lenses
{
    public const SSP = ['ssp-a', 'ssp-b', 'ssp-c'];

    private const STEP = ['won', 'lost', 'no_fill', 'late', 'error', 'not_asked'];

    private const SINCE = "parseDateTime64BestEffort({since:String}, 3, 'UTC')";

    public function __construct(private ClickHouse $clickhouse) {}

    public function all(CarbonInterface $from): array
    {
        $since = $from->copy()->utc()->format('Y-m-d H:i:s.v');
        $campaigns = (array) ($this->get(config('services.trading_desk.url').'/report') ?? []);

        return [
            'da' => $since,
            'editore' => $this->publisher($since),
            'investitore' => $this->buyer($since, $campaigns),
            'qualita' => $this->quality($since),
        ];
    }

    private function publisher(string $since): array
    {
        $modes = [];
        $rows = DB::table('ad_decisions')->where('created_at', '>=', $since)
            ->get(['mode', 'sold', 'winner_ssp', 'net_price', 'gross_price', 'latency_ms']);
        foreach ($rows->groupBy('mode') as $mode => $rs) {
            $sold = $rs->where('sold', true);
            $net = (float) $sold->sum('net_price');
            $gross = (float) $sold->sum('gross_price');
            $lat = $rs->pluck('latency_ms')->map(fn ($v) => (float) $v)->sort()->values()->all();
            $modes[$mode] = [
                'opportunita' => $rs->count(),
                'vendute' => $sold->count(),
                'fill_pct' => 100 * $sold->count() / $rs->count(),
                'ricavo_eur' => $net / 1000,
                'ecpm_eur' => $sold->count() ? $net / $sold->count() : 0.0,
                'rpm_eur' => $net / $rs->count(),
                'commissioni_pct' => $gross > 0 ? 100 * ($gross - $net) / $gross : 0.0,
                'latenza_p50_ms' => MarketStats::percentile($lat, 0.50),
                'latenza_p95_ms' => MarketStats::percentile($lat, 0.95),
            ];
        }

        $hb = $rows->where('mode', 'header_bidding');
        $winners = array_fill_keys(self::SSP, 0);
        foreach ($hb->where('sold', true)->countBy('winner_ssp') as $ssp => $n) {
            $winners[$ssp] = $n;
        }
        $winners['invendute'] = $hb->where('sold', false)->count();

        $inner = [];
        $steps = DB::table('ad_decision_ssps')->where('created_at', '>=', $since)
            ->groupBy('ssp', 'status')->selectRaw('ssp, status, COUNT(*) AS n')->get();
        foreach ($steps->groupBy('ssp') as $ssp => $rs) {
            $by = $rs->pluck('n', 'status');
            foreach (self::STEP as $s) {
                if (($by[$s] ?? 0) > 0) {
                    $inner[$ssp][$s] = (int) $by[$s];
                }
            }
        }
        ksort($inner);

        return ['modalita' => $modes, 'vincitori' => $winners, 'aste_interne' => $inner];
    }

    private function buyer(string $since, array $campaigns): array
    {
        $ev = DB::table('ad_events')->where('created_at', '>=', $since)->groupBy('type')
            ->selectRaw('type, COUNT(*) AS n, SUM(CASE WHEN measurable THEN 1 ELSE 0 END) AS m, SUM(gross_price) AS gross')
            ->get()->keyBy('type');
        $imp = (int) ($ev['imp']->n ?? 0);
        $measurable = (int) ($ev['imp']->m ?? 0);
        $view = (int) ($ev['view']->n ?? 0);
        $click = (int) ($ev['click']->n ?? 0);
        $spent = ((float) ($ev['imp']->gross ?? 0)) / 1000;

        return [
            'impression' => $imp,
            'misurabili' => $measurable,
            'viewable' => $view,
            'viewable_pct' => $measurable ? 100 * $view / $measurable : 0.0,
            'clic' => $click,
            'ctr_pct' => $imp ? 100 * $click / $imp : 0.0,
            'speso_eur' => $spent,
            'vcpm_eur' => $view ? $spent / $view * 1000 : 0.0,
            'conversioni' => (int) array_sum(array_column($campaigns, 'conversioni')),
            'campagne' => $campaigns,
        ];
    }

    private function quality(string $since): array
    {
        $dsp = [];
        $total = [];
        foreach (config('services.dsp.urls') as $name => $url) {
            $s = $this->get($url.'/stats');
            if ($s === null) {
                continue;
            }
            $dsp[$name] = $s;
            foreach ((array) ($s['rifiutate'] ?? []) as $why => $n) {
                $total[$why] = ($total[$why] ?? 0) + (int) $n;
            }
        }
        $first = array_key_first(config('services.dsp.urls'));
        $spoof = DB::table('auctions')->where('created_at', '>=', $since)->where('request_id', 'like', 'ssp-x-%')
            ->selectRaw('COUNT(*) AS n, SUM(sold) AS sold')->first();

        return [
            'givt_filtrate' => $this->get(config('services.adserver.url').'/stats')['givt_filtrate'] ?? null,
            'contraffatte' => ['tentate' => (int) $spoof->n, 'vendute' => (int) $spoof->sold],
            'dsp' => $dsp,
            'rifiutate_totale' => $total,
            'filiera' => $first ? $this->get(config('services.dsp.urls')[$first].'/supply') : null,
            'sivt' => $this->sivt($since),
        ];
    }

    private function sivt(string $since): array
    {
        $p = ['since' => $since];
        $campaigns = $this->clickhouse->rows('SELECT e.campaign AS campaign, countIf(e.type = \'imp\') AS impressions, countIf(e.type = \'click\') AS clicks,
            sumIf(e.gross, e.type = \'imp\') / 1000 AS billed_eur, countIf(e.type = \'imp\' AND a.id != \'\') AS invalid_impressions,
            countIf(e.type = \'click\' AND a.id != \'\') AS invalid_clicks, sumIf(e.gross, e.type = \'imp\' AND a.id != \'\') / 1000 AS invalid_eur
            FROM lab.events AS e FINAL LEFT JOIN (SELECT id FROM lab.fraud_alerts FINAL) AS a ON a.id = concat(e.tid, \':\', e.type)
            WHERE e.at >= '.self::SINCE.' AND e.campaign != \'\' GROUP BY campaign ORDER BY invalid_eur DESC, billed_eur DESC', $p);
        $users = $this->clickhouse->rows('SELECT user_id, any(rule) AS rule, count() AS events, sumIf(gross, type = \'imp\') / 1000 AS invalid_eur
            FROM lab.fraud_alerts FINAL WHERE event_at >= '.self::SINCE.' GROUP BY user_id ORDER BY events DESC LIMIT 20', $p);
        $bus = $this->clickhouse->rows('SELECT count() AS n FROM lab.auctions WHERE at >= '.self::SINCE, $p);
        if ($campaigns === null || $users === null || $bus === null) {
            return ['disponibile' => false];
        }

        $sum = fn (string $k) => array_sum(array_map(fn ($r) => (float) $r[$k], $campaigns));
        $billed = $sum('billed_eur');
        $invalid = $sum('invalid_eur');

        return [
            'disponibile' => true,
            'impression' => (int) $sum('impressions'),
            'impression_invalide' => (int) $sum('invalid_impressions'),
            'clic' => (int) $sum('clicks'),
            'clic_invalidi' => (int) $sum('invalid_clicks'),
            'speso_eur' => $billed,
            'invalido_eur' => $invalid,
            'invalido_pct' => $billed > 0 ? 100 * $invalid / $billed : 0.0,
            'utenti' => array_map(fn ($r) => ['utente' => $r['user_id'], 'regola' => $r['rule'], 'eventi' => (int) $r['events'],
                'invalido_eur' => (float) $r['invalid_eur']], $users),
            'campagne' => array_map(fn ($r) => ['campagna' => $r['campaign'], 'impression' => (int) $r['impressions'],
                'invalide' => (int) $r['invalid_impressions'], 'speso_eur' => (float) $r['billed_eur'],
                'invalido_eur' => (float) $r['invalid_eur']], $campaigns),
            'bus' => [
                'aste_mysql' => DB::table('auctions')->where('created_at', '>=', $since)->count(),
                'aste_clickhouse' => (int) ($bus[0]['n'] ?? 0),
            ],
        ];
    }

    private function get(string $url): ?array
    {
        try {
            $r = Http::timeout(1)->get($url);

            return $r->successful() && is_array($r->json()) ? $r->json() : null;
        } catch (\Throwable) {
            return null;
        }
    }
}
