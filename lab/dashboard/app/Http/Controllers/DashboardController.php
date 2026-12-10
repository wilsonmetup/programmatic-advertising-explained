<?php

namespace App\Http\Controllers;

use App\Support\Lenses;
use App\Support\MarketStats;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Http;
use Illuminate\View\View;

class DashboardController extends Controller
{
    public function __construct(private MarketStats $stats, private Lenses $lenses) {}

    public function index(): View
    {
        return view('dashboard');
    }

    public function summary(Request $request): JsonResponse
    {
        $minutes = max(1, min(1440, (int) $request->query('minutes', 60)));
        $out = $this->stats->summary(now()->subMinutes($minutes));
        $out['campagne'] = $this->campaigns();

        return response()->json($out);
    }

    public function lenses(Request $request): JsonResponse
    {
        $minutes = max(1, min(1440, (int) $request->query('minutes', 60)));

        return response()->json($this->lenses->all(now()->subMinutes($minutes)));
    }

    public function auction(string $requestId): View
    {
        $data = $this->stats->auction($requestId);
        abort_if($data === null, 404);

        return view('asta', $data);
    }

    private function campaigns(): array
    {
        try {
            $r = Http::timeout(1)->get(rtrim(config('services.trading_desk.url'), '/').'/report');

            return $r->successful() ? (array) $r->json() : [];
        } catch (\Throwable) {
            return [];
        }
    }
}
