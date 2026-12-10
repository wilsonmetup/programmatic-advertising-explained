<?php

// Header bidding: le aste interne di ogni exchange si legano con source.tid alla decisione finale dell'ad server.

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('auctions', function (Blueprint $table) {
            $table->string('tid', 40)->nullable()->index();
            $table->string('exchange', 40)->nullable();
            $table->string('deal_id', 40)->nullable();
        });

        Schema::table('auction_bids', function (Blueprint $table) {
            $table->string('deal_id', 40)->nullable();
        });

        Schema::create('ad_decisions', function (Blueprint $table) {
            $table->id();
            $table->string('tid', 40)->unique();
            $table->string('mode', 16);
            $table->string('site', 120);
            $table->string('slot', 40);
            $table->string('size', 20)->nullable();
            $table->string('user_id', 80)->nullable();
            $table->boolean('sold');
            $table->string('winner_ssp', 40)->nullable();
            $table->string('winner_dsp', 40)->nullable();
            $table->string('winner_campaign', 80)->nullable();
            $table->string('deal_id', 40)->nullable();
            $table->decimal('net_price', 8, 2)->nullable();
            $table->decimal('gross_price', 8, 2)->nullable();
            $table->decimal('latency_ms', 9, 3);
            $table->dateTime('created_at', 3)->index();
        });

        Schema::create('ad_decision_ssps', function (Blueprint $table) {
            $table->id();
            $table->string('tid', 40)->index();
            $table->string('ssp', 40);
            $table->string('status', 16);
            $table->decimal('net_price', 8, 2)->nullable();
            $table->decimal('gross_price', 8, 2)->nullable();
            $table->decimal('latency_ms', 9, 3);
            $table->dateTime('created_at', 3)->index();
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('ad_decision_ssps');
        Schema::dropIfExists('ad_decisions');
        Schema::table('auction_bids', fn (Blueprint $table) => $table->dropColumn('deal_id'));
        Schema::table('auctions', function (Blueprint $table) {
            $table->dropIndex(['tid']);
            $table->dropColumn(['tid', 'exchange', 'deal_id']);
        });
    }
};
