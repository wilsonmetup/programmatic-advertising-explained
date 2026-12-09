# 6. KPI, viewability, brand safety e trasparenza

## Le metriche

Il programmatic non manda in pensione le metriche classiche, ma le legge con una logica diversa.

| Metrica | Formula | A cosa serve |
|---|---|---|
| **CPM** | costo / impression × 1000 | prezzo di mille impression |
| **eCPM** | ricavo (o spesa) / impression × 1000 | CPM *effettivo* medio, confrontabile fra campagne e modelli diversi |
| **vCPM** | costo / impression *viewable* × 1000 | costo per esposizioni che superano le soglie di visibilità |
| **CTR** | clic / impression × 100 | interesse suscitato |
| **CPC** | costo / clic | costo del traffico |
| **CPA / CPL** | costo / acquisizioni (o lead) | costo del risultato |
| **CPUL** | costo / utenti unici atterrati sulla landing | costo per visitatore deduplicato; richiede filtri IVT separati |
| **Bounce rate** | quota di sessioni “rimbalzate”, secondo la definizione dello strumento | qualità del traffico; non confrontare definizioni diverse |
| **Average session** | durata e pagine della sessione | coinvolgimento dopo il clic |

Due principi:

- **ottimizzare non è spendere meno, è spendere meglio**: meglio pagare di più per contatti di qualità che poco per una
  massa che non diventerà mai cliente;
- non bisogna inseguire chi **si sarebbe convertito comunque**: il valore sta nei segmenti che la campagna fa davvero
  cambiare.

Per le campagne di **performance** conta la qualità dei lead; per quelle di **branding** la qualità dell'esposizione:
vCPM, CPUL, bounce rate e durata della sessione.

## Viewability

La **viewability** misura l'**opportunità di vedere** un annuncio, non attenzione, ricordo o persone reali.
Un banner in fondo alla pagina può essere erogato senza raggiungere la soglia di visibilità.

Lo standard di riferimento (IAB / MRC) considera *viewable* un'impression display visibile **almeno al 50% per almeno
un secondo continuo** (per il video, almeno il 50% per due secondi continui durante la riproduzione).
Sono soglie di riferimento per i contesti applicabili, con eccezioni: per grandi annunci display, almeno
242.500 pixel, la soglia di area può essere il 30%. Per il desktop la scheda del browser deve essere in primo piano.
Non trasferire queste soglie automaticamente a CTV, audio o DOOH. I fornitori misurano con tecnologie diverse:
verificare perimetro e metodo prima di confrontare i numeri.

Per migliorarla, la guida IAB indica: contenuti che trattengono l'utente, pagine progettate per posizionare bene gli
annunci e **bassa latenza** di caricamento. Non esiste un formato sempre migliore: contano layout,
scorrimento, device e modalità di caricamento.

Dichiarare la quota misurabile e usare le impression **misurabili** come denominatore della viewability.
Per esempi numerici, ROAS, attribuzione e incrementalità: [capitolo 9](09-dalla-campagna-alla-misurazione.md).
Riferimenti di misura: [MRC e standard](11-standard-e-fonti.md).

## Brand safety

Non basta raggiungere il target giusto: l'annuncio deve comparire nel **contesto giusto**, lontano da contenuti che
possano danneggiare la reputazione del brand. Strumenti tipici: liste di esclusione (*blocklist*) o di inclusione
(*allowlist*), classificazione semantica delle pagine, verificatori indipendenti.

## Trasparenza e frodi

Nel mercato aperto l'investitore spesso **non sa in anticipo** dove comparirà il proprio annuncio (a meno di PMP o deal
riservati). I rischi principali:

- **segmentazione errata** del target;
- inventory di bassa qualità o **traffico fraudolento** (bot, siti che si spacciano per altri, impression mai viste);
- filiera opaca, con troppi intermediari che trattengono una parte della spesa.

Contromisure: affidarsi a piattaforme che garantiscono trasparenza su creatività, dati e metodologie di targeting;
standard IAB Tech Lab come **ads.txt** (l'editore dichiara chi è autorizzato a vendere il suo inventory),
**sellers.json** e **SupplyChain object** (identità e percorso dei venditori, non ogni soggetto tecnico); verifiche di terze parti
indipendenti dai certificatori pre-campagna.

Nessuno di questi file garantisce assenza di frode o qualità editoriale. Per un esempio ads.txt, incrocio dei
controlli, SPO e differenza fra safety e suitability: [capitolo 10](10-supply-chain-e-qualita.md).

---

Indietro: [5. Dati e targeting](05-dati-e-targeting.md) · [Indice](../README.md) · Avanti: [7. Mobile, formati e futuro](07-mobile-formati-futuro.md)
