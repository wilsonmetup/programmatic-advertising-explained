# 7. Mobile, formati e futuro

## Mobile programmatic

Nel mobile bisogna distinguere browser e app:

- il tracciamento del comportamento da mobile e i dati di **geolocalizzazione** hanno reso il targeting molto più
  preciso in alcuni contesti, ma dipendono da permessi, qualità del segnale e limiti privacy;
- l'inventory si allarga su due fronti: il **web mobile**, simile al desktop salvo formati e fruizione, e le **app**, che
  usano SDK e identificativi soggetti alle regole del sistema operativo; notifiche e sensori non sono
  automaticamente inventory pubblicitaria o segnali disponibili alle DSP;
- gli utenti consultano lo smartphone in ogni momento e in ogni fase del processo d'acquisto: campagne più mirate e
  formati più adatti alle abitudini, alla posizione e alla connessione.

## Formati

- **Display**: i banner classici (300×250, 728×90, 320×50 su mobile).
- **Video**: CPM e disponibilità dipendono dal mercato e dal posizionamento; standard come VAST descrivono l'annuncio video al player.
- **Native**: annunci che si adattano al contenuto circostante, restando riconoscibili come pubblicità;
  non garantiscono l'aggiramento degli ad blocker.
- **Connected TV, audio digitale, digital out-of-home**: acquisti automatizzati su smart TV, flussi audio e
  schermi fisici; non necessariamente aste aperte e non sempre una impression equivale a una singola persona.

Il dibattito si è spostato dalla sola qualità dell'inventory alla **pertinenza** e alla capacità di **coinvolgimento**
del messaggio.

## Video, CTV, audio e DOOH: cosa cambia nel flusso

- **VAST** descrive media ed eventi per il player; OpenRTB tratta l'acquisto: i due standard non sono alternativi.
  Wrapper concatenati, codec incompatibili o timeout possono far fallire il rendering dopo una vittoria.
- **SSAI (Server-Side Ad Insertion)** inserisce l'annuncio nel flusso video/audio sul server; l'inserimento client-side
  avviene invece nel player. Lo stitching sul server non prova che lo schermo fosse acceso o visto: verificare
  eventi del player, deduplicazione e compatibilità della misura.
- **CTV**: uno schermo può avere più spettatori (*co-viewing*). Distinguere dispositivi, famiglie e persone;
  negli *ad pod* (blocchi pubblicitari) contano durata totale, durata degli spot e separazione degli inserzionisti.
- **Audio**: distinguere download, avvio e ascolto; completamento dello spot non equivale ad attenzione.
- **DOOH**: un passaggio sullo schermo può generare contatti stimati per più persone. Chiedere fonte e metodo
  di stima, fascia oraria e unità di prezzo; non confrontare direttamente i contatti stimati con impression web.

Fonti tecniche VAST/OpenRTB e limiti di interoperabilità nel [capitolo 11](11-standard-e-fonti.md).

## Dove sta andando il mercato

1. **Dati di prima parte e contesto**: opportunità da validare; provenienza diretta non garantisce
   accuratezza, consenso o risultati migliori.
2. **Governance dei dati**: DMP, CDP e clean room rispondono a esigenze diverse; scegliere per caso d'uso,
   accessi consentiti e qualità della misura, non per una presunta piattaforma obbligatoria.
3. **Programmatic anche per il branding**, non solo per la performance, grazie a video e native.
4. **Intelligenza artificiale** come leva trasversale: modelli predittivi nella pianificazione, targeting e offerte
   automatiche durante la campagna, integrazione di fonti diverse nella misurazione.
5. **Trasparenza della filiera**: brand safety, standard di viewability verificati, valutazione post-campagna
   indipendente.
6. **KPI giusti per ogni obiettivo**, misurati in modo continuo.

Il vantaggio competitivo non verrà dall'adozione dell'intelligenza artificiale in sé, ma dalla capacità di integrarla con
**dati solidi, competenze adeguate e una governance** che mantenga il controllo delle decisioni.

---

Indietro: [6. KPI e viewability](06-kpi-viewability-trasparenza.md) · [Indice](../README.md) · Avanti: [8. Perché Go per le aste](08-perche-go.md)
