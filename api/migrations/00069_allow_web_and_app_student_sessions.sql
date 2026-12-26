-- +goose Up
ALTER TABLE student_sessions
ADD COLUMN client_type VARCHAR(16) NOT NULL DEFAULT 'web' AFTER student_id;

UPDATE student_sessions
SET client_type = 'app'
WHERE LOWER(COALESCE(device_name, '')) LIKE 'minar academy on %'
   OR LOWER(COALESCE(user_agent, '')) LIKE '%okhttp%'
   OR LOWER(COALESCE(user_agent, '')) LIKE '%expo%'
   OR LOWER(COALESCE(user_agent, '')) LIKE '%cfnetwork%'
   OR LOWER(COALESCE(user_agent, '')) LIKE '%dalvik%';

ALTER TABLE student_sessions
ADD UNIQUE KEY uq_student_sessions_student_client (student_id, client_type);

ALTER TABLE student_sessions
DROP INDEX uq_student_sessions_student_id;

-- +goose Down
ALTER TABLE student_sessions
ADD UNIQUE KEY uq_student_sessions_student_id (student_id);

ALTER TABLE student_sessions
DROP INDEX uq_student_sessions_student_client;

ALTER TABLE student_sessions
DROP COLUMN client_type;
