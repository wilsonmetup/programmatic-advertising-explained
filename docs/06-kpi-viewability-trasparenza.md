# 6. KPI, viewability, brand safety e trasparenza

## Le metriche

Il programmatic non manda in pensione le metriche classiche, ma le legge con una logica diversa.

| Metrica | Formula | A cosa serve |
|---|---|---|
| **CPM** | costo / impression × 1000 | prezzo di mille impression |
| **eCPM** | ricavo (o spesa) / impression × 1000 | CPM *effettivo* medio, confrontabile fra campagne e modelli diversi |
| **vCPM** | costo / impression *viewable* × 1000 | paga solo ciò che è stato visto davvero |
| **CTR** | clic / impression | interesse suscitato |
| **CPC** | costo / clic | costo del traffico |
| **CPA / CPL** | costo / acquisizioni (o lead) | costo del risultato |
| **CPUL** | costo / utenti unici atterrati sulla landing | come il CPC ma senza doppioni e clic di bot |
| **Bounce rate** | % di utenti che lasciano la landing senza azioni di valore | qualità del traffico |
| **Average session** | durata e pagine della sessione | coinvolgimento dopo il clic |

Due principi:

- **ottimizzare non è spendere meno, è spendere meglio**: meglio pagare di più per contatti di qualità che poco per una
  massa che non diventerà mai cliente;
- non bisogna inseguire chi **si sarebbe convertito comunque**: il valore sta nei segmenti che la campagna fa davvero
  cambiare.

Per le campagne di **performance** conta la qualità dei lead; per quelle di **branding** la qualità dell'esposizione:
vCPM, CPUL, bounce rate e durata della sessione.

## Viewability

La **viewability** misura le impression **effettivamente visibili**. Un banner in fondo alla pagina, se l'utente non ci
arriva, è stato *erogato* ma non *visto*.

Lo standard di riferimento (IAB / MRC) considera *viewable* un'impression display visibile **almeno al 50% per almeno
un secondo** (due secondi per il video). I fornitori però misurano con tecnologie diverse, quindi i numeri non sono
sempre confrontabili.

Per migliorarla, la guida IAB indica: contenuti che trattengono l'utente, pagine progettate per posizionare bene gli
annunci, **bassa latenza** di caricamento. I formati piccoli (300×250, 728×90) tendono a essere più viewable di quelli
grandi, che però possono incidere di più sull'engagement.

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
**sellers.json** e **SupplyChain object** (chi ha toccato l'impression lungo la filiera); verifiche di terze parti
indipendenti dai certificatori pre-campagna.

---

Indietro: [5. Dati e targeting](05-dati-e-targeting.md) · [Indice](../README.md) · Avanti: [7. Mobile, formati e futuro](07-mobile-formati-futuro.md)
