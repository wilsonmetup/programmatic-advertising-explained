"use client";
// Pixel dell'inserzionista: visita all'apertura della landing, conversione all'acquisto; li conta il Trading Desk, non l'editore.

import { useEffect, useRef, useState } from "react";

const pixel = (body: object) =>
  fetch("/pixel", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body), keepalive: true });

export default function LandingActions({ campaign, tid, value }: { campaign: string; tid: string; value: number }) {
  const [bought, setBought] = useState(false);
  const visited = useRef(false);

  useEffect(() => {
    if (visited.current) return;
    visited.current = true;
    pixel({ campaign_id: campaign, tid, event: "visit" }).catch(() => {});
  }, [campaign, tid]);

  return bought ? (
    <p className="landing-done">Ordine registrato: una conversione da {value} € per {campaign}.</p>
  ) : (
    <button
      type="button"
      className="sw"
      onClick={() => {
        pixel({ campaign_id: campaign, tid, event: "purchase", value }).catch(() => {});
        setBought(true);
      }}
    >
      Acquista ({value} €)
    </button>
  );
}
