# 12. Best practice programmatiche: meno richieste duplicate, filiera leggibile

> **Stato della fonte.** *Programmatic Best Practices* v1 è una **bozza in consultazione pubblica** del Programmatic
> Governance Council di IAB Tech Lab, pubblicata il 16 settembre 2026, commenti aperti fino al 16 ottobre 2026
> ([pagina ufficiale](https://iabtechlab.com/standards/supply-chain-foundations/programmatic-standard-practices/),
> [PDF](https://iabtechlab.com/wp-content/uploads/2026/09/Public-Comment-Programmatic-Best-Practices-v1-1.pdf)).
> Verificato l'11 dicembre 2026: non risulta ancora una versione finale. Sono pratiche **volontarie**, non una
> specifica tecnica. Il testo è sotto licenza CC BY-NC-ND 4.0, che non consente opere derivate: qui c'è una sintesi con
> parole nostre e il confronto con il laboratorio, non una traduzione.

## L'idea di fondo

Ogni richiesta d'offerta dovrebbe corrispondere a una persona o a un pubblico reale, a un dispositivo attestato e a
una filiera nota e verificabile. Il problema che la bozza mette al centro è la **moltiplicazione delle richieste per la
stessa opportunità**: wrapper di header bidding, aste lato server e rivenditori fanno arrivare alla stessa DSP la stessa
impression più volte. Ogni copia costa banda, calcolo e aste in più a tutta la filiera, e rende più difficile capire
che cosa si sta comprando. La regola di partenza: a ogni partner una richiesta per opportunità, per meccanismo di
integrazione o dominio del partner. Ognuno resta libero di scegliere i partner, ma dovrebbe sapere che valore porta
ciascuno.

## Le sette pratiche e il laboratorio

| # | Cosa chiede, in breve | Nel laboratorio |
|---|---|---|
| 1 | **Standard**: campi richiesti dell'ultima versione diffusa di OpenRTB, ads.txt e sellers.json aggiornati | Sottoinsieme di OpenRTB 2.x; ads.txt di gazzetta.local e sellers.json di SSP ed exchange, ricaricati dalle DSP ogni 30 s |
| 2 | **Contabilità e filiera**: il compratore deve poter sapere chi ha generato la richiesta e che strada ha fatto; `schain` in ogni richiesta | La SSP crea il primo nodo, l'exchange aggiunge il suo; le DSP verificano ogni nodo e scartano i percorsi non autorizzati ([capitolo 10](10-supply-chain-e-qualita.md)) |
| 3 | **Bid caching e bid pooling**: non riusare un'offerta oltre la sua scadenza (`imp.exp`, `bid.exp`) né su opportunità diverse in modo sostanziale | Non modellato: il lab non riusa mai un'offerta, ogni asta chiede offerte nuove |
| 4 | **Placement**: un identificativo (GPID o `tagid`) per ogni spazio reale; non più id che spazi, non id diversi per formato sullo stesso spazio | Un `tagid` per slot (`gazzetta.local/box`, `…/top`); nessuno slot multiformato |
| 5 | **Ad refresh**: dichiararlo con l'oggetto `Refresh` di OpenRTB e non fare aste più spesso dell'intervallo di refresh | Non modellato: Gazzetta non ricarica gli annunci mentre la pagina è aperta |
| 6 | **Duplicazione delle richieste**: niente repliche, niente "fan out" (un deal o un elemento di un array per richiesta), supporto a richieste multi-impression e multi-formato e a risposte multi-bid; la duplicazione che resta deve essere limitata e osservabile | **Misurata**: vedi sotto. I deal viaggiano tutti nello stesso `pmp.deals`, senza fan out |
| 7 | **Integrità della richiesta**: non togliere o riscrivere campi senza accordo, non cambiare gli id né le loro associazioni (un'offerta nata per il `tid` *abc* non vince un'asta con un altro `tid`), niente ID bridging non dichiarato in `eids` | L'exchange aggiunge solo il proprio nodo alla `schain` e lascia `source.tid` intatto; `buyeruid` viene dal cookie sync della SSP; nessun `eids` |

## Duplicazione: variazione e replica

La bozza distingue due tipi di duplicazione:

- **variazione**: la stessa opportunità arriva più volte ma per percorsi diversi, o con informazioni diverse in modo
  sostanziale (un'altra SSP, un altro exchange, un'altra `schain`);
- **replica**: copie identiche, o con differenze irrilevanti. Da non fare.

Il dato che permette di riconoscerle è `source.tid`, l'id della transazione che l'editore assegna all'opportunità e
che tutti i passaggi devono conservare (pratica 7). Nel laboratorio ogni DSP conta, per ogni `tid`, da quanti percorsi
diversi le è arrivato (l'ultimo nodo della `schain`, cioè l'exchange): un percorso nuovo è una variazione, lo stesso
percorso una replica ([`cmd/dsp/dup.go`](../lab/cmd/dsp/dup.go), `/stats` → `duplicazione`, colonna «richieste per
opportunità» nella scheda Qualità della dashboard).

Misura dell'11 dicembre 2026, 300 richieste del simulatore, seme 42, senza click-farm; le DSP riavviate prima di ogni giro:

| modalità | richieste alle tre DSP | per opportunità | vendute | ricavo editore | eCPM netto |
|---|---|---|---|---|---|
| header bidding (3 SSP in parallelo) | 2054 | 6,8 | 256 (85%) | 0,6717 € | 2,62 € |
| waterfall (SSP in sequenza) | 1030 | 3,4 | 256 (85%) | 0,4418 € | 1,73 € |

In header bidding alfa, collegata a tutti e tre gli exchange, ha ricevuto 287 opportunità da 3 percorsi ciascuna, beta
e lenta da 2; le 15 richieste di `ssp-x` sono arrivate da un percorso solo. Repliche: 0.

La duplicazione qui è **variazione**, ed è il prezzo dell'header bidding: le richieste raddoppiano, ma la concorrenza
fra percorsi porta il 52% di ricavo in più all'editore con lo stesso numero di vendite. Le best practice non chiedono
di eliminarla, chiedono che ogni percorso abbia un valore e che la duplicazione resti osservabile. La SPO
([capitolo 10](10-supply-chain-e-qualita.md)) è la risposta lato compratore: alfa e lenta rifiutano il percorso
rivenditore di `ssp-c`, ma la richiesta l'hanno già ricevuta ed elaborata. Il costo lo evita solo chi la richiesta non
la manda.

```bash
cd lab
docker compose restart dsp-alfa dsp-beta dsp-lenta          # azzera i contatori
docker compose --profile simulazione run --rm publisher
docker compose exec dsp-alfa wget -qO- 127.0.0.1:8090/stats  # → duplicazione
```

## Cosa il laboratorio non mostra

Bid caching e scadenze delle offerte, ad refresh, richieste multi-impression e multi-formato, risposte multi-bid e
`eids`: il lab manda una sola impression per richiesta e non conserva offerte fra un'asta e l'altra. Sono buoni
esercizi di estensione: per esempio far ricaricare lo slot `top` ogni 30 secondi dichiarandolo nell'oggetto `Refresh`,
e verificare dai log degli exchange che le aste non partano più spesso.

---

Indietro: [11. Standard e fonti](11-standard-e-fonti.md) · [Indice](../README.md) · Avanti: [Glossario](glossario.md)
