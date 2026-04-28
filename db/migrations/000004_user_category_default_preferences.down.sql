ALTER TABLE user_preferences
DROP COLUMN IF EXISTS personal_end_time,
DROP COLUMN IF EXISTS personal_start_time,
DROP COLUMN IF EXISTS admin_end_time,
DROP COLUMN IF EXISTS admin_start_time,
DROP COLUMN IF EXISTS reading_end_time,
DROP COLUMN IF EXISTS reading_start_time,
DROP COLUMN IF EXISTS workout_end_time,
DROP COLUMN IF EXISTS workout_start_time,
DROP COLUMN IF EXISTS general_end_time,
DROP COLUMN IF EXISTS general_start_time;

