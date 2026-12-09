# 5. Dati e targeting

Il programmatic è **data-driven**: il valore di un'impression dipende da *chi* la vede e *dove*.

## Le fonti dei dati

| Tipo | Da dove arriva | Esempi |
|---|---|---|
| **First-party** | raccolti direttamente dall'azienda o dall'editore | CRM, acquisti, iscritti alla newsletter, comportamento sul sito o nell'app |
| **Second-party** | dati di prima parte di un partner, condivisi per accordo | un editore di viaggi che condivide segmenti con una compagnia aerea |
| **Third-party** | aggregati e venduti da fornitori esterni | segmenti socio-demografici, di interesse, di intenzione d'acquisto |

La DMP li raccoglie, li **normalizza** (eventi diversi diventano segmenti coerenti) e li rende disponibili alle DSP.

## I tipi di targeting

- **Comportamentale**: in base alla storia di navigazione dell'utente ("ha visitato tre siti di automobili questa
  settimana" → *in mercato auto*).
- **Socio-demografico**: età, genere, area geografica.
- **Geografico**: paese, città, posizione del dispositivo mobile.
- **Contestuale**: in base al **contenuto della pagina**, non all'utente. Un annuncio di pneumatici invernali accanto a
  un articolo sulle catene da neve funziona senza sapere nulla di chi sta leggendo.
- **Retargeting**: si torna a mostrare un messaggio a chi ha già interagito con il brand (visitato il sito, lasciato il
  carrello).
- **Lookalike**: si cercano utenti *simili* ai migliori clienti.

## Cookie di terza parte

I **cookie di terza parte** permettono di riconoscere lo stesso utente su siti diversi: sono alla base del targeting
comportamentale e del *matching* degli identificativi fra DSP e SSP (*cookie syncing*).

- Safari li blocca dal 2017, Firefox dal 2019, Brave da sempre.
- Google aveva annunciato nel 2020 di volerli eliminare da Chrome, ma ad **aprile 2025** ha fatto marcia indietro:
  Chrome continua a supportarli, lasciando la scelta all'utente.

L'abbandono, anche parziale, dei cookie colpisce solo le campagne basate sul comportamento. Le iniziative
**contestuali** non ne sono toccate. Per questo cresce il valore dei **dati di prima parte** e del contesto.

## Privacy e consenso

In Europa il trattamento dei dati per la pubblicità personalizzata richiede una base giuridica secondo il **GDPR**,
tipicamente il consenso dell'utente. Le **CMP** (*Consent Management Platform*) raccolgono il consenso e lo trasmettono
lungo la filiera, nella bid request, come stringa standard (il *TCF* di IAB Europe). Senza consenso, la DSP deve
rinunciare ai dati personali e può contare solo sul contesto.

---

Indietro: [4. Modalità di acquisto](04-modalita-di-acquisto.md) · [Indice](../README.md) · Avanti: [6. KPI, viewability e trasparenza](06-kpi-viewability-trasparenza.md)
