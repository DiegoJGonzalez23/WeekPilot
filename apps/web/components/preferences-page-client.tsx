"use client";

import { useEffect, useState, useTransition } from "react";
import {
  getPreferences,
  parseQuickPreferencesInput,
  updatePreferences,
} from "@/lib/api";
import {
  CategoryPreferences,
  Preferences,
  TimeWindow,
  WeeklyAvailability,
  WeeklyTarget,
} from "@/lib/types";
import { SectionCard } from "@/components/section-card";

type TimeWindowForm = {
  start: string;
  end: string;
};

type PreferencesForm = {
  wakeTime: string;
  sleepTime: string;
  deepWorkStartTime: string;
  deepWorkEndTime: string;
  bufferMinutes: string;
  defaultTaskDurationMinutes: string;
  categoryWindows: CategoryPreferences;
  weeklyAvailability: WeeklyAvailability;
  weeklyTargets: WeeklyTarget[];
};

const emptyWindow: TimeWindowForm = { start: "", end: "" };

const emptyAvailability: WeeklyAvailability = {
  monday: [{ ...emptyWindow }],
  tuesday: [{ ...emptyWindow }],
  wednesday: [{ ...emptyWindow }],
  thursday: [{ ...emptyWindow }],
  friday: [{ ...emptyWindow }],
  saturday: [{ ...emptyWindow }],
  sunday: [{ ...emptyWindow }],
};

const initialForm: PreferencesForm = {
  wakeTime: "08:00",
  sleepTime: "00:00",
  deepWorkStartTime: "09:00",
  deepWorkEndTime: "12:00",
  bufferMinutes: "15",
  defaultTaskDurationMinutes: "60",
  categoryWindows: {
    general: { ...emptyWindow },
    deep_work: { ...emptyWindow },
    workout: { ...emptyWindow },
    reading: { ...emptyWindow },
    admin: { ...emptyWindow },
    personal: { ...emptyWindow },
  },
  weeklyAvailability: emptyAvailability,
  weeklyTargets: [],
};

const categorySections: Array<{
  key: keyof CategoryPreferences;
  label: string;
  description: string;
}> = [
  {
    key: "general",
    label: "General",
    description: "Fallback window when a task has no stronger category pattern.",
  },
  {
    key: "deep_work",
    label: "Deep Work",
    description: "Focused work blocks like studying, coding, or writing.",
  },
  {
    key: "workout",
    label: "Workout",
    description: "Fitness, gym, and exercise tasks.",
  },
  {
    key: "reading",
    label: "Reading",
    description: "Reading or low-intensity learning blocks.",
  },
  {
    key: "admin",
    label: "Admin",
    description: "Email, paperwork, errands, and low-focus operations work.",
  },
  {
    key: "personal",
    label: "Personal",
    description: "Personal routines, life maintenance, and flexible time.",
  },
];

const weekdaySections: Array<{
  key: keyof WeeklyAvailability;
  label: string;
}> = [
  { key: "monday", label: "Monday" },
  { key: "tuesday", label: "Tuesday" },
  { key: "wednesday", label: "Wednesday" },
  { key: "thursday", label: "Thursday" },
  { key: "friday", label: "Friday" },
  { key: "saturday", label: "Saturday" },
  { key: "sunday", label: "Sunday" },
];

const targetCategoryOptions: WeeklyTarget["category"][] = [
  "workout",
  "reading",
  "deep_work",
  "admin",
  "personal",
  "general",
];

export function PreferencesPageClient() {
  const [form, setForm] = useState<PreferencesForm>(initialForm);
  const [quickInput, setQuickInput] = useState("");
  const [quickChanges, setQuickChanges] = useState<string[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isPending, startTransition] = useTransition();

  useEffect(() => {
    let active = true;

    void (async () => {
      try {
        const preferences = await getPreferences();
        if (!active) {
          return;
        }

        setForm(fromPreferences(preferences));
        setError(null);
      } catch (err) {
        if (!active) {
          return;
        }

        setError(
          err instanceof Error ? err.message : "Failed to load preferences",
        );
      } finally {
        if (active) {
          setIsLoading(false);
        }
      }
    })();

    return () => {
      active = false;
    };
  }, []);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();

    startTransition(async () => {
      try {
        const updated = await updatePreferences({
          wake_time: form.wakeTime,
          sleep_time: form.sleepTime,
          deep_work_start_time: form.deepWorkStartTime,
          deep_work_end_time: form.deepWorkEndTime,
          buffer_minutes: Number(form.bufferMinutes),
          default_task_duration_minutes: Number(form.defaultTaskDurationMinutes),
          category_windows: form.categoryWindows,
          weekly_availability: normalizeAvailability(form.weeklyAvailability),
          weekly_targets: form.weeklyTargets.map((target) => ({
            ...target,
            preferred_start_time: target.preferred_start_time || undefined,
            preferred_end_time: target.preferred_end_time || undefined,
          })),
        });

        setForm(fromPreferences(updated));
        setSuccess("Preferences saved.");
        setError(null);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Failed to save preferences",
        );
        setSuccess(null);
      }
    });
  }

  function handleQuickApply() {
    startTransition(async () => {
      try {
        const result = await parseQuickPreferencesInput({ input: quickInput });
        setForm(fromPreferences(result.preferences));
        setQuickChanges(result.applied_changes);
        setSuccess("Parsed the quick setup into structured preferences.");
        setError(null);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Failed to parse quick setup",
        );
        setSuccess(null);
      }
    });
  }

  return (
    <div className="space-y-6">
      <SectionCard
        title="Scheduling Preferences"
        description="This is the structured planning layer. Future natural-language inputs should write into these settings, not bypass them."
      >
        <form className="space-y-6" onSubmit={handleSubmit}>
          <div className="rounded-3xl border border-ink/10 bg-paper/70 p-4">
            <div className="mb-4">
              <h3 className="text-lg font-semibold">Quick Setup</h3>
              <p className="mt-1 text-sm leading-6 text-ink/65">
                Paste something like “workout 4 times a week for an hour, read
                twice, get 7 hours of sleep, weekdays after 5pm” and apply it
                into the structured form below.
              </p>
            </div>
            <textarea
              value={quickInput}
              onChange={(event) => setQuickInput(event.target.value)}
              className="min-h-28 w-full rounded-2xl border border-ink/15 bg-white px-4 py-3 outline-none"
              placeholder="Find time to workout 4 times a week for an hour, read twice, get 7 hours of sleep, weekdays after 5pm."
            />
            <div className="mt-4 flex flex-wrap items-center gap-3">
              <button
                type="button"
                onClick={handleQuickApply}
                disabled={isPending || quickInput.trim() === ""}
                className="rounded-full border border-ink/15 px-4 py-2 text-sm font-medium text-ink/75 disabled:opacity-50"
              >
                {isPending ? "Parsing..." : "Apply from text"}
              </button>
              {quickChanges.length > 0 ? (
                <p className="text-sm text-ink/60">
                  {quickChanges.join(" · ")}
                </p>
              ) : null}
            </div>
          </div>

          <div className="rounded-3xl border border-ink/10 bg-paper/70 p-4">
            <div className="mb-4">
              <h3 className="text-lg font-semibold">Core Schedule</h3>
              <p className="mt-1 text-sm leading-6 text-ink/65">
                Set your wake and sleep boundaries, the default deep-work block,
                and the planner buffer.
              </p>
            </div>
            <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
              <InputTime
                label="Wake time"
                value={form.wakeTime}
                onChange={(value) =>
                  setForm((current) => ({ ...current, wakeTime: value }))
                }
              />
              <InputTime
                label="Sleep time"
                value={form.sleepTime}
                onChange={(value) =>
                  setForm((current) => ({ ...current, sleepTime: value }))
                }
              />
              <InputTime
                label="Deep work start"
                value={form.deepWorkStartTime}
                onChange={(value) =>
                  setForm((current) => ({ ...current, deepWorkStartTime: value }))
                }
              />
              <InputTime
                label="Deep work end"
                value={form.deepWorkEndTime}
                onChange={(value) =>
                  setForm((current) => ({ ...current, deepWorkEndTime: value }))
                }
              />
              <InputNumber
                label="Buffer minutes"
                value={form.bufferMinutes}
                min={0}
                step={5}
                onChange={(value) =>
                  setForm((current) => ({ ...current, bufferMinutes: value }))
                }
              />
              <InputNumber
                label="Default task duration"
                value={form.defaultTaskDurationMinutes}
                min={15}
                step={15}
                onChange={(value) =>
                  setForm((current) => ({
                    ...current,
                    defaultTaskDurationMinutes: value,
                  }))
                }
              />
            </div>
          </div>

          <div className="rounded-3xl border border-ink/10 bg-paper/70 p-4">
            <div className="mb-4">
              <h3 className="text-lg font-semibold">Weekly Availability</h3>
              <p className="mt-1 text-sm leading-6 text-ink/65">
                Define the time windows each day when the planner is allowed to
                place work. Add multiple windows if your day is split.
              </p>
            </div>
            <div className="space-y-4">
              {weekdaySections.map((day) => (
                <div
                  key={day.key}
                  className="rounded-2xl border border-ink/10 bg-white/70 p-4"
                >
                  <div className="mb-3 flex items-center justify-between gap-3">
                    <h4 className="text-sm font-semibold">{day.label}</h4>
                    <button
                      type="button"
                      onClick={() =>
                        setForm((current) => ({
                          ...current,
                          weeklyAvailability: {
                            ...current.weeklyAvailability,
                            [day.key]: [
                              ...current.weeklyAvailability[day.key],
                              { ...emptyWindow },
                            ],
                          },
                        }))
                      }
                      className="rounded-full border border-ink/15 px-3 py-1 text-xs font-medium text-ink/70"
                    >
                      Add window
                    </button>
                  </div>
                  <div className="space-y-3">
                    {form.weeklyAvailability[day.key].map((window, index) => (
                      <div
                        key={`${day.key}-${index}`}
                        className="grid gap-3 sm:grid-cols-[1fr_1fr_auto]"
                      >
                        <InputTime
                          label={index === 0 ? "Start" : "Start"}
                          value={window.start ?? ""}
                          onChange={(value) =>
                            setForm((current) => ({
                              ...current,
                              weeklyAvailability: {
                                ...current.weeklyAvailability,
                                [day.key]: current.weeklyAvailability[day.key].map(
                                  (item, itemIndex) =>
                                    itemIndex === index
                                      ? { ...item, start: value }
                                      : item,
                                ),
                              },
                            }))
                          }
                        />
                        <InputTime
                          label={index === 0 ? "End" : "End"}
                          value={window.end ?? ""}
                          onChange={(value) =>
                            setForm((current) => ({
                              ...current,
                              weeklyAvailability: {
                                ...current.weeklyAvailability,
                                [day.key]: current.weeklyAvailability[day.key].map(
                                  (item, itemIndex) =>
                                    itemIndex === index
                                      ? { ...item, end: value }
                                      : item,
                                ),
                              },
                            }))
                          }
                        />
                        <div className="flex items-end">
                          <button
                            type="button"
                            onClick={() =>
                              setForm((current) => ({
                                ...current,
                                weeklyAvailability: {
                                  ...current.weeklyAvailability,
                                  [day.key]:
                                    current.weeklyAvailability[day.key].length === 1
                                      ? [{ ...emptyWindow }]
                                      : current.weeklyAvailability[day.key].filter(
                                          (_, itemIndex) => itemIndex !== index,
                                        ),
                                },
                              }))
                            }
                            className="rounded-full border border-ink/15 px-3 py-3 text-xs font-medium text-ink/70"
                          >
                            Remove
                          </button>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="rounded-3xl border border-ink/10 bg-paper/70 p-4">
            <div className="mb-4">
              <h3 className="text-lg font-semibold">Weekly Targets</h3>
              <p className="mt-1 text-sm leading-6 text-ink/65">
                These are the structured versions of prompts like “workout 4
                times this week for an hour” or “read twice this week.”
              </p>
            </div>
            <div className="space-y-4">
              {form.weeklyTargets.map((target, index) => (
                <div
                  key={`target-${index}`}
                  className="rounded-2xl border border-ink/10 bg-white/70 p-4"
                >
                  <div className="grid gap-4 xl:grid-cols-[1.1fr_0.7fr_0.8fr_1fr_1fr_auto]">
                    <label className="block">
                      <span className="mb-2 block text-sm font-medium">Category</span>
                      <select
                        value={target.category}
                        onChange={(event) =>
                          setForm((current) => ({
                            ...current,
                            weeklyTargets: current.weeklyTargets.map((item, itemIndex) =>
                              itemIndex === index
                                ? {
                                    ...item,
                                    category: event.target.value as WeeklyTarget["category"],
                                  }
                                : item,
                            ),
                          }))
                        }
                        className="w-full rounded-2xl border border-ink/15 bg-white px-4 py-3 outline-none"
                      >
                        {targetCategoryOptions.map((option) => (
                          <option key={option} value={option}>
                            {option.replace("_", " ")}
                          </option>
                        ))}
                      </select>
                    </label>
                    <InputNumber
                      label="Sessions"
                      value={String(target.sessions_per_week)}
                      min={1}
                      step={1}
                      onChange={(value) =>
                        setForm((current) => ({
                          ...current,
                          weeklyTargets: current.weeklyTargets.map((item, itemIndex) =>
                            itemIndex === index
                              ? { ...item, sessions_per_week: Number(value) || 1 }
                              : item,
                          ),
                        }))
                      }
                    />
                    <InputNumber
                      label="Duration"
                      value={String(target.duration_minutes)}
                      min={15}
                      step={15}
                      onChange={(value) =>
                        setForm((current) => ({
                          ...current,
                          weeklyTargets: current.weeklyTargets.map((item, itemIndex) =>
                            itemIndex === index
                              ? { ...item, duration_minutes: Number(value) || 15 }
                              : item,
                          ),
                        }))
                      }
                    />
                    <InputTime
                      label="Preferred start"
                      value={target.preferred_start_time ?? ""}
                      onChange={(value) =>
                        setForm((current) => ({
                          ...current,
                          weeklyTargets: current.weeklyTargets.map((item, itemIndex) =>
                            itemIndex === index
                              ? { ...item, preferred_start_time: value }
                              : item,
                          ),
                        }))
                      }
                    />
                    <InputTime
                      label="Preferred end"
                      value={target.preferred_end_time ?? ""}
                      onChange={(value) =>
                        setForm((current) => ({
                          ...current,
                          weeklyTargets: current.weeklyTargets.map((item, itemIndex) =>
                            itemIndex === index
                              ? { ...item, preferred_end_time: value }
                              : item,
                          ),
                        }))
                      }
                    />
                    <div className="flex items-end">
                      <button
                        type="button"
                        onClick={() =>
                          setForm((current) => ({
                            ...current,
                            weeklyTargets: current.weeklyTargets.filter(
                              (_, itemIndex) => itemIndex !== index,
                            ),
                          }))
                        }
                        className="rounded-full border border-ink/15 px-3 py-3 text-xs font-medium text-ink/70"
                      >
                        Remove
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
            <button
              type="button"
              onClick={() =>
                setForm((current) => ({
                  ...current,
                  weeklyTargets: [
                    ...current.weeklyTargets,
                    {
                      category: "workout",
                      sessions_per_week: 1,
                      duration_minutes: 60,
                    },
                  ],
                }))
              }
              className="mt-4 rounded-full border border-ink/15 px-4 py-2 text-sm font-medium text-ink/75"
            >
              Add weekly target
            </button>
          </div>

          <div className="rounded-3xl border border-ink/10 bg-paper/70 p-4">
            <div className="mb-4">
              <h3 className="text-lg font-semibold">Category Defaults</h3>
              <p className="mt-1 text-sm leading-6 text-ink/65">
                These windows are the fallback when a task or weekly target does
                not have its own specific preferred time.
              </p>
            </div>
            <div className="space-y-4">
              {categorySections.map((section) => (
                <div
                  key={section.key}
                  className="rounded-2xl border border-ink/10 bg-white/70 p-4"
                >
                  <div className="mb-3">
                    <h4 className="text-sm font-semibold">{section.label}</h4>
                    <p className="mt-1 text-sm leading-6 text-ink/65">
                      {section.description}
                    </p>
                  </div>
                  <div className="grid gap-4 sm:grid-cols-2">
                    <InputTime
                      label="Default start"
                      value={form.categoryWindows[section.key].start ?? ""}
                      onChange={(value) =>
                        setForm((current) => ({
                          ...current,
                          categoryWindows: {
                            ...current.categoryWindows,
                            [section.key]: {
                              ...current.categoryWindows[section.key],
                              start: value,
                            },
                          },
                        }))
                      }
                    />
                    <InputTime
                      label="Default end"
                      value={form.categoryWindows[section.key].end ?? ""}
                      onChange={(value) =>
                        setForm((current) => ({
                          ...current,
                          categoryWindows: {
                            ...current.categoryWindows,
                            [section.key]: {
                              ...current.categoryWindows[section.key],
                              end: value,
                            },
                          },
                        }))
                      }
                    />
                  </div>
                </div>
              ))}
            </div>
          </div>

          {isLoading ? (
            <p className="text-sm text-ink/60">Loading preferences...</p>
          ) : null}
          {error ? <p className="text-sm text-red-700">{error}</p> : null}
          {success ? <p className="text-sm text-green-700">{success}</p> : null}

          <button
            type="submit"
            disabled={isPending}
            className="rounded-full bg-ink px-5 py-3 text-sm font-medium text-paper disabled:opacity-60"
          >
            {isPending ? "Saving..." : "Save preferences"}
          </button>
        </form>
      </SectionCard>
    </div>
  );
}

function fromPreferences(preferences: Preferences): PreferencesForm {
  return {
    wakeTime: preferences.wake_time ?? "08:00",
    sleepTime: preferences.sleep_time ?? "00:00",
    deepWorkStartTime: preferences.deep_work_start_time ?? "09:00",
    deepWorkEndTime: preferences.deep_work_end_time ?? "12:00",
    bufferMinutes: String(preferences.buffer_minutes),
    defaultTaskDurationMinutes: String(preferences.default_task_duration_minutes),
    categoryWindows: {
      general: {
        start: preferences.category_windows.general.start ?? "",
        end: preferences.category_windows.general.end ?? "",
      },
      deep_work: {
        start: preferences.category_windows.deep_work.start ?? "",
        end: preferences.category_windows.deep_work.end ?? "",
      },
      workout: {
        start: preferences.category_windows.workout.start ?? "",
        end: preferences.category_windows.workout.end ?? "",
      },
      reading: {
        start: preferences.category_windows.reading.start ?? "",
        end: preferences.category_windows.reading.end ?? "",
      },
      admin: {
        start: preferences.category_windows.admin.start ?? "",
        end: preferences.category_windows.admin.end ?? "",
      },
      personal: {
        start: preferences.category_windows.personal.start ?? "",
        end: preferences.category_windows.personal.end ?? "",
      },
    },
    weeklyAvailability: ensureAvailability(preferences.weekly_availability),
    weeklyTargets:
      preferences.weekly_targets.length > 0
        ? preferences.weekly_targets
        : [],
  };
}

function ensureAvailability(availability: WeeklyAvailability): WeeklyAvailability {
  return {
    monday:
      availability.monday.length > 0 ? availability.monday : [{ ...emptyWindow }],
    tuesday:
      availability.tuesday.length > 0 ? availability.tuesday : [{ ...emptyWindow }],
    wednesday:
      availability.wednesday.length > 0
        ? availability.wednesday
        : [{ ...emptyWindow }],
    thursday:
      availability.thursday.length > 0
        ? availability.thursday
        : [{ ...emptyWindow }],
    friday:
      availability.friday.length > 0 ? availability.friday : [{ ...emptyWindow }],
    saturday:
      availability.saturday.length > 0
        ? availability.saturday
        : [{ ...emptyWindow }],
    sunday:
      availability.sunday.length > 0 ? availability.sunday : [{ ...emptyWindow }],
  };
}

function normalizeAvailability(availability: WeeklyAvailability): WeeklyAvailability {
  return {
    monday: availability.monday.filter(hasAnyTime),
    tuesday: availability.tuesday.filter(hasAnyTime),
    wednesday: availability.wednesday.filter(hasAnyTime),
    thursday: availability.thursday.filter(hasAnyTime),
    friday: availability.friday.filter(hasAnyTime),
    saturday: availability.saturday.filter(hasAnyTime),
    sunday: availability.sunday.filter(hasAnyTime),
  };
}

function hasAnyTime(window: TimeWindow) {
  return (window.start ?? "") !== "" || (window.end ?? "") !== "";
}

function InputTime({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <label className="block">
      <span className="mb-2 block text-sm font-medium">{label}</span>
      <input
        type="time"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        className="w-full rounded-2xl border border-ink/15 bg-white px-4 py-3 outline-none"
      />
    </label>
  );
}

function InputNumber({
  label,
  value,
  min,
  step,
  onChange,
}: {
  label: string;
  value: string;
  min: number;
  step: number;
  onChange: (value: string) => void;
}) {
  return (
    <label className="block">
      <span className="mb-2 block text-sm font-medium">{label}</span>
      <input
        type="number"
        value={value}
        min={min}
        step={step}
        onChange={(event) => onChange(event.target.value)}
        className="w-full rounded-2xl border border-ink/15 bg-white px-4 py-3 outline-none"
      />
    </label>
  );
}
