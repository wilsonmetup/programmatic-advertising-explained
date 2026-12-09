<?php

namespace Database\Seeders;

use App\Models\User;
use Illuminate\Database\Seeder;

class DatabaseSeeder extends Seeder
{
    public function run(): void
    {
        $name = env('DASHBOARD_USER');
        $password = env('DASHBOARD_PASSWORD');
        if (! $name || ! $password) {
            $this->command?->warn('DASHBOARD_USER o DASHBOARD_PASSWORD mancanti: nessun utente creato.');

            return;
        }

        User::updateOrCreate(
            ['name' => $name],
            ['email' => $name.'@dashboard.local', 'password' => $password],
        );
    }
}
