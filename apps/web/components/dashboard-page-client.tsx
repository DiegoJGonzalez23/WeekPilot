"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { getCurrentPlan, listTasks } from "@/lib/api";
import { formatTimeRange } from "@/lib/format";
import { Plan, Task } from "@/lib/types";
import { SectionCard } from "@/components/section-card";

export function DashboardPageClient() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [plan, setPlan] = useState<Plan | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;

    void (async () => {
      try {
        const [taskItems, currentPlan] = await Promise.all([
          listTasks(),
          getCurrentPlan().catch((err) => {
            const message =
              err instanceof Error ? err.message.toLowerCase() : "";
            if (message.includes("not found")) {
              return null;
            }
            throw err;
          }),
        ]);

        if (!active) {
          return;
        }

        setTasks(taskItems);
        setPlan(currentPlan);
        setError(null);
      } catch (err) {
        if (!active) {
          return;
        }

        setError(
          err instanceof Error ? err.message : "Failed to load dashboard data",
        );
      }
    })();

    return () => {
      active = false;
    };
  }, []);

  const nextBlock = useMemo(() => {
    const now = Date.now();
    return (
      plan?.blocks
        .filter((block) => new Date(block.end_at).getTime() >= now)
        .sort(
          (left, right) =>
            new Date(left.start_at).getTime() - new Date(right.start_at).getTime(),
        )[0] ?? null
    );
  }, [plan]);

  const openTasks = tasks.filter((task) => task.status === "open").length;

  return (
    <div className="space-y-6">
      <section className="rounded-[2rem] border border-ink/10 bg-ink px-8 py-10 text-paper shadow-[0_25px_80px_rgba(24,35,15,0.18)]">
        <div className="max-w-3xl">
          <p className="text-sm uppercase tracking-[0.25em] text-paper/60">
            Weekly planning
          </p>
          <h1 className="mt-4 max-w-2xl text-5xl font-semibold leading-tight">
            Keep it simple. Add work, generate the week, follow the plan.
          </h1>
          <p className="mt-5 text-base leading-7 text-paper/75">
            {plan
              ? `${openTasks} open tasks · current plan version ${plan.version_number}`
              : `${openTasks} open tasks · no active week plan yet`}
          </p>
          <div className="mt-8 flex flex-wrap gap-4">
            <Link
              href="/tasks"
              className="rounded-full bg-paper px-5 py-3 text-sm font-medium text-ink"
            >
              Add tasks
            </Link>
            <Link
              href="/plan"
              className="rounded-full border border-paper/30 px-5 py-3 text-sm font-medium text-paper"
            >
              Open plan
            </Link>
            <Link
              href="/preferences"
              className="rounded-full border border-paper/30 px-5 py-3 text-sm font-medium text-paper"
            >
              Preferences
            </Link>
          </div>
          {error ? (
            <p className="mt-6 text-sm text-red-200">{error}</p>
          ) : null}
        </div>
      </section>

      <SectionCard
        title="Next Block"
        description="The next scheduled block in the active plan."
      >
        {nextBlock ? (
          <div className="rounded-3xl border border-ink/10 bg-paper/80 p-5">
            <div className="flex items-start justify-between gap-4">
              <div>
                <h3 className="text-xl font-semibold">{nextBlock.title}</h3>
                <p className="mt-2 text-sm uppercase tracking-[0.2em] text-ink/55">
                  {nextBlock.category}
                </p>
              </div>
              <span className="rounded-full border border-ink/10 px-3 py-1 text-xs uppercase tracking-[0.18em] text-ink/60">
                {nextBlock.completion_status}
              </span>
            </div>
            <p className="mt-4 text-sm text-ink/70">
              {formatTimeRange(nextBlock.start_at, nextBlock.end_at)}
            </p>
            {nextBlock.rationale_text ? (
              <p className="mt-2 text-sm leading-6 text-ink/60">
                {nextBlock.rationale_text}
              </p>
            ) : null}
          </div>
        ) : (
          <p className="text-sm leading-6 text-ink/70">
            No upcoming block yet. Add work and generate the week.
          </p>
        )}
      </SectionCard>
    </div>
  );
}
