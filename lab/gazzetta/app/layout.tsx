import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Gazzetta Locale · il quotidiano sportivo del laboratorio",
  description: "Sito di prova per il laboratorio di Programmatic Advertising: titoli da gazzetta.it, aste in tempo reale.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="it">
      <body>{children}</body>
    </html>
  );
}
