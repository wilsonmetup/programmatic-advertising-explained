# Programmatic Advertising — corso web

Il corso di Programmatic Advertising come sito statico, servito in locale da nginx in Docker su
`http://programmatic.advertising.local/`.

Il corso ha nove lezioni (dai fondamenti al Real-Time Bidding e OpenRTB, fino all'architettura in Go e al laboratorio
Gazzetta Locale), più esame finale, soluzioni, glossario e fonti. Esiste in due versioni con lo stesso contenuto:

| File | Cosa è |
|---|---|
| [`html/index.html`](html/index.html) | versione **interattiva**: indice e ricerca, quiz con verifica, simulatori, progressi salvati nel browser (`localStorage`, nessun dato inviato a un server) |
| [`docs/programmatic-advertising-corso.md`](docs/programmatic-advertising-corso.md) | versione **Markdown**: stesse lezioni, i simulatori diventano esercizi statici |

## Struttura

```
web/
├── docker/
│   ├── docker-compose.yml                  nginx 1.27, porta 80
│   └── config/
│       ├── nginx.conf
│       └── programmatic-advertising.conf   virtual host programmatic.advertising.local
├── html/index.html                         corso interattivo (montato in sola lettura su /var/www)
└── docs/programmatic-advertising-corso.md  corso in Markdown
```

## Avvio

1. Aggiungi il nome host in `/etc/hosts`:

   ```bash
   sudo nano /etc/hosts
   ```

   ```
   127.0.0.1 programmatic.advertising.local
   ::1       programmatic.advertising.local
   ```

   Su macOS la riga `::1` evita circa 5 secondi di attesa a ogni richiesta, perché i nomi `.local` passano anche da Bonjour.

2. Avvia nginx dalla cartella `docker/`:

   ```bash
   cd docker
   docker compose up -d
   ```

3. Apri <http://programmatic.advertising.local/>.

Per fermarlo: `docker compose down` (sempre da `docker/`).

## Note

- Il container si chiama `nginx` e usa la porta **80** dell'host: se uno dei due è già occupato, `up` fallisce.
- `html/` è montata in sola lettura: una modifica a `index.html` si vede ricaricando la pagina, senza riavviare.
- I simulatori del corso girano nel browser e non sono collegati al laboratorio in [`../lab`](../lab).
