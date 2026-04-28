# WeekPilot MVP Implementation Spec

## Purpose

This document turns the broader product vision into a concrete first milestone that can be built end to end without integrations, agents, or background workflows.

Use this file as the implementation source of truth for the first milestone.

Priority order:

1. `AGENTS.md`
2. `docs/mvp-spec.md`
3. `design.md` for later-stage direction only

## Product Goal

Build a boring, reliable weekly planning loop:

1. User creates tasks.
2. Backend generates a weekly plan.
3. Plan and plan blocks are stored in Postgres.
4. Frontend displays the current weekly plan.
5. User marks blocks complete or missed.
6. Refreshing the app preserves state.

If this loop works cleanly, the MVP succeeds.

## Explicit Non-Goals

Do not implement these in the first milestone:

- LLM-based planning
- Natural-language intake parsing
- Google Calendar sync
- Gmail integration
- Twilio reminders
- Temporal workflows
- Mobile app
- Multi-user collaboration
- Analytics dashboards
- Complex replanning
- Habit engine beyond simple future-proof schema choices

## Technical Shape

Build WeekPilot as a modular monolith:

- `apps/web`: Next.js + TypeScript + Tailwind
- `apps/api`: Go HTTP API
- `db/migrations`: SQL migrations
- `db/queries`: sqlc query files
- `docker-compose.yml`: local Postgres and app dependencies

This is not a microservices project. The API, planner, and persistence live in one Go codebase with clean package boundaries.

## Backend Stack

- Go
- `chi` router
- Postgres
- `pgx/v5`
- `sqlc`
- `golang-migrate` or `goose` for migrations

Preferred package layout:

```txt
apps/api/
  cmd/server/main.go
  internal/config/
  internal/domain/
  internal/httpapi/
  internal/planner/
  internal/store/
```

## Frontend Shape

Initial pages:

- `/`: lightweight dashboard with current-week summary and primary actions
- `/tasks`: task creation and task list
- `/plan`: weekly plan view

UI should optimize for the core loop, not polish:

1. Add task
2. Generate plan
3. View plan
4. Complete block
5. Miss block

## Data Model

Create only these tables for the first milestone:

- `users`
- `user_preferences`
- `tasks`
- `plans`
- `plan_blocks`
- `checkins`

### users

Fields:

- `id`
- `email`
- `name`
- `timezone`
- `created_at`

Notes:

- MVP may use a seeded single user.
- Full auth is not required for the first milestone.

### user_preferences

Fields:

- `id`
- `user_id`
- `wake_time`
- `sleep_time`
- `deep_work_start_time`
- `deep_work_end_time`
- `buffer_minutes`
- `default_task_duration_minutes`
- `created_at`
- `updated_at`

Notes:

- Seed defaults for one user if no editing UI exists yet.

### tasks

Fields:

- `id`
- `user_id`
- `title`
- `description`
- `due_at`
- `estimated_duration_minutes`
- `priority`
- `status`
- `created_at`
- `updated_at`

Constraints:

- `title` required
- `estimated_duration_minutes > 0`
- `priority` constrained to a small integer range, e.g. `1..3`
- `status` constrained to: `open`, `scheduled`, `in_progress`, `done`, `cancelled`

### plans

Fields:

- `id`
- `user_id`
- `week_start_date`
- `version_number`
- `status`
- `generation_reason`
- `created_at`

Constraints:

- one active plan per user per week
- `status` constrained to: `active`, `superseded`
- unique key on `(user_id, week_start_date, version_number)`

### plan_blocks

Fields:

- `id`
- `plan_id`
- `user_id`
- `task_id` nullable
- `title`
- `category`
- `start_at`
- `end_at`
- `source`
- `locked`
- `completion_status`
- `rationale_text`
- `created_at`
- `updated_at`

Constraints:

- `end_at > start_at`
- `completion_status` constrained to: `scheduled`, `completed`, `missed`, `skipped`
- `source` constrained to: `task`, `system`

Notes:

- Add `task_id` now even though the minimum doc did not require it. The planner and UI benefit from direct task linkage.

### checkins

Fields:

- `id`
- `user_id`
- `plan_block_id`
- `status`
- `note`
- `checked_in_at`

Constraints:

- `status` constrained to: `completed`, `missed`

## Time Rules

Use these rules from day one:

- Store block timestamps as `timestamptz`
- Store `week_start_date` as `date`
- Store and return timestamps in UTC
- Keep a user timezone string in `users.timezone`
- Compute the planning week in the user timezone
- Define the week as Monday 00:00 through Sunday 23:59:59 in the user timezone

## Planner V1

The planner must be deterministic.

Input:

- user preferences
- open tasks
- target week

Output:

- one new `plans` row
- a set of `plan_blocks` rows

### Planner Algorithm

1. Resolve the target week start date.
2. Load user preferences.
3. Load all open tasks relevant to the week.
4. Build daily available windows from wake time to sleep time.
5. Reserve a midday deep-work bias window using preferences, but do not hardcode it as required if space runs out.
6. Sort tasks by:
   - earliest due date first when due dates exist
   - then higher priority
   - then earlier creation time
7. For each task:
   - determine duration using `estimated_duration_minutes` or default duration
   - place one block in the earliest valid slot before `due_at` when possible
   - if no due date exists, place in the earliest open slot in the week
8. Insert a buffer between blocks based on preferences.
9. Ensure blocks never overlap.
10. Save the plan and all blocks in one transaction.

### Planner Defaults

Use these defaults until a preferences UI exists:

- Wake time: `08:00`
- Sleep time: `00:00`
- Deep work window: `09:00` to `12:00`
- Default task duration: `60`
- Buffer: `15`

### Planner Limitations Accepted in V1

These are acceptable:

- one block per task
- no task splitting
- no habits
- no external calendar events
- no optimization scoring
- no AI ranking

## API Contract

Base path: `/api`

### Health

- `GET /health`

Response:

- `200 OK`
- body: `{ "status": "ok" }`

### Tasks

- `POST /tasks`
- `GET /tasks`
- `GET /tasks/{id}`
- `PATCH /tasks/{id}`

#### POST /tasks request

```json
{
  "title": "Systems assignment",
  "description": "Finish the scheduler section",
  "due_at": "2026-05-02T21:00:00Z",
  "estimated_duration_minutes": 120,
  "priority": 1
}
```

#### Task response shape

```json
{
  "id": "uuid",
  "title": "Systems assignment",
  "description": "Finish the scheduler section",
  "due_at": "2026-05-02T21:00:00Z",
  "estimated_duration_minutes": 120,
  "priority": 1,
  "status": "open",
  "created_at": "2026-04-28T12:00:00Z",
  "updated_at": "2026-04-28T12:00:00Z"
}
```

### Plans

- `POST /plans/generate-week`
- `GET /plans/current`
- `GET /plans/{id}`

#### POST /plans/generate-week request

```json
{
  "week_start_date": "2026-04-27",
  "generation_reason": "manual"
}
```

Rules:

- if omitted, `week_start_date` defaults to the current week in the user timezone
- generating again for the same week creates a new version
- previous active plan for that week becomes `superseded`

#### Plan response shape

```json
{
  "id": "uuid",
  "week_start_date": "2026-04-27",
  "version_number": 1,
  "status": "active",
  "generation_reason": "manual",
  "created_at": "2026-04-28T12:05:00Z",
  "blocks": [
    {
      "id": "uuid",
      "task_id": "uuid",
      "title": "Systems assignment",
      "category": "task",
      "start_at": "2026-04-29T13:00:00Z",
      "end_at": "2026-04-29T15:00:00Z",
      "source": "task",
      "locked": false,
      "completion_status": "scheduled",
      "rationale_text": "Placed before due date in earliest available focus window"
    }
  ]
}
```

### Plan Blocks

- `POST /plan-blocks/{id}/complete`
- `POST /plan-blocks/{id}/miss`

Behavior:

- update `plan_blocks.completion_status`
- insert a `checkins` record
- return the updated block
- be idempotent when the block is already in the target terminal state

## Error Handling

Use JSON errors:

```json
{
  "error": {
    "code": "validation_error",
    "message": "title is required"
  }
}
```

Recommended status usage:

- `400` invalid input
- `404` missing resource
- `409` plan versioning or state conflict
- `500` unexpected server error

## Persistence Rules

- Plan generation must be transactional.
- Never overwrite an existing plan version.
- Mark older plans for the same user and week as `superseded`.
- `GET /plans/current` returns the active plan for the current week.
- Completing or missing a block must be durable after refresh.

## Frontend Contract

### /tasks

Must support:

- create task
- list tasks
- show title, due date, duration, priority, status

### /plan

Must support:

- fetch current plan
- render 7 day grouped view
- show each block title, time range, category, status
- complete a block
- miss a block
- trigger plan generation if no current plan exists

### /

Must support:

- simple summary of open tasks
- simple summary of current plan
- primary actions linking to task creation and plan view

## Testing Scope

Write planner tests first.

Required planner tests:

- generated blocks do not overlap
- tasks with due dates are scheduled before due date when capacity exists
- blocks have valid start/end ordering
- generation is stable for a fixed input set

Basic API tests can follow after the loop works.

## Seed and Local Dev

Local dev should require:

- Docker Compose for Postgres
- one seeded user
- seeded default preferences

Expected env:

```txt
DATABASE_URL=
HTTP_PORT=8080
APP_ENV=development
```

## Build Order

1. Scaffold repo structure.
2. Add Docker Compose and Postgres.
3. Add migrations for the six MVP tables.
4. Add `sqlc` config and initial queries.
5. Build store layer.
6. Build planner package and planner tests.
7. Build API handlers and routing.
8. Build `/tasks` page.
9. Build `/plan` page.
10. Build `/` dashboard summary.
11. Verify generate, persist, complete, miss, and refresh flow.

## Milestone Acceptance Criteria

The first milestone is done when all of these are true:

- app starts locally from a short documented flow
- Go API connects to Postgres
- user can create a task from the frontend
- user can generate a weekly plan
- backend stores the plan and blocks
- frontend shows the weekly plan
- user can mark a block complete
- user can mark a block missed
- page refresh preserves plan state

## Deferred After MVP

After the first milestone, add in this order:

1. Plan diff and true replanning
2. Habits/goals tables and scheduling
3. Google Calendar read sync
4. Reminder rules
5. Worker process
6. Twilio delivery
7. Analytics
8. LLM explanations and message copy

Longer-term product direction to preserve in the design:

- Category defaults should eventually become adaptive, not just static. If the system sees that workout blocks completed in the morning outperform evening placements, it should learn that pattern and bias future schedules accordingly.
- Daily guidance can exist later as a morning note or daily email summary, but it should be generated from real adherence data and deterministic plan state rather than bolted onto the MVP early.
- Any learned scheduling behavior should stay advisory first. The backend planner remains the source of truth, while future messaging explains what seems to be working and why.
