"use client";

import { useEffect, useMemo, useState, useTransition } from "react";
import {
  completePlanBlock,
  generateWeekPlan,
  getCurrentPlan,
  missPlanBlock,
} from "@/lib/api";
import {
  formatDateTime,
  formatShortDate,
  formatTimeRange,
  getLocalTimeZone,
} from "@/lib/format";
import { Plan, PlanBlock } from "@/lib/types";
import { SectionCard } from "@/components/section-card";

const weekdayLabels = [
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
  "Sunday",
] as const;

type WeekDayColumn = {
  key: string;
  label: string;
  dateLabel: string;
  isToday: boolean;
  blocks: PlanBlock[];
};

export function PlanPageClient() {
  const [plan, setPlan] = useState<Plan | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isPending, startTransition] = useTransition();
  const timeZone = getLocalTimeZone();

  useEffect(() => {
    void loadCurrentPlan();
  }, []);

  async function loadCurrentPlan() {
    setIsLoading(true);

    try {
      const currentPlan = await getCurrentPlan();
      setPlan(currentPlan);
      setError(null);
    } catch (err) {
      const message = err instanceof Error ? err.message : "Failed to load plan";
      if (message.toLowerCase().includes("not found")) {
        setPlan(null);
        setError(null);
      } else {
        setError(message);
      }
    } finally {
      setIsLoading(false);
    }
  }

  function handleGenerate() {
    startTransition(async () => {
      try {
        const generated = await generateWeekPlan({ generation_reason: "manual" });
        setPlan(generated);
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to generate plan");
      }
    });
  }

  function handleUpdateBlock(blockId: string, action: "complete" | "miss") {
    startTransition(async () => {
      try {
        const updatedBlock =
          action === "complete"
            ? await completePlanBlock(blockId)
            : await missPlanBlock(blockId);

        setPlan((current) =>
          current
            ? {
                ...current,
                blocks: current.blocks.map((block) =>
                  block.id === blockId ? { ...block, ...updatedBlock } : block,
                ),
              }
            : current,
        );
        setError(null);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Failed to update plan block",
        );
      }
    });
  }

  const weekColumns = useMemo<WeekDayColumn[]>(() => {
    const days = buildWeekDays(plan?.week_start_date);
    const byDay = new Map<string, PlanBlock[]>(
      days.map((day) => [day.key, [] as PlanBlock[]]),
    );

    for (const block of plan?.blocks ?? []) {
      const key = toLocalDayKey(block.start_at);
      const current = byDay.get(key) ?? [];
      current.push(block);
      current.sort(
        (left, right) =>
          new Date(left.start_at).getTime() - new Date(right.start_at).getTime(),
      );
      byDay.set(key, current);
    }

    return days.map((day) => ({
      ...day,
      blocks: byDay.get(day.key) ?? [],
    }));
  }, [plan]);

  const todayColumn = weekColumns.find((day) => day.isToday) ?? null;
  const completedCount =
    plan?.blocks.filter((block) => block.completion_status === "completed")
      .length ?? 0;
  const missedCount =
    plan?.blocks.filter((block) => block.completion_status === "missed").length ??
    0;
  const scheduledCount =
    plan?.blocks.filter((block) => block.completion_status === "scheduled")
      .length ?? 0;

  return (
    <div className="space-y-6">
      <SectionCard
        title="Current Plan"
        description="The week is grouped in your local timezone and shown as one horizontal calendar."
      >
        <div className="flex flex-wrap items-center gap-4">
          <button
            onClick={handleGenerate}
            disabled={isPending}
            className="rounded-full bg-ember px-5 py-3 text-sm font-medium text-white disabled:opacity-60"
          >
            {isPending ? "Working..." : plan ? "Rebuild week" : "Generate week"}
          </button>
          <button
            onClick={() => void loadCurrentPlan()}
            disabled={isPending}
            className="rounded-full border border-ink/15 px-5 py-3 text-sm font-medium text-ink/70 disabled:opacity-60"
          >
            Refresh plan
          </button>
          {plan ? (
            <div className="text-sm text-ink/65">
              Week of {plan.week_start_date} · Version {plan.version_number}
            </div>
          ) : null}
          <div className="text-sm text-ink/50">{timeZone}</div>
        </div>
        {error ? <p className="mt-4 text-sm text-red-700">{error}</p> : null}
      </SectionCard>

      {isLoading ? (
        <SectionCard title="Loading plan">
          <p className="text-sm text-ink/60">Fetching the current week...</p>
        </SectionCard>
      ) : null}

      {!isLoading && !plan ? (
        <SectionCard title="No plan yet">
          <p className="text-sm leading-6 text-ink/65">
            Generate the week after adding tasks. The saved plan will persist
            across refreshes.
          </p>
        </SectionCard>
      ) : null}

      {plan ? (
        <>
          <SectionCard
            title="Weekly Calendar"
            description="Scroll across the full week. Today stays highlighted."
          >
            <div className="-mx-1 overflow-x-auto pb-2">
              <div className="flex min-w-max gap-4 px-1">
                {weekColumns.map((day) => (
                  <section
                    key={day.key}
                    className={`min-h-[24rem] w-[19rem] rounded-3xl border p-4 shadow-[0_20px_50px_rgba(24,35,15,0.05)] ${
                      day.isToday
                        ? "border-ember/45 bg-amber-50/90"
                        : "border-ink/10 bg-white/70"
                    }`}
                  >
                    <div className="mb-4 flex items-start justify-between gap-3">
                      <div>
                        <h2 className="text-lg font-semibold">{day.label}</h2>
                        <p className="text-sm text-ink/55">{day.dateLabel}</p>
                      </div>
                      <span className="rounded-full border border-ink/10 px-2 py-1 text-[10px] uppercase tracking-[0.18em] text-ink/60">
                        {day.blocks.length} blocks
                      </span>
                    </div>

                    <div className="space-y-3">
                      {day.blocks.length === 0 ? (
                        <div className="rounded-2xl border border-dashed border-ink/15 bg-paper/70 px-3 py-5 text-sm text-ink/55">
                          Nothing scheduled
                        </div>
                      ) : null}

                      {day.blocks.map((block) =>
                        renderBlockCard(block, isPending, handleUpdateBlock),
                      )}
                    </div>
                  </section>
                ))}
              </div>
            </div>
          </SectionCard>

          <div className="grid gap-4 lg:grid-cols-[0.9fr_1.1fr]">
            <SectionCard
              title="Today"
              description="This is the current day’s working checklist."
            >
              <div className="mb-4 flex flex-wrap gap-3 text-sm text-ink/65">
                <span>{scheduledCount} scheduled</span>
                <span>{completedCount} completed</span>
                <span>{missedCount} missed</span>
              </div>
              <div className="space-y-3">
                {todayColumn?.blocks.length ? (
                  todayColumn.blocks.map((block) =>
                    renderBlockCard(block, isPending, handleUpdateBlock),
                  )
                ) : (
                  <div className="rounded-2xl border border-dashed border-ink/15 bg-paper/70 px-3 py-5 text-sm text-ink/55">
                    Nothing scheduled today.
                  </div>
                )}
              </div>
            </SectionCard>

            <SectionCard
              title="Plan State"
              description="The minimal context you need around the current saved week."
            >
              <div className="grid gap-3 sm:grid-cols-3">
                <MetricCard label="Scheduled" value={scheduledCount} />
                <MetricCard label="Completed" value={completedCount} />
                <MetricCard label="Missed" value={missedCount} />
              </div>

              {plan.unscheduled_tasks.length > 0 ? (
                <div className="mt-4 rounded-2xl border border-amber-200 bg-amber-50 p-4">
                  <p className="text-xs uppercase tracking-[0.18em] text-amber-800">
                    Unscheduled Tasks
                  </p>
                  <div className="mt-3 space-y-2">
                    {plan.unscheduled_tasks.map((task) => (
                      <div
                        key={task.id}
                        className="rounded-2xl border border-amber-200 bg-white/80 px-3 py-3"
                      >
                        <p className="text-sm font-medium text-ink">{task.title}</p>
                        <p className="mt-1 text-sm text-ink/65">
                          {task.category} · {task.estimated_duration_minutes} min
                        </p>
                        <p className="mt-1 text-sm text-ink/55">
                          {task.due_at
                            ? `Due ${formatDateTime(task.due_at)}`
                            : "No due date"}
                        </p>
                      </div>
                    ))}
                  </div>
                </div>
              ) : null}

              {plan.change_summary ? (
                <div className="mt-4 rounded-2xl border border-ink/10 bg-paper/80 p-4">
                  <p className="text-xs uppercase tracking-[0.18em] text-ink/55">
                    Latest Replan Change
                  </p>
                  <div className="mt-3 grid gap-3 sm:grid-cols-2">
                    <p className="text-sm text-ink/70">
                      {plan.change_summary.added_blocks} added
                    </p>
                    <p className="text-sm text-ink/70">
                      {plan.change_summary.moved_blocks} moved
                    </p>
                    <p className="text-sm text-ink/70">
                      {plan.change_summary.unchanged_blocks} unchanged
                    </p>
                    <p className="text-sm text-ink/70">
                      {plan.change_summary.removed_blocks} removed
                    </p>
                  </div>
                </div>
              ) : null}
            </SectionCard>
          </div>
        </>
      ) : null}
    </div>
  );
}

function MetricCard({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-2xl border border-ink/10 bg-paper/80 p-4">
      <p className="text-xs uppercase tracking-[0.18em] text-ink/55">{label}</p>
      <p className="mt-2 text-3xl font-semibold">{value}</p>
    </div>
  );
}

function renderBlockCard(
  block: PlanBlock,
  isPending: boolean,
  handleUpdateBlock: (blockId: string, action: "complete" | "miss") => void,
) {
  return (
    <article
      key={block.id}
      className="rounded-2xl border border-ink/10 bg-paper/90 p-3"
    >
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="text-sm font-semibold">{block.title}</h3>
          <div className="mt-1 flex flex-wrap gap-2 text-[10px] uppercase tracking-[0.18em] text-ink/55">
            <span>{block.category}</span>
            <span>{block.source}</span>
          </div>
        </div>
        <span className="rounded-full border border-ink/10 px-2 py-1 text-[10px] uppercase tracking-[0.18em] text-ink/60">
          {block.completion_status}
        </span>
      </div>

      <p className="mt-3 text-sm text-ink/70">
        {formatTimeRange(block.start_at, block.end_at)}
      </p>

      {block.rationale_text ? (
        <p className="mt-2 text-xs leading-5 text-ink/55">
          {block.rationale_text}
        </p>
      ) : null}

      <div className="mt-4 flex gap-2">
        <button
          onClick={() => handleUpdateBlock(block.id, "complete")}
          disabled={isPending || block.completion_status === "completed"}
          className="rounded-full bg-ink px-3 py-2 text-xs font-medium text-paper disabled:opacity-50"
        >
          Complete
        </button>
        <button
          onClick={() => handleUpdateBlock(block.id, "miss")}
          disabled={isPending || block.completion_status === "missed"}
          className="rounded-full border border-ink/15 px-3 py-2 text-xs font-medium text-ink/75 disabled:opacity-50"
        >
          Miss
        </button>
      </div>
    </article>
  );
}

function buildWeekDays(weekStartDate?: string) {
  const start = weekStartDate ? parseDateOnly(weekStartDate) : startOfLocalWeek();
  const todayKey = toLocalDayKey(new Date());

  return weekdayLabels.map((label, index) => {
    const date = new Date(start);
    date.setDate(start.getDate() + index);
    const key = toLocalDayKey(date);
    return {
      key,
      label,
      dateLabel: formatShortDate(date.toISOString()),
      isToday: key === todayKey,
    };
  });
}

function startOfLocalWeek() {
  const today = new Date();
  const weekday = today.getDay();
  const diff = weekday === 0 ? -6 : 1 - weekday;
  const monday = new Date(today);
  monday.setDate(today.getDate() + diff);
  monday.setHours(0, 0, 0, 0);
  return monday;
}

function parseDateOnly(value: string) {
  const [year, month, day] = value.split("-").map(Number);
  return new Date(year, month - 1, day, 0, 0, 0, 0);
}

function toLocalDayKey(value: string | Date) {
  const date = typeof value === "string" ? new Date(value) : value;
  const year = date.getFullYear();
  const month = `${date.getMonth() + 1}`.padStart(2, "0");
  const day = `${date.getDate()}`.padStart(2, "0");
  return `${year}-${month}-${day}`;
}
