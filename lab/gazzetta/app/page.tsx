import notizie from "@/lib/notizie.json";
import AdSlot from "@/components/AdSlot";
import Controls, { Headline } from "@/components/Controls";
import ConsentBanner from "@/components/ConsentBanner";
import MobileSlot from "@/components/MobileSlot";
import { AdsProvider } from "@/components/AdsContext";

export const dynamic = "force-dynamic";

type Notizia = { sezione: string; titolo: string; url: string };
const all = notizie as Notizia[];
const by = (s: string) => all.filter((n) => n.sezione === s);
const SECTIONS = ["Calcio", "Motori", "Tennis", "Ciclismo", "Basket", "Volley"];

export default async function Home({ searchParams }: { searchParams: Promise<{ [k: string]: string | string[] | undefined }> }) {
  const raw = (await searchParams).sezione;
  const current = SECTIONS.find((s) => s.toLowerCase() === raw) ?? "";
  const today = new Date().toLocaleDateString("it-IT", {
    weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "Europe/Rome",
  });
  const main = current ? by(current) : by("Calcio");
  const altri = current
    ? SECTIONS.filter((s) => s !== current).flatMap((s) => by(s).slice(0, 2))
    : [...by("Motori").slice(0, 4), ...by("Tennis").slice(0, 3), ...by("Ciclismo").slice(0, 2)];
  const laterali = [...by("Basket").slice(0, 3), ...by("Volley").slice(0, 2), ...by("Altri sport").slice(0, 2)];

  return (
    <AdsProvider section={current.toLowerCase()}>
      <header className="mast">
        <h1>Gazzetta Locale</h1>
        <p>il quotidiano sportivo del laboratorio programmatic</p>
        <nav className="sections" aria-label="Sezioni">
          <a href="/" aria-current={current === "" ? "page" : undefined}>Prima pagina</a>
          {SECTIONS.map((s) => (
            <a key={s} href={`/?sezione=${s.toLowerCase()}`} aria-current={current === s ? "page" : undefined}>
              {s}
            </a>
          ))}
        </nav>
      </header>
      <Controls today={today} />
      <div className="lb">
        <AdSlot slot="top" w={728} h={90} label="leaderboard" />
      </div>
      <main className="grid">
        <section aria-label={current || "Calcio"}>
          {main.slice(0, 1).map((n) => <Headline key={n.url} title={n.titolo} url={n.url} section={n.sezione} lead />)}
          {main.slice(1, 9).map((n) => <Headline key={n.url} title={n.titolo} url={n.url} section={n.sezione} />)}
        </section>
        <section aria-label="Altri sport">
          {altri.map((n) => <Headline key={n.url} title={n.titolo} url={n.url} section={n.sezione} />)}
        </section>
        <aside aria-label="Colonna laterale">
          <AdSlot slot="box" w={300} h={250} label="box laterale" />
          {laterali.map((n) => <Headline key={n.url} title={n.titolo} url={n.url} section={n.sezione} />)}
          <AdSlot slot="box2" w={300} h={250} label="secondo box" />
        </aside>
      </main>
      <footer className="foot">
        Titoli da <a href="https://www.gazzetta.it/">gazzetta.it</a>, con link agli articoli originali; questo sito è una
        prova didattica e non è affiliato. Con il consenso, ogni clic su un titolo registra un interesse di prima parte
        nella DMP del laboratorio; senza consenso gli annunci usano solo la sezione della pagina. Il pannello «Mostra le
        aste» rivela offerte che nella realtà l&apos;editore non vede.
      </footer>
      <MobileSlot />
      <ConsentBanner />
    </AdsProvider>
  );
}
