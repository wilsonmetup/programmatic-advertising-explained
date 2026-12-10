<?php

// Lezione 5: ogni decisione ricorda se il lettore aveva dato il consenso e in quale sezione era la pagina.

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('ad_decisions', function (Blueprint $table) {
            $table->boolean('consent')->default(true);
            $table->string('section', 30)->nullable();
        });
    }

    public function down(): void
    {
        Schema::table('ad_decisions', fn (Blueprint $table) => $table->dropColumn(['consent', 'section']));
    }
};
