import type { Metadata } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: "WeekPilot",
  description: "Adaptive weekly planning MVP",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>
        <div className="mx-auto flex min-h-screen max-w-6xl flex-col px-6 py-8">
          <header className="mb-10 flex items-center justify-between border-b border-ink/10 pb-5">
            <Link href="/" className="text-3xl font-semibold tracking-tight">
              WeekPilot
            </Link>
            <nav className="flex gap-5 text-sm uppercase tracking-[0.2em] text-ink/70">
              <Link href="/">Dashboard</Link>
              <Link href="/tasks">Tasks</Link>
              <Link href="/plan">Plan</Link>
              <Link href="/preferences">Preferences</Link>
            </nav>
          </header>
          <main className="flex-1">{children}</main>
        </div>
      </body>
    </html>
  );
}
