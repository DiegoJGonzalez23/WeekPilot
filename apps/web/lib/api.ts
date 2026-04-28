import {
  ApiErrorPayload,
  Plan,
  PlanBlock,
  Preferences,
  QuickPreferencesParseResult,
  Task,
} from "@/lib/types";

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080/api";

type CreateTaskInput = {
  title: string;
  description?: string;
  category: Task["category"];
  due_at?: string;
  preferred_start_time?: string;
  preferred_end_time?: string;
  estimated_duration_minutes: number;
  priority: number;
};

type UpdateTaskInput = Partial<CreateTaskInput> & {
  status?: Task["status"];
};

type GeneratePlanInput = {
  week_start_date?: string;
  generation_reason?: string;
};

type UpdatePreferencesInput = {
  wake_time?: string;
  sleep_time?: string;
  deep_work_start_time?: string;
  deep_work_end_time?: string;
  buffer_minutes: number;
  default_task_duration_minutes: number;
  category_windows: Preferences["category_windows"];
  weekly_availability: Preferences["weekly_availability"];
  weekly_targets: Preferences["weekly_targets"];
};

type ParseQuickPreferencesInput = {
  input: string;
};

type UpdatePlanBlockInput = {
  note?: string;
};

export async function listTasks(): Promise<Task[]> {
  return apiFetch<Task[]>("/tasks");
}

export async function createTask(input: CreateTaskInput): Promise<Task> {
  return apiFetch<Task>("/tasks", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function updateTask(id: string, input: UpdateTaskInput): Promise<Task> {
  return apiFetch<Task>(`/tasks/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export async function getPreferences(): Promise<Preferences> {
  return apiFetch<Preferences>("/preferences");
}

export async function updatePreferences(
  input: UpdatePreferencesInput,
): Promise<Preferences> {
  return apiFetch<Preferences>("/preferences", {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export async function parseQuickPreferencesInput(
  input: ParseQuickPreferencesInput,
): Promise<QuickPreferencesParseResult> {
  return apiFetch<QuickPreferencesParseResult>("/preferences/parse-quick-input", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function getCurrentPlan(): Promise<Plan> {
  return apiFetch<Plan>("/plans/current");
}

export async function generateWeekPlan(input: GeneratePlanInput = {}): Promise<Plan> {
  return apiFetch<Plan>("/plans/generate-week", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function completePlanBlock(
  id: string,
  input: UpdatePlanBlockInput = {},
): Promise<PlanBlock> {
  return apiFetch<PlanBlock>(`/plan-blocks/${id}/complete`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export async function missPlanBlock(
  id: string,
  input: UpdatePlanBlockInput = {},
): Promise<PlanBlock> {
  return apiFetch<PlanBlock>(`/plan-blocks/${id}/miss`, {
    method: "POST",
    body: JSON.stringify(input),
  });
}

async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers ?? {}),
    },
    cache: "no-store",
  });

  if (!response.ok) {
    let message = `Request failed with status ${response.status}`;
    try {
      const payload = (await response.json()) as ApiErrorPayload;
      message = payload.error.message;
    } catch {
      // Keep generic message when the response is not JSON.
    }

    throw new Error(message);
  }

  return (await response.json()) as T;
}
