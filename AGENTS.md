# AGENTS.md — WeekPilot Coding Instructions

This file gives coding agents clear rules for building WeekPilot. Treat `WeekPilot_Refactored_Build_Spec.pdf` as the product/architecture reference, but follow this file for implementation priority and scope control.

## Project Summary

WeekPilot is an adaptive weekly planning app. A user enters goals, tasks, habits, and constraints for the week. The system generates a realistic calendar plan, lets the user check off completed work, detects when work is slipping, and eventually sends accountability reminders and replans the rest of the week.

The product should feel like real engineering work, not just an LLM wrapper. The first version should prove the core planning loop with structured data, deterministic scheduling, and a clean UI.

## Core Principle

Build a small vertical slice first:

1. User creates tasks/goals.
2. Backend generates a weekly plan.
3. Plan blocks are stored in Postgres.
4. Frontend displays the plan in a weekly view.
5. User marks blocks complete or missed.
6. Backend stores the outcome.

Do not implement integrations, AI memory, SMS reminders, or complex background workflows until this loop works end to end.

## Recommended Stack

Use this stack unless explicitly changed by the developer:

- Frontend: Next.js, TypeScript, Tailwind
- Backend: Go
- Router: chi or standard `net/http` with a clean router layer
- Database: Postgres
- Query layer: sqlc + pgx
- Local dev: Docker Compose
- Future background workflows: Temporal Go SDK
- Future SMS: Twilio
- Future calendar integration: Google Calendar API
- Future semantic memory: pgvector

## Repo Structure

Prefer this structure:

```txt
weekpilot/
  apps/
    web/                  # Next.js frontend
    api/                  # Go backend
  db/
    migrations/           # SQL migrations
    queries/              # sqlc query files
  docs/                   # product docs and planning notes
  docker-compose.yml
  README.md
  AGENTS.md
```

If the repo has already been created differently, do not reorganize everything unless necessary. Preserve working code.

## MVP Scope

The MVP should include only:

- Task creation
- Task listing
- User preferences, possibly hardcoded at first
- Weekly plan generation
- Plan storage
- Plan block storage
- Simple weekly calendar UI
- Daily checklist UI
- Complete/miss actions for plan blocks
- Current plan endpoint
- Basic replanning only after the first loop works

## Explicitly Out of Scope for First Pass

Do not add these in the initial implementation:

- Google Calendar OAuth
- Gmail integration
- Twilio SMS
- Temporal workflows
- LLM-based planning
- pgvector memory
- analytics dashboard
- mobile app
- voice input
- multi-user teams
- complex notification preferences
- autonomous agent loops

Leave clean interfaces or TODO comments where these can be added later.

## Backend Requirements

The Go backend should be simple, typed, and testable.

Suggested initial routes:

```txt
GET  /health
POST /tasks
GET  /tasks
GET  /tasks/{id}
PATCH /tasks/{id}
POST /plans/generate-week
GET  /plans/current
GET  /plans/{id}
POST /plan-blocks/{id}/complete
POST /plan-blocks/{id}/miss
```

Use JSON request/response bodies. Validate user input. Return useful HTTP status codes.

Suggested package structure:

```txt
apps/api/
  cmd/server/main.go
  internal/httpapi/
  internal/planner/
  internal/store/
  internal/domain/
  internal/config/
```

The planner should live in its own package and should not depend directly on HTTP handlers.

## Database Requirements

Start with these tables only:

- users
- user_preferences
- tasks
- plans
- plan_blocks
- checkins

Use migrations. Do not rely on implicit database state.

Minimum task fields:

- id
- user_id
- title
- description nullable
- due_at nullable
- estimated_duration_minutes
- priority
- status
- created_at
- updated_at

Minimum plan fields:

- id
- user_id
- week_start_date
- version_number
- status
- generation_reason
- created_at

Minimum plan block fields:

- id
- plan_id
- user_id
- title
- category
- start_at
- end_at
- source
- locked
- completion_status
- rationale_text nullable
- created_at
- updated_at

Minimum check-in fields:

- id
- user_id
- plan_block_id
- status
- note nullable
- checked_in_at

## Planner Requirements

The first planner should be deterministic and intentionally simple.

Initial rules:

1. Determine the current week or next 7-day window.
2. Reserve sleep hours.
3. Create available daytime windows.
4. Place high-priority tasks before their due dates.
5. Place recurring habits across the week if present.
6. Avoid overlapping plan blocks.
7. Save the generated plan and all blocks.

Do not call an LLM in the first implementation.

Good first behavior is better than perfect behavior. It is acceptable for the first planner to use default assumptions such as:

- Wake time: 8:00 AM
- Sleep time: 12:00 AM
- Deep work window: 9:00 AM to 12:00 PM
- Gym window: 5:00 PM to 7:00 PM
- Default task duration: 60 minutes
- Buffer between blocks: 15 minutes

Make these easy to replace with real user preferences later.

## Replanning Rules

When replanning is added, do not reshuffle the entire week unnecessarily.

Preserve:

- completed blocks
- missed blocks as historical records
- locked blocks
- fixed external commitments once calendar integration exists
- user-approved blocks where possible

Replanning should create a new plan version instead of overwriting the old plan.

## Frontend Requirements

The frontend should be clean and useful before it is fancy.

Initial pages:

```txt
/             Dashboard
/tasks        Task list and task creation
/plan         Weekly plan view
```

The weekly view should show each day as a column or section. Each block should show:

- title
- time
- category
- completion status
- Complete button
- Miss button

Use simple components and keep state handling understandable. React Query or fetch wrappers are fine, but avoid overengineering.

## UI Priorities

Prioritize these interactions:

1. Add a task.
2. Generate a plan.
3. See the week.
4. Mark something complete.
5. Mark something missed.
6. Refresh and still see saved state.

Do not spend too much time on animations or design polish before the product loop works.

## Coding Style

General:

- Prefer simple, readable code.
- Use clear names.
- Keep functions small where practical.
- Avoid premature abstractions.
- Do not introduce a large framework unless it solves a real problem.
- Add comments only when they clarify non-obvious logic.

Go:

- Use `context.Context` for request-scoped operations.
- Keep HTTP handlers thin.
- Put business logic in services or planner packages.
- Use typed request/response structs.
- Avoid global mutable state.
- Return errors with useful context.

SQL:

- Use explicit column lists.
- Prefer simple queries.
- Keep migrations reversible when reasonable.
- Use sqlc-generated methods instead of hand-written scanning code where possible.

TypeScript:

- Use typed API response shapes.
- Avoid `any` unless there is a strong reason.
- Keep components focused.
- Put reusable API calls in a small client module.

## Testing Expectations

For the initial version, add tests around the planner before worrying about full test coverage.

Planner tests should check:

- generated blocks do not overlap
- tasks are scheduled before due dates when possible
- completed or locked blocks are preserved during replanning once replanning exists
- generated plans have stable, valid start and end times

Backend tests can be added after the first vertical slice works.

## Environment Variables

Expected backend environment variables:

```txt
DATABASE_URL=
HTTP_PORT=8080
APP_ENV=development
```

Future environment variables:

```txt
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
TWILIO_ACCOUNT_SID=
TWILIO_AUTH_TOKEN=
TWILIO_FROM_NUMBER=
OPENAI_API_KEY=
TEMPORAL_ADDRESS=
```

Do not require future variables for the MVP to run.

## API Behavior Guidelines

- Use ISO 8601 timestamps in JSON.
- Store timestamps in UTC.
- Keep user timezone in user preferences.
- Return created resources after POST requests.
- Return updated resources after PATCH requests.
- Make complete/miss endpoints idempotent where reasonable.

## Data and State Guidelines

Plans should be durable and versioned.

Never silently overwrite a plan version. If generating a new plan for the same week, increment `version_number` and mark the previous active plan as superseded or inactive.

Plan blocks should have clear completion states, such as:

```txt
scheduled
completed
missed
skipped
```

Tasks should have clear states, such as:

```txt
open
scheduled
in_progress
done
cancelled
```

## LLM Usage Guidelines for Later

When LLM support is added, do not let the model directly mutate database state.

The LLM may be used for:

- explaining why a plan was generated
- ranking candidate plans
- summarizing weekly outcomes
- generating reminder message copy
- extracting scheduling signals from user text

The LLM should not be the source of truth for:

- conflict detection
- time arithmetic
- completion status
- plan versioning
- database writes

All LLM outputs should be validated with schemas before use.

## Future Integration Order

After the MVP loop works, add features in this order:

1. Plan versioning and replan endpoint
2. Google Calendar read-only sync
3. Twilio reminders
4. Temporal workflows for reminders and nightly checks
5. Basic adherence analytics
6. Memory summaries and retrieval
7. LLM-generated explanations and reminder text
8. Gmail schedule signal extraction

## Definition of Done for First Milestone

The first milestone is complete when:

- The app runs locally with one command or a short README flow.
- Postgres starts through Docker Compose.
- The Go API connects to Postgres.
- The frontend can create a task.
- The frontend can request a generated weekly plan.
- The backend stores the plan and plan blocks.
- The frontend displays the weekly plan.
- The user can mark a block complete or missed.
- Refreshing the page does not lose the plan state.

## Important Product Reminder

WeekPilot should become an adaptive planning system over time. But the first version should be boring, reliable, and real.

Build the product loop first. Add intelligence after the loop exists.
