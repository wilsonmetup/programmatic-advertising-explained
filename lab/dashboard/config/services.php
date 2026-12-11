<?php

return [

    /*
    |--------------------------------------------------------------------------
    | Third Party Services
    |--------------------------------------------------------------------------
    |
    | This file is for storing the credentials for third party services such
    | as Resend, Postmark, AWS, and more. This file provides the de facto
    | location for this type of information, allowing packages to have
    | a conventional file to locate the various service credentials.
    |
    */

    'postmark' => [
        'key' => env('POSTMARK_API_KEY'),
    ],

    'resend' => [
        'key' => env('RESEND_API_KEY'),
    ],

    'ses' => [
        'key' => env('AWS_ACCESS_KEY_ID'),
        'secret' => env('AWS_SECRET_ACCESS_KEY'),
        'region' => env('AWS_DEFAULT_REGION', 'us-east-1'),
    ],

    'slack' => [
        'notifications' => [
            'bot_user_oauth_token' => env('SLACK_BOT_USER_OAUTH_TOKEN'),
            'channel' => env('SLACK_BOT_USER_DEFAULT_CHANNEL'),
        ],
    ],


    'trading_desk' => [
        'url' => env('TRADING_DESK_URL', 'http://trading-desk:8086'),
    ],

    'clickhouse' => [
        'url' => env('CLICKHOUSE_URL', 'http://clickhouse:8123'),
        'user' => env('CLICKHOUSE_USER', 'lab'),
        'password' => env('CLICKHOUSE_PASSWORD', ''),
    ],

    'adserver' => [
        'url' => env('ADSERVER_URL', 'http://adserver:8082'),
    ],

    'dsp' => [
        'urls' => collect(explode(',', env('DSP_URLS', 'alfa=http://dsp-alfa:8090,beta=http://dsp-beta:8090,lenta=http://dsp-lenta:8090')))
            ->mapWithKeys(fn ($kv) => [trim(strtok($kv, '=')) => trim(substr($kv, strpos($kv, '=') + 1))])->all(),
    ],

];
