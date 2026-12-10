<?php

use App\Http\Controllers\DashboardController;
use App\Http\Controllers\LoginController;
use Illuminate\Support\Facades\Route;

Route::middleware('guest')->group(function () {
    Route::get('/login', [LoginController::class, 'show'])->name('login');
    Route::post('/login', [LoginController::class, 'login'])->middleware('throttle:10,1');
});

Route::middleware('auth')->group(function () {
    Route::get('/', [DashboardController::class, 'index'])->name('dashboard');
    Route::get('/api/summary', [DashboardController::class, 'summary']);
    Route::get('/api/lenti', [DashboardController::class, 'lenses']);
    Route::get('/aste/{requestId}', [DashboardController::class, 'auction'])
        ->where('requestId', '[A-Za-z0-9\-]+')->name('asta');
    Route::post('/logout', [LoginController::class, 'logout'])->name('logout');
});
