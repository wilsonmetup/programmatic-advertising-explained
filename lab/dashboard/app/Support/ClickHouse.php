<?php

// Interrogazioni a ClickHouse via HTTP con parametri lato server ({nome:Tipo}); null se il servizio non risponde.

namespace App\Support;

use Illuminate\Support\Facades\Http;

class ClickHouse
{
    public function rows(string $sql, array $params = []): ?array
    {
        $query = ['default_format' => 'JSON'];
        foreach ($params as $name => $value) {
            $query['param_'.$name] = $value;
        }
        try {
            $r = Http::timeout(2)
                ->withBasicAuth((string) config('services.clickhouse.user'), (string) config('services.clickhouse.password'))
                ->withQueryParameters($query)
                ->withBody($sql, 'text/plain')
                ->post(rtrim((string) config('services.clickhouse.url'), '/').'/');
            $data = $r->successful() ? $r->json('data') : null;

            return is_array($data) ? $data : null;
        } catch (\Throwable) {
            return null;
        }
    }
}
