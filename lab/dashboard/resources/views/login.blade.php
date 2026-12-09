@extends('layouts.app')
@section('title', 'Accesso')
@push('style')
.login{max-width:360px;margin:12vh auto;padding:0 16px}.login h1{font-size:20px;margin:0 0 4px}.login p{margin:0 0 16px;color:var(--ink2)}
.login label{display:block;font-weight:600;margin:12px 0 4px}.login input{width:100%;font:inherit;padding:8px 10px;border:1px solid var(--line);border-radius:4px}
.login button{margin-top:16px;width:100%;padding:9px;font:600 14px system-ui;background:var(--ink);color:#fff;border:0;border-radius:4px;cursor:pointer}
.err{color:var(--crit);margin-top:10px}
@endpush
@section('content')
<main class="login card">
  <h1>Programmatic Advertising</h1>
  <p>Dashboard del laboratorio: aste, vendite e acquisti di gazzetta.local.</p>
  <form method="post" action="/login">
    @csrf
    <label for="username">Nome utente</label>
    <input id="username" name="username" value="{{ old('username') }}" autocomplete="username" required autofocus>
    <label for="password">Password</label>
    <input id="password" name="password" type="password" autocomplete="current-password" required>
    @error('username')<div class="err" role="alert">{{ $message }}</div>@enderror
    <button type="submit">Accedi</button>
  </form>
</main>
@endsection
