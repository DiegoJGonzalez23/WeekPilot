export type Task = {
  id: string;
  title: string;
  description?: string;
  category:
    | "general"
    | "deep_work"
    | "workout"
    | "reading"
    | "admin"
    | "personal";
  due_at?: string;
  preferred_start_time?: string;
  preferred_end_time?: string;
  estimated_duration_minutes: number;
  priority: number;
  status: "open" | "scheduled" | "in_progress" | "done" | "cancelled";
  created_at: string;
  updated_at: string;
};

export type PlanBlock = {
  id: string;
  task_id?: string;
  title: string;
  category: string;
  start_at: string;
  end_at: string;
  source: string;
  locked: boolean;
  completion_status: "scheduled" | "completed" | "missed" | "skipped";
  rationale_text?: string;
};

export type Plan = {
  id: string;
  week_start_date: string;
  version_number: number;
  status: "active" | "superseded";
  generation_reason: string;
  created_at: string;
  blocks: PlanBlock[];
  unscheduled_tasks: Task[];
  version_history: PlanVersionSummary[];
  change_summary?: PlanChangeSummary;
};

export type PlanVersionSummary = {
  id: string;
  version_number: number;
  status: "active" | "superseded";
  created_at: string;
};

export type PlanChangeSummary = {
  added_blocks: number;
  moved_blocks: number;
  unchanged_blocks: number;
  removed_blocks: number;
};

export type ApiErrorPayload = {
  error: {
    code: string;
    message: string;
  };
};

export type TimeWindow = {
  start?: string;
  end?: string;
};

export type WeeklyAvailability = {
  monday: TimeWindow[];
  tuesday: TimeWindow[];
  wednesday: TimeWindow[];
  thursday: TimeWindow[];
  friday: TimeWindow[];
  saturday: TimeWindow[];
  sunday: TimeWindow[];
};

export type WeeklyTarget = {
  category: Task["category"];
  sessions_per_week: number;
  duration_minutes: number;
  preferred_start_time?: string;
  preferred_end_time?: string;
};

export type CategoryPreferences = {
  general: TimeWindow;
  deep_work: TimeWindow;
  workout: TimeWindow;
  reading: TimeWindow;
  admin: TimeWindow;
  personal: TimeWindow;
};

export type Preferences = {
  wake_time?: string;
  sleep_time?: string;
  deep_work_start_time?: string;
  deep_work_end_time?: string;
  buffer_minutes: number;
  default_task_duration_minutes: number;
  category_windows: CategoryPreferences;
  weekly_availability: WeeklyAvailability;
  weekly_targets: WeeklyTarget[];
};

export type QuickPreferencesParseResult = {
  preferences: Preferences;
  applied_changes: string[];
};
