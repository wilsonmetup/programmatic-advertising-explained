<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('auctions', function (Blueprint $table) {
            $table->id();
            $table->string('request_id', 40)->unique();
            $table->string('site', 120);
            $table->string('slot', 40);
            $table->string('size', 20)->nullable();
            $table->string('user_id', 80)->nullable();
            $table->decimal('floor', 8, 2);
            $table->unsignedTinyInteger('auction_type');
            $table->unsignedSmallInteger('tmax');
            $table->boolean('sold');
            $table->string('winner_dsp', 40)->nullable();
            $table->string('winner_campaign', 80)->nullable();
            $table->decimal('clearing_price', 8, 2)->nullable();
            $table->decimal('latency_ms', 9, 3);
            $table->unsignedTinyInteger('dsp_asked');
            $table->unsignedTinyInteger('dsp_answered');
            $table->unsignedTinyInteger('dsp_late');
            $table->dateTime('created_at', 3)->index();
        });

        Schema::create('auction_bids', function (Blueprint $table) {
            $table->id();
            $table->string('request_id', 40)->index();
            $table->string('dsp', 40);
            $table->string('campaign', 80)->nullable();
            $table->decimal('price', 8, 2)->nullable();
            $table->decimal('latency_ms', 9, 3);
            $table->string('outcome', 16);
            $table->dateTime('created_at', 3)->index();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('auction_bids');
        Schema::dropIfExists('auctions');
    }
};
