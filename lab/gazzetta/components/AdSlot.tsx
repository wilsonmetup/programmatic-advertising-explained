"use client";
// Uno spazio pubblicitario: chiede all'ad server dell'editore (via nginx su /ads) e mostra la creatività in un iframe isolato.

import { useEffect, useRef, useState } from "react";
import { useAds, useReady } from "./AdsContext";
import { useMeasurement } from "./useMeasurement";

type Seat = { seat: string; outcome: string; price?: number; campaign?: string; deal_id?: string; latency_ms: number };
type Auction = {
  exchange?: string;
  auction_type: number;
  tmax: number;
  floor: number;
  sold: boolean;
  clearing_price?: number;
  deal_id?: string;
  latency_ms: number;
  seats: Seat[];
};
type SSP = {
  ssp: string;
  esito: string;
  netto_cpm?: number;
  prezzo_cpm?: number;
  fee: number;
  dsp?: string;
  deal?: string;
  id_utente?: string;
  sincronizzato: boolean;
  latency_ms: number;
  asta?: Auction;
};
type Ad = {
  id: string;
  modalita: string;
  venduto: boolean;
  formato: string;
  floor_cpm: number;
  consenso: boolean;
  sezione?: string;
  ssp?: string;
  dsp?: string;
  campagna?: string;
  deal?: string;
  prezzo_cpm?: number;
  netto_cpm?: number;
  annuncio: string;
  totale_ms: number;
  ssps: SSP[];
};

const OUTCOME: Record<string, string> = {
  won: "vince",
  lost: "perde",
  below_floor: "sotto floor",
  no_bid: "non offre",
  no_fill: "invenduta",
  late: "in ritardo",
  error: "errore",
  not_asked: "non interpellata",
};
const eur = (v: number) => v.toLocaleString("it-IT", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const pct = (v: number) => `${Math.round(v * 100)}%`;

function InnerAuction({ a }: { a: Auction }) {
  const max = Math.max(1, ...a.seats.map((s) => s.price ?? 0));
  return (
    <div className="inner">
      <div className="inner-head">
        {a.exchange} · {a.auction_type === 1 ? "1°" : "2°"} prezzo · floor € {eur(a.floor)}
        {a.deal_id ? ` · deal ${a.deal_id}` : ""}
      </div>
      {a.seats.map((s) => (
        <div key={s.seat} className={`row ${s.outcome}`}>
          <span>{s.seat}</span>
          <span className="pbar">
            <i style={{ width: `${((s.price ?? 0) / max) * 100}%`, background: `var(--${s.seat}, #888)` }} />
          </span>
          <span className="num">{s.price ? `€ ${eur(s.price)}` : "—"}</span>
          <span className="num">{s.latency_ms.toFixed(1)} ms</span>
          <span>
            {OUTCOME[s.outcome] ?? s.outcome}
            {s.deal_id ? "·deal" : ""}
          </span>
        </div>
      ))}
    </div>
  );
}

export default function AdSlot({ slot, w, h, label }: { slot: string; w: number; h: number; label: string }) {
  const { reader, consent, section, mode, round, showAuctions } = useAds();
  const ready = useReady();
  const [ad, setAd] = useState<Ad | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!ready) return;
    const ctrl = new AbortController();
    setAd(null);
    setError("");
    const q = new URLSearchParams({
      site: "gazzetta.local", slot, user: reader, mode, section, consent: consent === "granted" ? "1" : "0",
    });
    fetch(`/ads/ad?${q}`, { signal: ctrl.signal, cache: "no-store" })
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(`HTTP ${r.status}`))))
      .then(setAd)
      .catch((e: Error) => e.name !== "AbortError" && setError(e.message));
    return () => ctrl.abort();
  }, [ready, slot, reader, consent, section, mode, round]);

  const maxNet = Math.max(1, ...(ad?.ssps ?? []).map((s) => s.netto_cpm ?? 0));
  const box = useRef<HTMLDivElement>(null);
  const { measured, rendered, clicked } = useMeasurement(ad?.venduto ? ad.id : null, box);
  const landing = ad?.venduto
    ? `/landing?${new URLSearchParams({ cmp: ad.campagna ?? "", tid: ad.id, dsp: ad.dsp ?? "" })}`
    : "";

  return (
    <figure className="slot" style={{ width: `min(100%, ${w}px)` }} aria-label={`Spazio pubblicitario ${label}`}>
      <div className="slot-box" style={{ height: h }} ref={box}>
        {ad ? (
          <>
            <iframe
              title={`Annuncio ${label}`}
              sandbox=""
              srcDoc={`<!doctype html><body style="margin:0;font-family:system-ui">${ad.annuncio}</body>`}
              width={w}
              height={h}
              style={{ border: 0, maxWidth: "100%" }}
              onLoad={rendered}
            />
            {landing && (
              <a className="ad-click" href={landing} target="_blank" rel="noopener" onClick={clicked} aria-label={`Apri l'annuncio ${label}`} />
            )}
          </>
        ) : (
          <span className="slot-wait">{error ? `asta non riuscita (${error})` : "asta in corso…"}</span>
        )}
      </div>
      <figcaption className="slot-cap">
        Pubblicità · {label} {ad ? `· ${ad.formato}` : ""}
      </figcaption>
      {showAuctions && ad && (
        <div className="auction" role="region" aria-label={`Dettaglio della decisione ${ad.id}`}>
          <div className="auction-head">
            {ad.id} · {ad.modalita === "waterfall" ? "waterfall" : "header bidding"} · floor € {eur(ad.floor_cpm)}
            <br />
            {ad.consenso ? "consenso dato" : "consenso negato: nessun id, solo contesto"} · pagina {ad.sezione || "prima pagina"}
          </div>
          {ad.ssps.map((s, i) => (
            <div key={s.ssp} className="ssp">
              <div className={`row ${s.esito}`}>
                <span>{ad.modalita === "waterfall" ? `${i + 1}. ` : ""}{s.ssp}</span>
                <span className="pbar">
                  <i style={{ width: `${((s.netto_cpm ?? 0) / maxNet) * 100}%`, background: `var(--${s.ssp}, #888)` }} />
                </span>
                <span className="num">{s.netto_cpm ? `€ ${eur(s.netto_cpm)}` : "—"}</span>
                <span className="num">{s.latency_ms.toFixed(1)} ms</span>
                <span>{OUTCOME[s.esito] ?? s.esito}</span>
              </div>
              {s.esito !== "not_asked" && (
                <div className="fee">
                  {s.id_utente
                    ? `id ${s.id_utente} · ${s.sincronizzato ? "sincronizzato con la DMP" : "cookie sync non riuscito"}`
                    : "nessun identificativo"}
                </div>
              )}
              {s.prezzo_cpm ? (
                <div className="fee">
                  lordo € {eur(s.prezzo_cpm)} − commissione {pct(s.fee)} = netto € {eur(s.netto_cpm ?? 0)}
                </div>
              ) : null}
              {s.asta && <InnerAuction a={s.asta} />}
            </div>
          ))}
          <div className="auction-foot">
            {ad.venduto ? (
              <>
                vince <b>{ad.ssp}</b> con {ad.dsp} · {ad.campagna}
                {ad.deal ? ` · deal ${ad.deal}` : ""} · all&apos;editore <b>€ {eur(ad.netto_cpm ?? 0)}</b> CPM
              </>
            ) : (
              <>invenduta: annuncio della casa</>
            )}{" "}
            · totale {ad.totale_ms.toFixed(1)} ms
          </div>
          {ad.venduto && (
            <div className="events">
              win ✓ · impression {measured.imp ? "✓ (fatturata)" : "…"} · viewable {measured.view ? "✓" : "—"} · clic{" "}
              {measured.click ? "✓" : "—"}
            </div>
          )}
        </div>
      )}
    </figure>
  );
}
