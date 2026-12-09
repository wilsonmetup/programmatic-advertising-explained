<?php

namespace Tests\Feature;

use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;
use Tests\TestCase;

class DashboardTest extends TestCase
{
    use RefreshDatabase;

    private function user(): User
    {
        return User::create(['name' => 'wilson', 'email' => 'wilson@dashboard.local', 'password' => 'segreto-di-prova']);
    }

    private function auction(string $id, bool $sold, ?float $price, float $ms, string $at, array $bids = [], string $slot = 'box', ?string $winner = 'alfa'): void
    {
        DB::table('auctions')->insert([
            'request_id' => $id, 'site' => 'gazzetta.local', 'slot' => $slot, 'size' => '300x250', 'user_id' => 'u-001',
            'floor' => 1.0, 'auction_type' => 2, 'tmax' => 100, 'sold' => $sold,
            'winner_dsp' => $sold ? $winner : null, 'winner_campaign' => $sold ? 'cmp-x' : null,
            'clearing_price' => $price, 'latency_ms' => $ms, 'dsp_asked' => 3, 'dsp_answered' => 2, 'dsp_late' => 1,
            'created_at' => $at,
        ]);
        foreach ($bids as [$dsp, $outcome, $bid]) {
            DB::table('auction_bids')->insert([
                'request_id' => $id, 'dsp' => $dsp, 'campaign' => 'cmp-x', 'price' => $bid, 'latency_ms' => 5,
                'outcome' => $outcome, 'created_at' => $at,
            ]);
        }
    }

    public function test_ospite_rimandato_al_login(): void
    {
        $this->get('/')->assertRedirect('/login');
        $this->getJson('/api/summary')->assertUnauthorized();
    }

    public function test_login_con_nome_utente_e_password(): void
    {
        $this->user();
        $this->post('/login', ['username' => 'wilson', 'password' => 'sbagliata'])->assertSessionHasErrors('username');
        $this->assertGuest();
        $this->post('/login', ['username' => 'wilson', 'password' => 'segreto-di-prova'])->assertRedirect('/');
        $this->assertAuthenticated();
    }

    public function test_riepilogo_calcola_vendite_ricavi_latenze_e_timeout(): void
    {
        Http::fake(['*' => Http::response([], 200)]);
        $now = now()->utc();
        $recent = fn (int $s) => $now->copy()->subSeconds($s)->format('Y-m-d H:i:s.v');
        $this->auction('a1', true, 2.00, 5, $recent(10), [['alfa', 'won', 2.5], ['lenta', 'late', null]]);
        $this->auction('a2', true, 3.00, 10, $recent(20), [['beta', 'won', 3.5], ['lenta', 'late', null]], 'top', 'beta');
        $this->auction('a3', true, 1.00, 20, $recent(30), [['alfa', 'won', 1.2], ['lenta', 'lost', 1.1]]);
        $this->auction('a4', false, null, 40, $recent(40), [['alfa', 'below_floor', 0.5], ['lenta', 'no_bid', null]]);
        $this->auction('vecchia', true, 9.00, 99, $now->copy()->subHours(2)->format('Y-m-d H:i:s.v'));

        $r = $this->actingAs($this->user())->getJson('/api/summary?minutes=60')->assertOk()->json();

        $this->assertSame(4, $r['kpi']['aste']);
        $this->assertSame(3, $r['kpi']['vendute']);
        $this->assertEqualsWithDelta(75.0, $r['kpi']['fill_rate'], 0.001);
        $this->assertEqualsWithDelta(0.006, $r['kpi']['ricavo_eur'], 1e-9);
        $this->assertEqualsWithDelta(2.00, $r['kpi']['ecpm_eur'], 1e-9);
        $this->assertEqualsWithDelta(10.0, $r['kpi']['latenza_p50_ms'], 1e-9);
        $this->assertEqualsWithDelta(20.0, $r['kpi']['latenza_p99_ms'], 1e-9);
        $this->assertEqualsWithDelta(50.0, $r['dsp']['lenta']['timeout_pct'], 0.001);
        $this->assertSame(2, $r['dsp']['alfa']['vinte']);
        $this->assertSame(1, $r['dsp']['beta']['vinte']);
        $this->assertCount(4, $r['transazioni']);
        $this->assertSame('a1', $r['transazioni'][0]['request_id']);
    }

    public function test_dettaglio_asta_mostra_ogni_offerta(): void
    {
        $this->auction('a9', true, 2.71, 11.2, now()->utc()->format('Y-m-d H:i:s.v'),
            [['alfa', 'won', 3.90], ['beta', 'lost', 2.70], ['lenta', 'late', null]]);
        $u = $this->user();
        $this->actingAs($u)->get('/aste/a9')->assertOk()
            ->assertSee('a9')->assertSee('alfa')->assertSee('beta')->assertSee('lenta')
            ->assertSee('2,71')->assertSee('in ritardo');
        $this->actingAs($u)->get('/aste/inesistente')->assertNotFound();
    }
}
