package models

import (
	"encoding/json"
	"os"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestCourseLessonAfterFindCanonicalSchedule(t *testing.T) {
	dsn := os.Getenv("SCHEDULE_TEST_DSN")
	if dsn == "" {
		dsn = "root:@tcp(127.0.0.1:3306)/lurnic_local?charset=utf8mb4&parseTime=True&loc=Local"
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("local MySQL unavailable: %v", err)
	}

	if err := db.Exec("DROP TABLE IF EXISTS tmp_schedule_scan").Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Exec("DROP TABLE IF EXISTS tmp_schedule_scan").Error
	})

	if err := db.Exec(`CREATE TABLE tmp_schedule_scan (
		id INT PRIMARY KEY AUTO_INCREMENT,
		title VARCHAR(50),
		description TEXT NULL,
		lesson_type VARCHAR(20),
		source_type VARCHAR(20),
		source JSON,
		is_published BOOL,
		is_public BOOL,
		is_scheduled BOOL,
		schedule_date DATE NULL,
		schedule_time TIME NULL,
		show_comming_soon BOOL,
		position INT,
		created_at DATETIME,
		updated_at DATETIME,
		chapter_id INT
	)`).Error; err != nil {
		t.Fatal(err)
	}

	if err := db.Exec(`INSERT INTO tmp_schedule_scan
		(title, lesson_type, source_type, source, is_published, is_public, is_scheduled, schedule_date, schedule_time, show_comming_soon, position, chapter_id)
		VALUES
		('L1','video','youtube', '{}', 0, 0, 1, '2026-09-04', '10:05:00', 0, 0, 1),
		('L2','video','youtube', '{}', 0, 0, 1, '2026-09-04', '16:30:00', 0, 1, 1)`).Error; err != nil {
		t.Fatal(err)
	}

	var lessons []CourseLesson
	if err := db.Table("tmp_schedule_scan").Find(&lessons).Error; err != nil {
		t.Fatal(err)
	}
	if len(lessons) != 2 {
		t.Fatalf("expected 2 lessons, got %d", len(lessons))
	}
	for _, lesson := range lessons {
		if lesson.ScheduleDate == nil || *lesson.ScheduleDate != "2026-09-04" {
			t.Fatalf("lesson %d schedule_date = %v, want 2026-09-04", lesson.ID, lesson.ScheduleDate)
		}
	}
	if lessons[0].ScheduleTime == nil || *lessons[0].ScheduleTime != "10:05:00" {
		t.Fatalf("lesson 1 schedule_time = %v", lessons[0].ScheduleTime)
	}
	if lessons[1].ScheduleTime == nil || *lessons[1].ScheduleTime != "16:30:00" {
		t.Fatalf("lesson 2 schedule_time = %v", lessons[1].ScheduleTime)
	}

	payload, err := json.Marshal(lessons)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) == "" {
		t.Fatal("empty json")
	}
}
