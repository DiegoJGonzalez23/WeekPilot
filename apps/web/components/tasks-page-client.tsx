"use client";

import { useEffect, useState, useTransition } from "react";
import { createTask, listTasks } from "@/lib/api";
import {
  formatDateOnly,
  formatDateTime,
  fromDateAndOptionalTime,
} from "@/lib/format";
import { Task } from "@/lib/types";
import { SectionCard } from "@/components/section-card";

type TaskFormState = {
  title: string;
  description: string;
  category: Task["category"];
  dueDate: string;
  dueTime: string;
  useDueTime: boolean;
  useSpecificTimePreference: boolean;
  preferredStartTime: string;
  preferredEndTime: string;
  estimatedDurationMinutes: string;
  priority: string;
};

const initialFormState: TaskFormState = {
  title: "",
  description: "",
  category: "general",
  dueDate: "",
  dueTime: "",
  useDueTime: false,
  useSpecificTimePreference: false,
  preferredStartTime: "",
  preferredEndTime: "",
  estimatedDurationMinutes: "60",
  priority: "2",
};

export function TasksPageClient() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [form, setForm] = useState<TaskFormState>(initialFormState);
  const [error, setError] = useState<string | null>(null);
  const [isPending, startTransition] = useTransition();
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    let active = true;

    startTransition(async () => {
      try {
        const items = await listTasks();
        if (active) {
          setTasks(items);
          setError(null);
        }
      } catch (err) {
        if (active) {
          setError(err instanceof Error ? err.message : "Failed to load tasks");
        }
      } finally {
        if (active) {
          setIsLoading(false);
        }
      }
    });

    return () => {
      active = false;
    };
  }, []);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();

    startTransition(async () => {
      try {
        const created = await createTask({
          title: form.title,
          description: form.description || undefined,
          category: form.category,
          due_at: fromDateAndOptionalTime(form.dueDate, form.useDueTime ? form.dueTime : undefined),
          preferred_start_time:
            form.useSpecificTimePreference && form.preferredStartTime
              ? form.preferredStartTime
              : undefined,
          preferred_end_time:
            form.useSpecificTimePreference && form.preferredEndTime
              ? form.preferredEndTime
              : undefined,
          estimated_duration_minutes: Number(form.estimatedDurationMinutes),
          priority: Number(form.priority),
        });

        setTasks((current) => [created, ...current]);
        setForm(initialFormState);
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to create task");
      }
    });
  }

  return (
    <div className="grid gap-6 lg:grid-cols-[0.9fr_1.1fr]">
      <SectionCard
        title="Create Task"
        description="Tasks are stored immediately in Postgres through the Go API. Category defaults handle most scheduling unless you explicitly set a specific time."
      >
        <form className="space-y-4" onSubmit={handleSubmit}>
          <label className="block">
            <span className="mb-2 block text-sm font-medium">Title</span>
            <input
              value={form.title}
              onChange={(event) =>
                setForm((current) => ({ ...current, title: event.target.value }))
              }
              className="w-full rounded-2xl border border-ink/15 bg-paper px-4 py-3 outline-none"
              placeholder="Systems assignment"
              required
            />
          </label>
          <label className="block">
            <span className="mb-2 block text-sm font-medium">Description</span>
            <textarea
              value={form.description}
              onChange={(event) =>
                setForm((current) => ({
                  ...current,
                  description: event.target.value,
                }))
              }
              className="min-h-28 w-full rounded-2xl border border-ink/15 bg-paper px-4 py-3 outline-none"
              placeholder="Finish the scheduler section"
            />
          </label>
          <div className="grid gap-4 sm:grid-cols-2">
            <label className="block">
              <span className="mb-2 block text-sm font-medium">Category</span>
              <select
                value={form.category}
                onChange={(event) =>
                  setForm((current) => ({
                    ...current,
                    category: event.target.value as Task["category"],
                  }))
                }
                className="w-full rounded-2xl border border-ink/15 bg-paper px-4 py-3 outline-none"
              >
                <option value="general">General</option>
                <option value="deep_work">Deep work</option>
                <option value="workout">Workout</option>
                <option value="reading">Reading</option>
                <option value="admin">Admin</option>
                <option value="personal">Personal</option>
              </select>
            </label>
            <label className="block">
              <span className="mb-2 block text-sm font-medium">
                Duration (minutes)
              </span>
              <input
                type="number"
                min={15}
                step={15}
                value={form.estimatedDurationMinutes}
                onChange={(event) =>
                  setForm((current) => ({
                    ...current,
                    estimatedDurationMinutes: event.target.value,
                  }))
                }
                className="w-full rounded-2xl border border-ink/15 bg-paper px-4 py-3 outline-none"
                required
              />
            </label>
          </div>
          <div className="rounded-3xl border border-ink/10 bg-paper/70 p-4">
            <div className="mb-4 flex items-start justify-between gap-4">
              <div>
                <h3 className="text-sm font-semibold">Due date</h3>
                <p className="mt-1 text-sm leading-6 text-ink/65">
                  Pick the day this task should be finished. A time is optional.
                </p>
              </div>
              {form.dueDate ? (
                <span className="rounded-full border border-ink/10 px-3 py-1 text-xs uppercase tracking-[0.18em] text-ink/60">
                  {form.useDueTime && form.dueTime
                    ? formatDateTime(fromDateAndOptionalTime(form.dueDate, form.dueTime))
                    : formatDateOnly(fromDateAndOptionalTime(form.dueDate))}
                </span>
              ) : null}
            </div>
            <div className="grid gap-4 sm:grid-cols-[1fr_auto]">
              <label className="block">
                <span className="mb-2 block text-sm font-medium">Due day</span>
                <input
                  type="date"
                  value={form.dueDate}
                  onChange={(event) =>
                    setForm((current) => ({
                      ...current,
                      dueDate: event.target.value,
                    }))
                  }
                  className="w-full rounded-2xl border border-ink/15 bg-white px-4 py-3 outline-none"
                />
              </label>
              <label className="flex items-end">
                <span className="flex w-full items-center gap-3 rounded-2xl border border-ink/10 bg-white px-4 py-3 text-sm text-ink/75">
                  <input
                    type="checkbox"
                    checked={form.useDueTime}
                    onChange={(event) =>
                      setForm((current) => ({
                        ...current,
                        useDueTime: event.target.checked,
                        dueTime: event.target.checked ? current.dueTime : "",
                      }))
                    }
                    className="h-4 w-4 rounded border-ink/20"
                  />
                  Include due time
                </span>
              </label>
            </div>
            {form.useDueTime ? (
              <div className="mt-4">
                <label className="block sm:max-w-xs">
                  <span className="mb-2 block text-sm font-medium">Due time</span>
                  <input
                    type="time"
                    value={form.dueTime}
                    onChange={(event) =>
                      setForm((current) => ({
                        ...current,
                        dueTime: event.target.value,
                      }))
                    }
                    className="w-full rounded-2xl border border-ink/15 bg-white px-4 py-3 outline-none"
                  />
                </label>
              </div>
            ) : null}
          </div>
          <div className="rounded-3xl border border-ink/10 bg-paper/70 p-4">
            <label className="flex items-start gap-3">
              <input
                type="checkbox"
                checked={form.useSpecificTimePreference}
                onChange={(event) =>
                  setForm((current) => ({
                    ...current,
                    useSpecificTimePreference: event.target.checked,
                    preferredStartTime: event.target.checked
                      ? current.preferredStartTime
                      : "",
                    preferredEndTime: event.target.checked
                      ? current.preferredEndTime
                      : "",
                  }))
                }
                className="mt-1 h-4 w-4 rounded border-ink/20"
              />
              <span>
                <span className="block text-sm font-medium text-ink">
                  I want a specific time for this
                </span>
                <span className="mt-1 block text-sm leading-6 text-ink/65">
                  Turn this on only when the category default is not enough.
                </span>
              </span>
            </label>

            {form.useSpecificTimePreference ? (
              <div className="mt-4 grid gap-4 sm:grid-cols-2">
                <label className="block">
                  <span className="mb-2 block text-sm font-medium">
                    Preferred start
                  </span>
                  <input
                    type="time"
                    value={form.preferredStartTime}
                    onChange={(event) =>
                      setForm((current) => ({
                        ...current,
                        preferredStartTime: event.target.value,
                      }))
                    }
                    className="w-full rounded-2xl border border-ink/15 bg-white px-4 py-3 outline-none"
                  />
                </label>
                <label className="block">
                  <span className="mb-2 block text-sm font-medium">
                    Preferred end
                  </span>
                  <input
                    type="time"
                    value={form.preferredEndTime}
                    onChange={(event) =>
                      setForm((current) => ({
                        ...current,
                        preferredEndTime: event.target.value,
                      }))
                    }
                    className="w-full rounded-2xl border border-ink/15 bg-white px-4 py-3 outline-none"
                  />
                </label>
              </div>
            ) : null}
          </div>
          <label className="block">
            <span className="mb-2 block text-sm font-medium">Priority</span>
            <select
              value={form.priority}
              onChange={(event) =>
                setForm((current) => ({ ...current, priority: event.target.value }))
              }
              className="w-full rounded-2xl border border-ink/15 bg-paper px-4 py-3 outline-none"
            >
              <option value="1">1 · High</option>
              <option value="2">2 · Medium</option>
              <option value="3">3 · Low</option>
            </select>
          </label>
          {error ? <p className="text-sm text-red-700">{error}</p> : null}
          <button
            type="submit"
            disabled={isPending}
            className="rounded-full bg-ink px-5 py-3 text-sm font-medium text-paper disabled:opacity-60"
          >
            {isPending ? "Saving..." : "Save task"}
          </button>
        </form>
      </SectionCard>

      <SectionCard
        title="Task List"
        description="These are the current stored tasks for the seeded MVP user."
      >
        <div className="space-y-3">
          {isLoading ? (
            <div className="rounded-2xl border border-dashed border-ink/15 px-4 py-4 text-sm text-ink/60">
              Loading tasks...
            </div>
          ) : null}

          {!isLoading && tasks.length === 0 ? (
            <div className="rounded-2xl border border-dashed border-ink/15 px-4 py-4 text-sm text-ink/60">
              No tasks yet. Add one to start building the week.
            </div>
          ) : null}

          {tasks.map((task) => (
            <article
              key={task.id}
              className="rounded-2xl border border-ink/10 bg-paper/80 px-4 py-4"
            >
              <div className="flex items-start justify-between gap-4">
                <div>
                  <h3 className="text-base font-semibold">{task.title}</h3>
                  {task.description ? (
                    <p className="mt-1 text-sm leading-6 text-ink/70">
                      {task.description}
                    </p>
                  ) : null}
                </div>
                <span className="rounded-full border border-ink/10 px-3 py-1 text-xs uppercase tracking-[0.2em] text-ink/60">
                  {task.status.replace("_", " ")}
                </span>
              </div>
              <div className="mt-4 flex flex-wrap gap-3 text-sm text-ink/65">
                <span className="capitalize">
                  {task.category.replace("_", " ")}
                </span>
                <span>{formatDateTime(task.due_at)}</span>
                <span>{task.estimated_duration_minutes} min</span>
                <span>Priority {task.priority}</span>
                {task.preferred_start_time ? (
                  <span>After {task.preferred_start_time}</span>
                ) : null}
                {task.preferred_end_time ? (
                  <span>Before {task.preferred_end_time}</span>
                ) : null}
              </div>
            </article>
          ))}
        </div>
      </SectionCard>
    </div>
  );
}
