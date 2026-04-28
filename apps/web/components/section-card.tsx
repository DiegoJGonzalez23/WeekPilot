import { ReactNode } from "react";

type SectionCardProps = {
  title: string;
  description?: string;
  children: ReactNode;
};

export function SectionCard({
  title,
  description,
  children,
}: SectionCardProps) {
  return (
    <section className="rounded-3xl border border-ink/10 bg-white/70 p-6 shadow-[0_20px_60px_rgba(24,35,15,0.08)] backdrop-blur">
      <div className="mb-5">
        <h2 className="text-2xl font-semibold">{title}</h2>
        {description ? (
          <p className="mt-2 max-w-2xl text-sm leading-6 text-ink/70">
            {description}
          </p>
        ) : null}
      </div>
      {children}
    </section>
  );
}

