# 5. Dati e targeting

Il programmatic è **data-driven**: il valore di un'impression dipende dal contesto e, quando disponibili e
utilizzabili lecitamente, dai segnali sul pubblico. Identificare una persona non è un requisito dell'acquisto.

## Le fonti dei dati

| Tipo | Da dove arriva | Esempi |
|---|---|---|
| **First-party** | raccolti direttamente dall'azienda o dall'editore | CRM, acquisti, iscritti, comportamento sul sito o nell'app |
| **Second-party** | dati di prima parte di un partner, condivisi per accordo | segmenti di un editore di viaggi per una compagnia aerea |
| **Third-party** | aggregati e venduti da fornitori esterni | segmenti socio-demografici, di interesse o intenzione |

“First-party” descrive la relazione di raccolta, **non un'esenzione privacy**. Verificare provenienza, finalità,
accuratezza, aggiornamento, copertura e diritti d'uso. Un segmento “in mercato auto” è spesso un'inferenza, non un
fatto certo. Una DMP può normalizzare eventi in segmenti; una CDP tende a unificare dati proprietari per più casi
d'uso, non soltanto pubblicitari. I confini commerciali variano e nessuna delle due è obbligatoria per il RTB.

## I tipi di targeting

- **Comportamentale**: storia di navigazione o interazioni, dove raccolta e uso sono consentiti.
- **Socio-demografico**: età, genere o altre caratteristiche dichiarate o stimate; distinguere le due origini.
- **Geografico**: paese, città o posizione; precisione, permessi e necessità del dato vanno valutati.
- **Contestuale**: contenuto della pagina, non storia dell'utente; pneumatici invernali accanto a un articolo sulla neve.
- **Retargeting**: raggiungere chi ha già interagito con il brand; prevedere durata ed esclusione dei già convertiti.
- **Lookalike**: cercare profili simili a un pubblico di partenza; misurare qualità e possibili distorsioni del modello.

## Cookie e identità: cosa cambia davvero

I cookie di terza parte sono uno dei meccanismi storici del riconoscimento cross-site. Nel **cookie syncing** due
piattaforme associano identificativi diversi: non esiste automaticamente un ID universale. Anche quando il browser
lo permette, il trattamento deve rispettare finalità e scelte dell'utente.

**Stato delle fonti verificato il 9 dicembre 2026**, non promessa di disponibilità su ogni dispositivo:

- WebKit annunciò il blocco completo dei cookie di terza parte in Safari il **24 marzo 2020**, dopo l'introduzione
  di ITP nel 2017: le due date non sono equivalenti.
- Google il **22 aprile 2025** confermò il mantenimento della scelta dell'utente in Chrome, senza un nuovo prompt
  dedicato. Non è corretto progettare assumendo una data universale di eliminazione dei cookie su tutti i browser.
- Il **17 ottobre 2025** Google annunciò il ritiro di varie tecnologie Privacy Sandbox, fra cui Topics, Protected
  Audience e Attribution Reporting API. Non presentarle come sostituti universalmente disponibili dei cookie;
  verificare stato e calendario di dismissione della singola API prima di integrarla.

Le restrizioni agli identificativi incidono su retargeting, deduplicazione della reach, frequency cap e attribuzione,
**anche quando la selezione dell'annuncio è contestuale**. Il contestuale può funzionare senza identità cross-site,
ma non rende automaticamente anonimi gli altri dati della richiesta (per esempio IP, URL e identificativi nei log).

Email sottoposte a hash e identificativi alternativi non sono automaticamente anonimi: se collegabili a persone
restano dati personali. Non usare fingerprinting o segnali alternativi per aggirare un rifiuto del tracking.

## Privacy e consenso: tre livelli da non confondere

1. **Normativa**: in UE distinguere accesso/archiviazione sul dispositivo (ePrivacy e disciplina nazionale) e
   trattamento di dati personali (GDPR). Per il tracciamento pubblicitario non necessario è normalmente richiesto
   consenso preventivo; la base giuridica va valutata per ciascuna finalità, non per l'etichetta “programmatic”.
2. **Segnali tecnici**: la CMP raccoglie e comunica le scelte. TCF di IAB Europe e GPP di IAB Tech Lab standardizzano
   segnali: una stringa presente non dimostra da sola consenso valido né conformità dell'intera filiera.
3. **Regole delle piattaforme**: browser e sistemi operativi possono impedire una funzione anche se il trattamento
   ha una base giuridica. Nelle app Apple, ATT disciplina il tracking nei casi previsti dalla piattaforma;
   autorizzazione ATT e consenso GDPR non sono intercambiabili.

In pratica: non attivare tracking non necessario prima della scelta; propagare rifiuto e revoca; verificare finalità
e vendor consentiti; minimizzare campi nei bidstream e conservazione nei log. Un rifiuto non autorizza a ricostruire
l'identità con altri mezzi. Il trattamento eventualmente necessario per sicurezza o erogazione va valutato a parte:
“senza consenso = nessun dato personale mai” è una semplificazione scorretta, come “contestuale = nessun obbligo”.

Questa è una guida tecnica, non un parere legale. Riferimenti ufficiali e date nel
[capitolo 11](11-standard-e-fonti.md); per l'Italia, partire dalle linee guida del Garante su cookie e tracciamento.

---

Indietro: [4. Modalità di acquisto](04-modalita-di-acquisto.md) · [Indice](../README.md) · Avanti: [6. KPI, viewability e trasparenza](06-kpi-viewability-trasparenza.md)
