-- +goose Up
UPDATE student_sessions
SET client_type = 'app'
WHERE id IN (
    SELECT id FROM (
        SELECT s.id
        FROM student_sessions s
        WHERE s.client_type <> 'app'
          AND (
            LOWER(COALESCE(s.device_name, '')) LIKE '%minar academy%'
            OR LOWER(COALESCE(s.device_name, '')) LIKE '%mobile app%'
            OR LOWER(COALESCE(s.device_name, '')) LIKE '%android app%'
            OR LOWER(COALESCE(s.device_name, '')) LIKE '%ios app%'
            OR LOWER(COALESCE(s.user_agent, '')) LIKE '%okhttp%'
            OR LOWER(COALESCE(s.user_agent, '')) LIKE '%expo%'
            OR LOWER(COALESCE(s.user_agent, '')) LIKE '%cfnetwork%'
            OR LOWER(COALESCE(s.user_agent, '')) LIKE '%dalvik%'
            OR LOWER(COALESCE(s.user_agent, '')) LIKE '%reactnative%'
            OR LOWER(COALESCE(s.user_agent, '')) LIKE '%minaracademy%'
          )
          AND NOT EXISTS (
            SELECT 1
            FROM student_sessions a
            WHERE a.student_id = s.student_id
              AND a.client_type = 'app'
              AND a.id <> s.id
          )
    ) AS app_sessions
);

-- +goose Down
SELECT 1;
