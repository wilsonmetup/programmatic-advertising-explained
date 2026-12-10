import LandingActions from "@/components/LandingActions";

// Landing dell'inserzionista dopo il clic: nella realtà sta sul suo dominio; qui serve a chiudere il funnel clic → conversione.

export const dynamic = "force-dynamic";

type Campaign = { id: string; advertiser: string; creative: string; color?: string; valore_ordine?: number };

async function campaign(id: string): Promise<Campaign | null> {
  try {
    const r = await fetch(`${process.env.TRADING_DESK_URL ?? "http://trading-desk:8086"}/campaigns`, { cache: "no-store" });
    const all = (await r.json()) as Campaign[];
    return all.find((c) => c.id === id) ?? null;
  } catch {
    return null;
  }
}

export default async function Landing({ searchParams }: { searchParams: Promise<{ [k: string]: string | string[] | undefined }> }) {
  const p = await searchParams;
  const id = typeof p.cmp === "string" ? p.cmp : "";
  const tid = typeof p.tid === "string" ? p.tid : "";
  const c = await campaign(id);
  if (!c) {
    return <main className="landing"><h1>Campagna non trovata</h1></main>;
  }
  return (
    <main className="landing" style={{ borderTopColor: c.color ?? "#1f2a44" }}>
      <p className="landing-kicker">sito dell&apos;inserzionista · {c.advertiser}</p>
      <h1>{c.creative}</h1>
      <p>
        Sei arrivato qui da un annuncio su Gazzetta Locale (opportunità <code>{tid}</code>, campagna <code>{c.id}</code>).
        Il pixel dell&apos;inserzionista ha appena registrato la visita; l&apos;acquisto registra una conversione da{" "}
        {c.valore_ordine ?? 60} €.
      </p>
      <LandingActions campaign={c.id} tid={tid} value={c.valore_ordine ?? 60} />
    </main>
  );
}
