<!doctype html>
<html lang="it">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="csrf-token" content="{{ csrf_token() }}">
<title>@yield('title', 'Dashboard') · Programmatic Advertising</title>
<style>
:root{--bg:#f5f5f7;--surf:#fff;--ink:#17171c;--ink2:#5b5b66;--line:#e2e2e8;--grid:#ececf0;--alfa:#257de0;--beta:#f47230;--lenta:#00b894;--ok:#0a7d1e;--crit:#c62828;--acc:#d6336c}
*{box-sizing:border-box}body{margin:0;font:14px/1.45 system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--ink);background:var(--bg)}
a{color:inherit}.top{display:flex;align-items:center;justify-content:space-between;gap:16px;padding:10px 20px;background:var(--surf);border-bottom:1px solid var(--line);flex-wrap:wrap}
.top b{font-size:15px}.top nav{display:flex;gap:14px;align-items:center;color:var(--ink2)}
.top button,.btn{font:inherit;border:1px solid var(--line);background:var(--surf);padding:4px 10px;border-radius:4px;cursor:pointer}
.wrap{padding:16px 20px;display:grid;gap:14px}.card{background:var(--surf);border:1px solid var(--line);border-radius:6px;padding:14px;min-width:0}
.card h2{font-size:13px;margin:0 0 10px;color:var(--ink2);font-weight:600;text-transform:uppercase;letter-spacing:.04em}
.kpi{display:grid;grid-template-columns:repeat(6,minmax(0,1fr));gap:12px}.kpi .v{font:700 24px/1.15 system-ui;font-variant-numeric:tabular-nums}.kpi .l{color:var(--ink2);font-size:12px}
.two{display:grid;grid-template-columns:1fr 1fr;gap:14px}
table{width:100%;border-collapse:collapse;font-variant-numeric:tabular-nums}th,td{text-align:left;padding:6px 8px;border-bottom:1px solid var(--grid);font-size:13px;white-space:nowrap}
th{color:var(--ink2);font-weight:600}td.n,th.n{text-align:right}.scroll{overflow:auto}
.dot{display:inline-block;width:8px;height:8px;border-radius:50%;margin-right:6px;vertical-align:middle}
.legend{display:flex;gap:14px;font-size:12px;color:var(--ink2);margin-bottom:6px}.muted{color:var(--ink2)}
.note{font-size:12px;color:var(--ink2);border-left:3px solid var(--acc);padding:4px 10px;background:var(--surf)}
.status{font-size:12px;padding:1px 6px;border-radius:3px;border:1px solid var(--line)}
.status.won{border-color:var(--ok);color:var(--ok)}.status.late,.status.error{border-color:var(--crit);color:var(--crit)}
.tip{position:fixed;pointer-events:none;background:#17171c;color:#fff;font-size:12px;padding:6px 8px;border-radius:4px;display:none;z-index:9;white-space:nowrap}
:focus-visible{outline:2px solid var(--acc);outline-offset:2px}
@media(max-width:1100px){.kpi{grid-template-columns:repeat(3,minmax(0,1fr))}.two{grid-template-columns:1fr}}
@media(max-width:600px){.kpi{grid-template-columns:repeat(2,minmax(0,1fr))}}
@stack('style')
</style>
</head>
<body>
@auth
<header class="top">
  <b><a href="{{ route('dashboard') }}" style="text-decoration:none">Programmatic Advertising · Dashboard</a></b>
  <nav>@yield('nav')<span>{{ auth()->user()->name }}</span>
    <form method="post" action="{{ route('logout') }}">@csrf<button type="submit">Esci</button></form>
  </nav>
</header>
@endauth
@yield('content')
<div class="tip" id="tip" role="status" aria-live="polite"></div>
@stack('script')
</body>
</html>
