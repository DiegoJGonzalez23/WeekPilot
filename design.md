# WeekPilot Build Spec

## Refactored product and engineering plan - Version 2

## Adaptive weekly planning, checklist execution, accountability reminders, and a Go-friendly

## backend architecture.

## 1. Overview

#### WeekPilot is an AI-powered personal planning system that turns a rough weekly brain dump into a realistic, editable

#### schedule. The product combines structured scheduling, checklists, reminders, calendar context, habit tracking, adaptive

#### replanning, and long-term behavioral learning.

#### The core idea is simple: the user types what they have going on this week, WeekPilot creates a calendar-like plan, and

#### then the plan changes as the user checks things off, misses blocks, or adds new commitments. It should feel like a real

#### planning app with AI inside it, not a chatbot pretending to be a planner.

- Create a weekly schedule from natural language input, structured preferences, calendar events, and active goals.
- Show the plan in a clean weekly calendar and daily agenda UI with checklists.
- Let the user add tasks, deadlines, events, and habits at any point during the week.
- Adapt the remaining week after the user reports what they completed, skipped, moved, or added.
- Send accountability messages when the user is falling behind, using a user-selected tone such as serious, funny, strict,

##### funny-mad, or supportive.

- Learn from past weeks so future schedules become more realistic.

## 2. Product Vision

#### WeekPilot should become a weekly command center for personal execution. The user should be able to start with an

#### unstructured prompt like:

#### "This week I have class Monday to Thursday from 10 to 2, a systems assignment due Friday, gym 4 times,

#### dinner Wednesday, and I need two deep work blocks per day. Build my week and remind me if I start slipping."

#### The system should convert that into structured data, generate a schedule, let the user edit it, and then keep the plan

#### alive throughout the week.

```
Product principle What it means in WeekPilot
Calendar-first, not chat-first The main artifact is a living schedule with tasks, habits, blocks, reminders, and outcomes.
Hard constraints are deterministic Fixed events, locked blocks, sleep windows, due dates, and conflicts should be handled in
code before the LLM is used.
LLM handles soft reasoning The LLM should rank alternatives, explain tradeoffs, summarize user input, generate
reminder copy, and resolve ambiguous priorities.
Every plan is versioned Replanning should create a new version with a diff instead of overwriting history.
User remains in control The user can edit, lock, reject, complete, miss, snooze, or reschedule any block.
The app learns over time Past completion data should influence future scheduling, reminder timing, and plan
realism scoring.
```
## 3. Recommended MVP Scope


#### The MVP should prove the full loop: input goals, generate a week, track progress, nudge the user, and replan when

#### reality changes.

```
Scope Features
Must have Manual weekly input; user preferences; weekly calendar view; daily agenda view; checklists; task and
habit CRUD; plan generation; completion tracking; missed-block detection; basic replanning; reminder
tone setting; SMS or push-style reminders.
Strong V1 additions Google Calendar read integration; plan versions; plan diff view; adherence dashboard; message style
customization; add-throughout-week flow.
Nice to have Gmail signal extraction; long-term memory retrieval; completion probability model; alternative plan
ranking; calendar write-back; mobile-friendly PWA.
Skip at first Voice input; full mobile app; too many integrations; autonomous agent loop; complicated enterprise
observability; social or multi-user planning.
```
## 4. Core User Experience

### 4.1 Weekly Intake

#### The user starts the week by typing a rough plan into an intake box. The system should support messy input: classes,

#### work shifts, workouts, assignments, social plans, errands, sleep goals, and general preferences.

- Free-text prompt: "here is what I have this week..."
- Structured add-ons: tasks, habits, deadlines, fixed events, recurring commitments, and priorities.
- Preference defaults: wake time, sleep time, preferred gym windows, deep work preferences, buffer time, reminder tone,

##### and max daily load.

- Calendar sync: fixed events are imported and treated as hard constraints.

### 4.2 Plan Review

#### After generation, WeekPilot should show a proposed week. The user can accept the plan, edit blocks, lock important

#### blocks, or ask for a revised version.

- Weekly calendar grid with colored categories: fixed events, deep work, gym, errands, admin, social, rest.
- Daily agenda view for the current day.
- Rationale panel explaining why key blocks were placed where they were.
- Warnings for overloaded days, conflicts, low slack, and unrealistic goals.
- Accept plan, edit plan, regenerate plan, or lock selected blocks.

### 4.3 Daily Execution and Checklists

#### The daily view should feel like a checklist-driven execution screen. The user checks off completed blocks, marks

#### skipped blocks, adds notes, and can reschedule unfinished work.

- Each block has status: planned, in progress, completed, missed, skipped, rescheduled, or locked.
- Simple completion controls: done, missed, snooze, move, split, delete.
- Habit pacing widget: "2 of 4 gym sessions completed".
- Task progress widget: "1 of 3 study blocks completed for systems assignment".
- End-of-day review: what got done, what slipped, what should move tomorrow.

### 4.4 Add Stuff Throughout the Week

#### The plan should not be static. The user needs an always-available add button or command bar where they can add new

#### events, tasks, habits, or deadlines during the week.


**User action System response**
Add fixed event Insert the event, check for conflicts, and suggest moving flexible blocks if needed.
Add new deadline Estimate work blocks required, find available slots before due date, and warn if the deadline
is unrealistic.
Add habit target Place recurring habit blocks in open windows and add pacing reminders.
Say a task was completed early Mark related blocks complete or ask whether to free the remaining scheduled time.
Say a task was missed Decide whether to reschedule, split, downgrade, or ask the user to choose.


## 5. System Architecture

#### Use a service-oriented architecture. The system should have a normal product backend, a scheduling/planning

#### package, a workflow worker, and a frontend. Avoid putting all logic in one giant agent.

```
Component Responsibilities Recommended implementation
Frontend app Weekly calendar, daily agenda, checklist UI, plan review,
preferences, analytics, add-task modal, reminder tone
settings.
```
```
Next.js + TypeScript + Tailwind + TanStack
Query + calendar/timeline library.
```
```
API backend Auth, CRUD, plans, tasks, habits, preferences, integrations,
plan state, check-ins, reminder settings.
```
```
Go backend with chi/gin/fiber or standard
net/http. Use Postgres, sqlc, pgx, and clear
service boundaries.
Planning engine Hard constraints, free-window calculation, block placement,
conflict detection, realism scoring, candidate plan
generation.
```
```
Go package for deterministic scheduling.
Optional Python only if ML experimentation
becomes heavy.
LLM service Parsing rough input, summarizing, generating explanations,
reminder copy, and resolving soft choices.
```
```
Small isolated service/module called by
backend. Validate all model outputs with
schemas.
Workflow worker Nightly checks, reminder schedules, calendar sync, retries,
replanning workflows, daily summaries.
```
```
Temporal with Go SDK so the async backend
work matches your Go learning goal.
Memory and analytics Past plan summaries, check-ins, completion history,
adherence metrics, vector retrieval.
```
```
Postgres + pgvector, plus SQL analytics first.
```
## 6. Recommended Tech Stack

#### Because you will be using Go at work, this project is a strong use case for Go on the backend. The scheduling engine,

#### workflow worker, integration code, and API layer all benefit from Go being explicit, typed, and concurrency-friendly.

#### Python is still useful for future modeling experiments, but it does not need to be the main backend.

```
Layer Choice Why
Frontend Next.js, TypeScript, Tailwind Fast to build a polished UI with calendar views, forms, dashboards,
and client/server data fetching.
Backend API Go Good real engineering practice, strong typing, clean services, good
fit for CRUD, integrations, scheduling, and worker processes.
Routing net/http + chi, or Gin Keep the API simple. chi is lightweight; Gin is common and fast to
prototype.
Database Postgres Best fit for relational data, plan versions, tasks, check-ins, analytics,
and JSON metadata.
DB access pgx + sqlc Write SQL directly while getting type-safe generated Go code.
Migrations Goose, Atlas, or golang-migrate Version schema changes cleanly.
Async workflows Temporal Go SDK Durable reminders, retries, scheduled workflows, and replanning
jobs.
Queue alternative Asynq + Redis Simpler than Temporal if you want to reduce complexity, but less
impressive for long-running workflows.
Memory Postgres tables + pgvector Use structured facts first, embeddings only for notes and
summaries.
Messaging Twilio SMS first, optional email/push
later
```
```
Simple external accountability channel with logs.
```
```
Calendar Google Calendar API read in V1 Avoid conflicts and import fixed commitments; calendar write-back
can come later.
```

```
Layer Choice Why
Auth Clerk, Auth0, or Google OAuth
directly
```
```
Clerk is fastest for a portfolio app; direct Google OAuth is better
learning but more work.
Deployment Docker Compose locally,
Fly.io/Render/Railway for deploy
```
```
Simple path to deploy frontend, API, worker, Postgres, and
Temporal dev setup.
```
## 7. Data Model

#### The data model should be structured first. The LLM should never be the source of truth for plans, tasks, reminders, or

#### completion status.

```
Table Purpose Important fields
users Account and timezone identity. id, email, name, timezone, created_at
user_preferences Stable scheduling settings and
reminder style.
```
```
wake_time, sleep_time, preferred_deep_work_window,
gym_target, reminder_tone, max_daily_focus_blocks,
buffer_minutes
tasks One-off work items and deadlines. title, description, due_at, estimated_minutes, priority, status,
source
goals Weekly or recurring targets. title, category, target_count_per_week, duration_minutes,
priority, active
calendar_events Synced fixed commitments. external_event_id, source, title, start_at, end_at, metadata_json,
last_synced_at
plans Weekly plan versions. week_start_date, version_number, status, generation_reason,
created_at
plan_blocks Individual scheduled blocks. title, category, start_at, end_at, locked, completion_status,
confidence_score, rationale_text, source_task_id
checkins User feedback on what happened. plan_block_id, status, note, checked_in_at
reminders Accountability messages and delivery
logs.
```
```
plan_block_id_nullable, reminder_type, tone, message_text,
channel, sent_at, delivery_status
memory_items Long-term notes and summaries. memory_type, text, embedding, related_date, metadata_json
planning_runs Auditable generation history. triggered_by, input_summary, retrieved_memory_summary,
output_summary, validation_errors, created_at
```
## 8. Planning Logic

#### The planner should be layered. Deterministic code should build a valid schedule. The LLM should assist with ambiguity,

#### prioritization, and explanation.

#### 1. Parse user input into candidate tasks, habits, fixed events, preferences, and deadlines.

#### 2. Load fixed commitments from Google Calendar and existing locked plan blocks.

#### 3. Build hard constraints: sleep, fixed events, deadlines, locked blocks, buffers, and minimum slack.

#### 4. Compute available windows for each day.

#### 5. Estimate required work blocks for tasks and goals.

#### 6. Place high-priority and deadline-driven blocks first.

#### 7. Place habits and lower-priority flexible blocks in historically successful windows.

#### 8. Score the plan for realism: overload, context switching, slack, historical adherence, and deadline risk.


#### 9. Use the LLM to explain tradeoffs and suggest edits only after candidate schedules exist.

#### 10. Validate the final schedule for conflicts before saving a new plan version.

### 8.1 Adaptive Replanning

#### Replanning is the technical heart of WeekPilot. It should not randomly scramble the entire week. It should preserve

#### what should not move and only adjust what needs to change.

```
Preserve Move or recompute
Completed blocks Missed flexible blocks
Locked blocks Unstarted low-priority blocks
External calendar events Tasks affected by new deadlines
User-approved fixed plans Blocks that now conflict with added events
Past check-in history Reminder pacing and urgency
```
### 8.2 Plan Diff

#### Every replan should create a clear diff so the user trusts the system. Example diff categories:

- Moved: "Systems deep work moved from Tuesday 7 PM to Wednesday 4 PM."
- Split: "Laundry block split into two 30-minute blocks."
- Dropped: "Optional reading removed because the week is overloaded."
- Escalated: "Assignment deadline risk increased because no work blocks were completed."
- Protected: "Gym block kept because you are behind pace."


## 9. Accountability Engine

#### The accountability engine decides whether to nudge the user. Message generation should be separate from reminder

#### decision logic.

```
Rule type Example trigger Possible action
Habit pacing Gym target is 4 and only 1 session is complete by
Thursday evening.
```
```
Send reminder and suggest two
remaining workout slots.
Deadline risk High-priority task due within 48 hours has no completed
work block.
```
```
Send urgent nudge and recommend
replanning.
Daily failure pattern More than 2 important blocks missed today. Suggest a smaller plan for tomorrow.
Ignored reminders User ignored 3 reminders in a row. Reduce frequency or change tone.
Overload detection Tomorrow has too many demanding blocks. Warn user before the day starts and
suggest simplification.
```
### 9.1 Reminder Tone Settings

#### The user should be able to tailor the vibe of accountability messages. The decision engine should output the reason

#### and urgency; the LLM should generate the final copy using the selected tone.

```
Tone Example message style
Serious "You are behind on your systems assignment. You need one focused block tonight to stay on pace."
Funny "The gym goal is starting to look at you like you owe it money. One session today keeps the week alive."
Strict "You said 4 workouts. You have completed 1. Go today or accept that the plan needs to change."
Mad "Bro, you are dodging the exact thing you planned. Get one block done now and stop negotiating with
yourself."
Supportive "Today slipped a bit, but the week is still recoverable. Let us move one task and protect your next focus
block."
```
#### Important safety/product note: even the "mad" tone should be intense but not abusive, demeaning, or harmful. The user

#### wants pressure, not a mental health hazard.

## 10. UI Requirements

#### The UI should make this feel like a real app. The best visual direction is a clean weekly planner with a daily execution

#### panel.

```
Screen Key UI elements
Dashboard Today summary, next block, progress rings, overdue tasks, reminder warnings.
Weekly calendar Drag-and-drop blocks, category colors, conflict warnings, lock icons, plan version selector.
Daily agenda Checklist blocks, done/miss/snooze/move buttons, notes, progress for habits and deadlines.
Add command center Quick add task/event/habit/deadline; natural language input; structured fields after parsing.
Plan review Generated schedule, rationale panel, realism score, unresolved conflicts, accept/edit/regenerate
buttons.
Replan modal Shows what changed, what stayed locked, and why.
Settings Reminder tone, reminder windows, default habits, wake/sleep times, calendar integrations.
Analytics Adherence by category, hour, day, workload, and plan density.
```

## 11. API Design

```
Area Routes
Auth/User GET /me; PATCH /me/preferences; POST /auth/google/connect
Weekly intake POST /intake/parse; POST /plans/generate-week; POST /plans/{id}/accept
Plans GET /plans/current; GET /plans/week/{date}; GET /plans/{id}; GET /plans/{id}/diff
Plan blocks PATCH /plan-blocks/{id}; POST /plan-blocks/{id}/complete; POST /plan-blocks/{id}/miss; POST
/plan-blocks/{id}/snooze; POST /plan-blocks/{id}/lock
Tasks/goals POST /tasks; PATCH /tasks/{id}; POST /goals; PATCH /goals/{id}
Dynamic add POST /quick-add; POST /events; POST /deadlines
Replanning POST /plans/{id}/replan; POST /plans/replan-rest-of-week
Integrations POST /integrations/google-calendar/sync; POST /integrations/twilio/test
Analytics/memory GET /analytics/adherence; GET /analytics/realism; GET /memory/relevant
Internal jobs POST /internal/jobs/nightly-review; POST /internal/jobs/accountability-check; POST
/internal/jobs/send-reminders
```
## 12. Workflow Design

```
Workflow Steps
Weekly planning workflow Sync calendar; fetch preferences; parse intake; retrieve memory; generate candidates;
validate; save plan; notify UI.
Daily review workflow Check completion; calculate misses; update metrics; summarize today; decide if tomorrow
needs adjustment.
Accountability workflow Evaluate reminder rules; generate tone-specific copy; send message; log delivery and
response.
Replan workflow Lock completed/fixed blocks; identify affected flexible blocks; generate new schedule; save
version; produce diff.
Integration sync workflow Refresh calendar events; detect conflicts; flag affected plan blocks.
```
## 13. Memory and Learning

#### WeekPilot should use layered memory. Do not dump all past logs into a prompt.

```
Layer Examples Storage
Working context Next 7-14 days, current tasks, active goals, current plan, recent
check-ins.
```
```
Direct SQL queries.
```
```
Profile memory Wake time, sleep preferences, gym target, preferred focus
windows, disliked patterns.
```
```
Structured user_preferences and
recurring_commitments tables.
Episodic memory Past weekly summaries, common failure reasons, historically
successful time slots.
```
```
memory_items table with
embeddings and metadata.
Behavioral metrics Adherence by day, time, category, duration, and workload. SQL aggregate tables or
materialized views.
```
### 13.1 Example Learned Insights

- "Tuesday afternoons usually underperform after long class blocks."


- "Gym after 5 PM has a higher completion rate than morning gym."
- "Three-hour study blocks are often missed; two-hour blocks are more realistic."
- "Deep work blocks after social plans have low adherence."
- "The user completes admin tasks better when batched before lunch."

## 14. Analytics and Data-Driven Intelligence

#### This is where the project becomes more than a wrapper. The app should produce useful behavioral data and eventually

#### use it to improve plans.

```
Metric Why it matters
Adherence rate by category Shows whether gym, deep work, errands, or admin tasks are being completed.
Adherence by hour and day Finds the best and worst time windows.
Plan overload score Measures whether days are too dense.
Context switch count Penalizes unrealistic back-to-back category changes.
Slack remaining Rewards plans with recovery space.
Replans per week Measures instability and planning realism.
Reminder response rate Learns which tone and timing actually work.
```
### 14.1 Completion Probability Model

#### After enough data, build a simple model that predicts whether a block will be completed. Start with logistic regression or

#### a tree-based model. Features can include day of week, hour, duration, category, priority, rescheduled flag, number of

#### prior commitments, recent misses, and plan density.


## 15. Milestones

```
Milestone Goal Deliverable
```
1. Planner skeleton Manual input to stored weekly plan. User enters goals and fixed commitments; backend stores plan
    and blocks; UI displays week.
2. Checklist execution Daily agenda works. User checks off, misses, snoozes, and moves plan blocks.
3. Adaptive replanning Plan changes after reality changes. Missed blocks and new tasks trigger replan proposals with diffs.
4. Calendar context External events respected. Google Calendar sync imports fixed events and prevents conflicts.
5. Accountability loop Nudges actually send. Twilio reminders based on deterministic rules and user-selected
    tone.
6. Memory and analytics System learns from usage. Adherence dashboard, memory summaries, and improved
    scheduling heuristics.
7. Portfolio polish Project feels deployable. Auth, clean UI, tests, seed data, deployed demo, README,
    architecture docs.

## 16. Practical Build Plan

```
Phase Engineering work
Days 1-3 Set up monorepo, Next.js frontend, Go API, Postgres, migrations, Docker Compose, basic auth or mock user.
Days 4-6 Implement schema, task/goal/preferences CRUD, manual intake, and plan generation skeleton.
Days 7-10 Build weekly calendar UI, daily checklist UI, plan block editing, status updates, and plan versioning.
Days 11-14 Implement deterministic free-window scheduler, conflict validation, and replan-rest-of-week flow.
Days 15-18 Add Google Calendar read sync and merge imported events into the planner.
Days 19-21 Add Temporal worker, reminder rules, Twilio sending, and reminder logs.
Days 22-28 Add analytics dashboard, memory summaries, realism scoring, polish, tests, and deployment.
```
## 17. Testing Strategy

- Unit test free-window calculation, conflict detection, block placement, and realism scoring.
- Integration test plan generation with a seeded calendar and known deadlines.
- Test replanning invariants: completed blocks stay complete, locked blocks stay locked, fixed events do not move.
- Test reminder rules with fake dates and fake completion history.
- Use Playwright for the main UI flows: generate plan, edit block, check off task, add new deadline, replan.
- Use contract tests for LLM output schemas so invalid model responses never mutate state.

## 18. Risks and Design Guardrails

```
Risk Guardrail
LLM output is unreliable Use schemas, validation, deterministic scheduling, and save only validated objects.
The app overplans the user Use realism score, slack minimums, max demanding blocks, and historical adherence.
Replanning feels chaotic Use locked blocks, plan diffs, and preserve approved blocks whenever possible.
Reminder messages become annoying Track ignored reminders, allow tone/frequency settings, and reduce nagging when
ineffective.
```

```
Risk Guardrail
Too many integrations slow the project Calendar and Twilio first. Gmail later.
Go backend becomes too much too soon Start with simple HTTP handlers and services; add Temporal after core CRUD and
planning work.
```
## 19. Why This Is Real Engineering Work

- A stateful product with real users, not a one-shot prompt wrapper.
- A typed backend with clean service boundaries and durable workflows.
- A meaningful database schema with plan versioning, check-ins, reminders, and analytics.
- A deterministic scheduling algorithm mixed with LLM-assisted soft reasoning.
- External integrations: Google Calendar and Twilio.
- Long-term memory and retrieval used for a practical product reason.
- A polished UI with daily and weekly views, checklists, progress tracking, and replanning.
- Clear testing surface: scheduling invariants, workflow behavior, and UI flows.

## 20. Final Summary

#### WeekPilot should be built as an adaptive execution system. The user gives it a messy weekly plan, the app turns that

#### into a realistic calendar, the user checks things off, and the system keeps adapting as the week changes. The most

#### important engineering challenges are scheduling, state management, reminders, plan versioning, and learning from

#### behavior. The best version of this project uses AI carefully: not as the whole product, but as the layer that interprets

#### messy input, explains decisions, and personalizes accountability.

Prepared from the original WeekPilot draft and updated with the new product direction.


