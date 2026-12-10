<?php

// Lezione 6: impression, viewable e clic sono eventi distinti dalla vittoria; la chiave unica tid+type scarta i duplicati.

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('ad_events', function (Blueprint $table) {
            $table->id();
            $table->string('tid', 40);
            $table->string('type', 8);
            $table->boolean('measurable')->default(true);
            $table->string('ssp', 40)->nullable();
            $table->string('dsp', 40)->nullable();
            $table->string('campaign', 80)->nullable();
            $table->string('slot', 40)->nullable();
            $table->decimal('gross_price', 8, 2)->nullable();
            $table->dateTime('created_at', 3)->index();
            $table->unique(['tid', 'type']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('ad_events');
    }
};
