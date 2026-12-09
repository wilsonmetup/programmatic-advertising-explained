import notizie from "@/lib/notizie.json";
import AdSlot from "@/components/AdSlot";
import Controls, { Headline } from "@/components/Controls";
import MobileSlot from "@/components/MobileSlot";
import { AdsProvider } from "@/components/AdsContext";

export const dynamic = "force-dynamic";

type Notizia = { sezione: string; titolo: string; url: string };
const all = notizie as Notizia[];
const by = (s: string) => all.filter((n) => n.sezione === s);

export default function Home() {
  const today = new Date().toLocaleDateString("it-IT", {
    weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "Europe/Rome",
  });
  const calcio = by("Calcio");
  const altri = [...by("Motori").slice(0, 4), ...by("Tennis").slice(0, 3), ...by("Ciclismo").slice(0, 2)];
  const laterali = [...by("Basket").slice(0, 3), ...by("Volley").slice(0, 2), ...by("Altri sport").slice(0, 2)];

  return (
    <AdsProvider>
      <header className="mast">
        <h1>Gazzetta Locale</h1>
        <p>il quotidiano sportivo del laboratorio programmatic</p>
      </header>
      <Controls today={today} />
      <div className="lb">
        <AdSlot slot="top" w={728} h={90} label="leaderboard" />
      </div>
      <main className="grid">
        <section aria-label="Calcio">
          {calcio.slice(0, 1).map((n) => <Headline key={n.url} title={n.titolo} url={n.url} section={n.sezione} lead />)}
          {calcio.slice(1, 9).map((n) => <Headline key={n.url} title={n.titolo} url={n.url} section={n.sezione} />)}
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
        prova didattica e non è affiliato. Ogni clic su un titolo registra un interesse di prima parte nella DMP del
        laboratorio. Il pannello «Mostra le aste» rivela offerte che nella realtà l'editore non vede.
      </footer>
      <MobileSlot />
    </AdsProvider>
  );
}
