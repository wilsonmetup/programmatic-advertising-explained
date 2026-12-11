<?php

namespace Tests\Feature;

use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;
use Tests\TestCase;

class LensesTest extends TestCase
{
    use RefreshDatabase;

    private string $at;

    protected function setUp(): void
    {
        parent::setUp();
        $this->at = now()->utc()->subSeconds(5)->format('Y-m-d H:i:s.v');
    }

    private function user(): User
    {
        return User::create(['name' => 'wilson', 'email' => 'wilson@dashboard.local', 'password' => 'segreto-di-prova']);
    }

    private function decision(string $tid, string $mode, ?string $ssp, ?float $net, ?float $gross, float $ms, array $ssps = []): void
    {
        DB::table('ad_decisions')->insert([
            'tid' => $tid, 'mode' => $mode, 'site' => 'gazzetta.local', 'slot' => 'box', 'size' => '300x250',
            'user_id' => 'u-001', 'sold' => $ssp !== null, 'winner_ssp' => $ssp, 'winner_dsp' => $ssp ? 'alfa' : null,
            'winner_campaign' => $ssp ? 'cmp-x' : null, 'net_price' => $net, 'gross_price' => $gross,
            'latency_ms' => $ms, 'created_at' => $this->at,
        ]);
        foreach ($ssps as $name => $status) {
            DB::table('ad_decision_ssps')->insert(['tid' => $tid, 'ssp' => $name, 'status' => $status, 'latency_ms' => 50, 'created_at' => $this->at]);
        }
    }

    private function event(string $tid, string $type, bool $measurable = true, ?float $gross = null): void
    {
        DB::table('ad_events')->insert(['tid' => $tid, 'type' => $type, 'measurable' => $measurable, 'gross_price' => $gross,
            'campaign' => 'cmp-x', 'created_at' => $this->at]);
    }

    private function spoofAuction(string $id, bool $sold): void
    {
        DB::table('auctions')->insert([
            'request_id' => $id, 'site' => 'gazzetta.local', 'slot' => 'box', 'size' => '300x250', 'floor' => 3,
            'auction_type' => 2, 'tmax' => 100, 'sold' => $sold, 'latency_ms' => 9, 'dsp_asked' => 3, 'dsp_answered' => 2,
            'dsp_late' => 1, 'exchange' => 'exchange-a', 'created_at' => $this->at,
        ]);
    }

    private function fakeServices(): void
    {
        Http::fake([
            '*/report' => Http::response([['campagna' => 'cmp-x', 'dsp' => 'alfa', 'impression_vinte' => 2, 'speso_eur' => 0.008,
                'conversioni' => 1, 'ricavi_eur' => 60, 'atteso_eur' => 0.01, 'pacing' => 'even', 'ritmo' => 'underpacing']]),
            '*adserver:8082/stats' => Http::response(['givt_filtrate' => 13]),
            '*dsp-alfa:8090/stats' => Http::response(['richieste' => 100, 'rifiutate' => ['spo' => 30, 'non_autorizzato' => 5], 'verifica_filiera' => true, 'spo' => true,
                'duplicazione' => ['richieste' => 100, 'opportunita' => 35, 'variazioni' => 65, 'repliche' => 0]]),
            '*dsp-beta:8090/stats' => Http::response(['richieste' => 60, 'rifiutate' => ['non_autorizzato' => 5], 'verifica_filiera' => true, 'spo' => true]),
            '*dsp-lenta:8090/stats' => Http::response(['richieste' => 60, 'rifiutate' => ['spo' => 30, 'givt' => 1], 'verifica_filiera' => true, 'spo' => true]),
            '*dsp-alfa:8090/supply' => Http::response(['ads_txt' => ['gazzetta.local' => [['dominio' => 'ssp-a.example', 'account' => 'pub-gz-a', 'relazione' => 'DIRECT']]],
                'sellers' => ['ssp-a.example' => ['sellers' => [['seller_id' => 'pub-gz-a', 'seller_type' => 'PUBLISHER']]]],
                'aggiornata' => '2026-12-10T15:40:00Z', 'fonti_mancanti' => 0]),
        ]);
    }

    public function test_lente_editore_dalle_decisioni_dell_ad_server(): void
    {
        $this->fakeServices();
        $this->decision('o1', 'header_bidding', 'ssp-b', 3.40, 4.00, 90, ['ssp-a' => 'lost', 'ssp-b' => 'won', 'ssp-c' => 'no_fill']);
        $this->decision('o2', 'header_bidding', 'ssp-a', 2.70, 3.00, 100, ['ssp-a' => 'won', 'ssp-b' => 'lost', 'ssp-c' => 'no_fill']);
        $this->decision('o3', 'header_bidding', null, null, null, 110, ['ssp-a' => 'no_fill', 'ssp-b' => 'no_fill', 'ssp-c' => 'no_fill']);
        $this->decision('o4', 'waterfall', 'ssp-a', 1.50, 1.70, 300);

        $e = $this->actingAs($this->user())->getJson('/api/lenti?minutes=60')->assertOk()->json('editore');

        $hb = $e['modalita']['header_bidding'];
        $this->assertSame(3, $hb['opportunita']);
        $this->assertSame(2, $hb['vendute']);
        $this->assertEqualsWithDelta(0.0061, $hb['ricavo_eur'], 1e-9);
        $this->assertEqualsWithDelta(3.05, $hb['ecpm_eur'], 1e-9);
        $this->assertEqualsWithDelta(0.0061 / 3 * 1000, $hb['rpm_eur'], 1e-9);
        $this->assertEqualsWithDelta(1.50, $e['modalita']['waterfall']['rpm_eur'], 1e-9);
        $this->assertEqualsWithDelta(100 * (7.00 - 6.10) / 7.00, $hb['commissioni_pct'], 1e-6);
        $this->assertEqualsWithDelta(100.0, $hb['latenza_p50_ms'], 1e-9);
        $this->assertSame(1, $e['modalita']['waterfall']['vendute']);
        $this->assertSame(['ssp-a' => 1, 'ssp-b' => 1, 'ssp-c' => 0, 'invendute' => 1], $e['vincitori']);
        $this->assertSame(['won' => 1, 'lost' => 1, 'no_fill' => 1], $e['aste_interne']['ssp-a']);
        $this->assertSame(['no_fill' => 3], $e['aste_interne']['ssp-c']);
    }

    public function test_lente_investitore_eventi_e_campagne(): void
    {
        $this->fakeServices();
        foreach (['t1', 't2', 't3', 't4'] as $i => $t) {
            $this->event($t, 'imp', $i < 3, 4.00);
        }
        $this->event('t1', 'view');
        $this->event('t2', 'view');
        $this->event('t1', 'click');

        $i = $this->actingAs($this->user())->getJson('/api/lenti?minutes=60')->assertOk()->json('investitore');

        $this->assertSame(4, $i['impression']);
        $this->assertSame(3, $i['misurabili']);
        $this->assertSame(2, $i['viewable']);
        $this->assertEqualsWithDelta(100 * 2 / 3, $i['viewable_pct'], 1e-9);
        $this->assertEqualsWithDelta(0.016, $i['speso_eur'], 1e-9);
        $this->assertEqualsWithDelta(8.0, $i['vcpm_eur'], 1e-9);
        $this->assertEqualsWithDelta(25.0, $i['ctr_pct'], 1e-9);
        $this->assertSame(1, $i['conversioni']);
        $this->assertSame('cmp-x', $i['campagne'][0]['campagna']);
    }

    public function test_lente_qualita_filiera_bot_e_contraffazione(): void
    {
        $this->fakeServices();
        $this->spoofAuction('ssp-x-1a2b3-000001', false);
        $this->spoofAuction('ssp-x-1a2b3-000002', true);
        $this->spoofAuction('ssp-a-1a2b3-000001', true);

        $q = $this->actingAs($this->user())->getJson('/api/lenti?minutes=60')->assertOk()->json('qualita');

        $this->assertSame(13, $q['givt_filtrate']);
        $this->assertSame(['tentate' => 2, 'vendute' => 1], $q['contraffatte']);
        $this->assertSame(100, $q['dsp']['alfa']['richieste']);
        $this->assertSame(30, $q['dsp']['alfa']['rifiutate']['spo']);
        $this->assertSame(35, $q['dsp']['alfa']['duplicazione']['opportunita']);
        $this->assertSame(['spo' => 60, 'non_autorizzato' => 10, 'givt' => 1], $q['rifiutate_totale']);
        $this->assertSame('DIRECT', $q['filiera']['ads_txt']['gazzetta.local'][0]['relazione']);
    }

    private function fakeClickHouse(): void
    {
        Http::fake(function ($request) {
            if (! str_contains($request->url(), 'clickhouse:8123')) {
                return Http::response('', 404);
            }
            $sql = $request->body();
            $rows = match (true) {
                str_contains($sql, 'GROUP BY campaign') => [
                    ['campaign' => 'cmp-casco', 'impressions' => '190', 'clicks' => '8', 'billed_eur' => 0.4144, 'invalid_impressions' => '4', 'invalid_clicks' => '4', 'invalid_eur' => 0.008],
                    ['campaign' => 'cmp-auto', 'impressions' => '10', 'clicks' => '0', 'billed_eur' => 0.0856, 'invalid_impressions' => '0', 'invalid_clicks' => '0', 'invalid_eur' => 0],
                ],
                str_contains($sql, 'GROUP BY user_id') => [['user_id' => 'u-farm-1', 'rule' => 'ctr_anomalo', 'events' => '8', 'invalid_eur' => 0.008]],
                str_contains($sql, 'FROM lab.auctions') => [['n' => '3']],
                default => null,
            };

            return $rows === null ? Http::response('query inattesa', 400) : Http::response(['data' => $rows]);
        });
    }

    public function test_lente_qualita_sivt_dal_bus_via_clickhouse(): void
    {
        $this->fakeClickHouse();
        $this->spoofAuction('ssp-a-1a2b3-000001', true);
        $this->spoofAuction('ssp-a-1a2b3-000002', true);
        $this->spoofAuction('ssp-a-1a2b3-000003', false);

        $s = $this->actingAs($this->user())->getJson('/api/lenti?minutes=60')->assertOk()->json('qualita.sivt');

        $this->assertTrue($s['disponibile']);
        $this->assertSame(200, $s['impression']);
        $this->assertSame(4, $s['impression_invalide']);
        $this->assertSame(8, $s['clic']);
        $this->assertSame(4, $s['clic_invalidi']);
        $this->assertEqualsWithDelta(0.5, $s['speso_eur'], 1e-9);
        $this->assertEqualsWithDelta(0.008, $s['invalido_eur'], 1e-9);
        $this->assertEqualsWithDelta(1.6, $s['invalido_pct'], 1e-9);
        $this->assertSame([['utente' => 'u-farm-1', 'regola' => 'ctr_anomalo', 'eventi' => 8, 'invalido_eur' => 0.008]], $s['utenti']);
        $this->assertSame('cmp-casco', $s['campagne'][0]['campagna']);
        $this->assertSame(4, $s['campagne'][0]['invalide']);
        $this->assertSame(['aste_mysql' => 3, 'aste_clickhouse' => 3], $s['bus']);

        Http::assertSent(fn ($r) => str_contains($r->url(), 'clickhouse:8123')
            && str_contains($r->url(), 'param_since=') && $r->hasHeader('Authorization'));
    }

    public function test_clickhouse_giu_lascia_la_sezione_sivt_vuota(): void
    {
        Http::fake(['*' => Http::response('giù', 502)]);

        $s = $this->actingAs($this->user())->getJson('/api/lenti?minutes=60')->assertOk()->json('qualita.sivt');

        $this->assertFalse($s['disponibile']);
    }

    public function test_la_pagina_ha_le_tre_lenti(): void
    {
        $this->actingAs($this->user())->get('/')->assertOk()
            ->assertSee('role="tablist"', false)->assertSee('Editore')->assertSee('Investitore')->assertSee('Qualità e filiera')
            ->assertSee('id="p-q"', false)->assertSee('id="q-sivt"', false);
    }

    public function test_servizi_giu_danno_sezioni_vuote_non_errori(): void
    {
        Http::fake(['*' => Http::response('giù', 502)]);

        $r = $this->actingAs($this->user())->getJson('/api/lenti?minutes=60')->assertOk()->json();

        $this->assertNull($r['qualita']['givt_filtrate']);
        $this->assertSame([], $r['qualita']['dsp']);
        $this->assertNull($r['qualita']['filiera']);
        $this->assertSame([], $r['investitore']['campagne']);
        $this->assertSame(0, $r['editore']['modalita']['header_bidding']['opportunita'] ?? 0);
    }
}
