INSERT INTO users (id, email, name, timezone)
VALUES (
    '00000000-0000-0000-0000-000000000001',
    'demo@weekpilot.local',
    'WeekPilot Demo User',
    'America/New_York'
);

INSERT INTO user_preferences (
    id,
    user_id,
    wake_time,
    sleep_time,
    deep_work_start_time,
    deep_work_end_time,
    buffer_minutes,
    default_task_duration_minutes
)
VALUES (
    '00000000-0000-0000-0000-000000000101',
    '00000000-0000-0000-0000-000000000001',
    '08:00:00',
    '00:00:00',
    '09:00:00',
    '12:00:00',
    15,
    60
);

