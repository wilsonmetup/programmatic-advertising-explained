# 8. Perché Go per le aste in tempo reale

Nel RTB un'asta deve chiudersi entro `tmax`, di solito un centinaio di millisecondi, **compresa** la rete fra exchange e
DSP. Il software dell'Ad Exchange e delle DSP ha quindi pochi millisecondi di "calcolo" a disposizione, per migliaia di
richieste al secondo. Go è una scelta diffusa in questo tipo di sistemi, e non per caso.

| Esigenza del RTB | Cosa offre Go |
|---|---|
| Inviare la bid request a **tutte le DSP in parallelo** | le **goroutine**: thread leggerissimi, se ne avviano migliaia per richiesta senza costi rilevanti |
| **Tagliare** chi non risponde entro `tmax` | `context.WithTimeout`: una scadenza unica che si propaga a tutte le chiamate di rete |
| Raccogliere le risposte man mano che arrivano | i **channel** e `select`, pensati proprio per "il primo che arriva, o la scadenza" |
| Molte connessioni HTTP verso pochi partner | `net/http` con **connessioni riusate** (keep-alive): niente handshake TCP a ogni asta |
| Latenza **stabile**, non solo media bassa | garbage collector a pause brevi e binari compilati, senza riscaldamento della JIT |
| Deploy semplice su molti server | un **binario statico** unico: l'immagine Docker del laboratorio pesa pochi MB |

Il cuore dell'asta del laboratorio, in [`lab/internal/auction/auction.go`](../lab/internal/auction/auction.go), è
proprio questo schema:

```go
ctx, cancel := context.WithTimeout(parent, tmax)
defer cancel()
for _, b := range bidders {
    go func(b Bidder) {            // una goroutine per DSP
        c, err := b.Bid(ctx)       // la chiamata HTTP eredita la scadenza
        ch <- answer{b.Seat(), c, err}
    }(b)
}
// raccoglie dal channel finché tutti hanno risposto o scade tmax
```

## Il millisecondo misurato

Nel laboratorio una delle tre DSP (`lenta`) risponde, di default, dopo 150 ms: oltre il `tmax` di 100 ms. Con lo
stesso traffico sull'inventory di gazzetta.local (300 impression, 16 in parallelo, stesso seme casuale), misurato il
9 dicembre 2026 su un portatile:

| Scenario | Latenza asta (mediana) | Impression vendute | Ricavo editore | eCPM |
|---|---|---|---|---|
| DSP `lenta` a 150 ms (fuori tempo) | ~92 ms | 85% | 0,42 € | 1,65 € |
| DSP `lenta` a 5 ms (in tempo) | ~9 ms | 100% | 0,86 € | 2,88 € |

La DSP lenta **non vince mai un'asta**, anche se le sue campagne offrono fino a 12 € CPM. L'exchange deve comunque
aspettarla fino al taglio, e l'editore perde la sua concorrenza: meno impression vendute e prezzi più bassi. In
un'asta al secondo prezzo, il prezzo lo fa proprio il secondo offerente. I numeri cambiano da macchina a macchina; la
differenza fra i due scenari no. Riproducili con i comandi del [laboratorio](../lab/README.md#esperimenti), e guarda
ogni singola asta nella radiografia della dashboard.

Il registro delle transazioni su MySQL resta **fuori** da questo percorso: l'exchange mette ogni asta in una coda in
memoria e un'altra goroutine la scrive a lotti. Una scrittura su database dentro l'asta costerebbe millisecondi a
ogni impression.

Lo stesso schema vale per il **bus degli eventi**: exchange e ad server pubblicano aste, decisioni ed eventi su
**Redpanda** (compatibile Kafka) tramite il suo HTTP proxy, con una coda in memoria e lotti per topic. Se il broker è
giù l'asta non rallenta: i lotti falliti si contano come scartati. Nel laboratorio, con Redpanda spento, la latenza
mediana è rimasta la stessa e MySQL ha registrato tutte le aste ([esperimento 9](../lab/README.md#9-il-bus-degli-eventi)).
Dal bus leggono due consumatori indipendenti, ognuno col suo consumer group e i suoi offset: l'antifrode in Go e
ClickHouse ([esperimento 10](../lab/README.md#10-click-farm-e-antifrode-sivt)).

---

Indietro: [7. Mobile, formati e futuro](07-mobile-formati-futuro.md) · [Indice](../README.md) · Avanti: [9. Campagna e misurazione](09-dalla-campagna-alla-misurazione.md)
