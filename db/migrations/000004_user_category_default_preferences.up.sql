ALTER TABLE user_preferences
ADD COLUMN general_start_time TIME,
ADD COLUMN general_end_time TIME,
ADD COLUMN workout_start_time TIME,
ADD COLUMN workout_end_time TIME,
ADD COLUMN reading_start_time TIME,
ADD COLUMN reading_end_time TIME,
ADD COLUMN admin_start_time TIME,
ADD COLUMN admin_end_time TIME,
ADD COLUMN personal_start_time TIME,
ADD COLUMN personal_end_time TIME;

UPDATE user_preferences
SET
    workout_start_time = '17:00:00',
    workout_end_time = '21:00:00',
    reading_start_time = '21:00:00',
    reading_end_time = '23:59:00',
    admin_start_time = '13:00:00',
    admin_end_time = '17:00:00',
    personal_start_time = '18:00:00',
    personal_end_time = '22:00:00',
    updated_at = NOW();

