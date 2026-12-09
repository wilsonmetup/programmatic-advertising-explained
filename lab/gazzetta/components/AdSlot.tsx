"use client";
// Uno spazio pubblicitario: chiede l'asta alla SSP (via nginx su /ads) e mostra la creatività in un iframe isolato.

import { useEffect, useState } from "react";
import { useAds, useReady } from "./AdsContext";

type Seat = { seat: string; outcome: string; price?: number; campaign?: string; latency_ms: number };
type Ad = {
  id: string;
  venduto: boolean;
  formato: string;
  floor_cpm: number;
  dsp?: string;
  campagna?: string;
  prezzo_cpm?: number;
  annuncio: string;
  asta_ms: number;
  totale_ms: number;
  asta?: { auction_type: number; tmax: number; floor: number; sold: boolean; clearing_price?: number; latency_ms: number; seats: Seat[] };
};

const OUTCOME: Record<string, string> = {
  won: "vince",
  lost: "perde",
  below_floor: "sotto floor",
  no_bid: "non offre",
  late: "in ritardo",
  error: "errore",
};
const eur = (v: number) => v.toLocaleString("it-IT", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export default function AdSlot({ slot, w, h, label }: { slot: string; w: number; h: number; label: string }) {
  const { reader, round, showAuctions } = useAds();
  const ready = useReady();
  const [ad, setAd] = useState<Ad | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!ready) return;
    const ctrl = new AbortController();
    setAd(null);
    setError("");
    const q = new URLSearchParams({ site: "gazzetta.local", slot, user: reader });
    fetch(`/ads/ad?${q}`, { signal: ctrl.signal, cache: "no-store" })
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error(`HTTP ${r.status}`))))
      .then(setAd)
      .catch((e: Error) => e.name !== "AbortError" && setError(e.message));
    return () => ctrl.abort();
  }, [ready, slot, reader, round]);

  const maxPrice = Math.max(1, ...(ad?.asta?.seats ?? []).map((s) => s.price ?? 0));

  return (
    <figure className="slot" style={{ width: `min(100%, ${w}px)` }} aria-label={`Spazio pubblicitario ${label}`}>
      <div className="slot-box" style={{ height: h }}>
        {ad ? (
          <iframe
            title={`Annuncio ${label}`}
            sandbox=""
            srcDoc={`<!doctype html><body style="margin:0;font-family:system-ui">${ad.annuncio}</body>`}
            width={w}
            height={h}
            style={{ border: 0, maxWidth: "100%" }}
          />
        ) : (
          <span className="slot-wait">{error ? `asta non riuscita (${error})` : "asta in corso…"}</span>
        )}
      </div>
      <figcaption className="slot-cap">
        Pubblicità · {label} {ad ? `· ${ad.formato}` : ""}
      </figcaption>
      {showAuctions && ad?.asta && (
        <div className="auction" role="region" aria-label={`Dettaglio dell'asta ${ad.id}`}>
          <div className="auction-head">
            {ad.id} · floor € {eur(ad.asta.floor)} · tmax {ad.asta.tmax} ms · {ad.asta.auction_type === 1 ? "1°" : "2°"} prezzo
          </div>
          {ad.asta.seats.map((s) => (
            <div key={s.seat} className={`row ${s.outcome}`}>
              <span>{s.seat}</span>
              <span className="pbar">
                <i style={{ width: `${((s.price ?? 0) / maxPrice) * 100}%`, background: `var(--${s.seat}, #888)` }} />
              </span>
              <span className="num">{s.price ? `€ ${eur(s.price)}` : "—"}</span>
              <span className="num">{s.latency_ms.toFixed(1)} ms</span>
              <span>{OUTCOME[s.outcome] ?? s.outcome}</span>
            </div>
          ))}
          <div className="auction-foot">
            {ad.venduto
              ? <>vince <b>{ad.dsp}</b> · {ad.campagna} · paga <b>€ {eur(ad.prezzo_cpm ?? 0)}</b> CPM</>
              : <>invenduta: annuncio della casa</>}
            {" "}· asta {ad.asta.latency_ms.toFixed(1)} ms · totale {ad.totale_ms.toFixed(1)} ms
          </div>
        </div>
      )}
    </figure>
  );
}
