package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

const dbFile = "data.json"

var mu sync.Mutex

func LoadDatabase() (*Database, error) {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return &Database{
			Projects: []Project{},
			Coaches:  []Coach{},
			Bookings: []Booking{},
		}, nil
	}

	data, err := os.ReadFile(dbFile)
	if err != nil {
		return nil, fmt.Errorf("读取数据库失败: %w", err)
	}

	var db Database
	if err := json.Unmarshal(data, &db); err != nil {
		return nil, fmt.Errorf("解析数据库失败: %w", err)
	}

	return &db, nil
}

func SaveDatabase(db *Database) error {
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化数据库失败: %w", err)
	}

	if err := os.WriteFile(dbFile, data, 0644); err != nil {
		return fmt.Errorf("写入数据库失败: %w", err)
	}

	return nil
}

func Transaction(fn func(*Database) error) error {
	mu.Lock()
	defer mu.Unlock()

	db, err := LoadDatabase()
	if err != nil {
		return err
	}

	if err := fn(db); err != nil {
		return err
	}

	return SaveDatabase(db)
}

func (db *Database) GetProjectByID(id string) (*Project, bool) {
	for i := range db.Projects {
		if db.Projects[i].ID == id {
			return &db.Projects[i], true
		}
	}
	return nil, false
}

func (db *Database) GetCoachByID(id string) (*Coach, bool) {
	for i := range db.Coaches {
		if db.Coaches[i].ID == id {
			return &db.Coaches[i], true
		}
	}
	return nil, false
}

func (c *Coach) HasCoachCert(projectType ProjectType) bool {
	for _, cert := range c.Certified {
		if CoachCert(projectType) == cert {
			return true
		}
	}
	return false
}

func (db *Database) CheckProjectConflict(projectID, date, timeStr string, duration int) bool {
	startTime, err := parseDateTime(date, timeStr)
	if err != nil {
		return true
	}
	endTime := startTime.Add(time.Duration(duration) * time.Minute)

	for _, booking := range db.Bookings {
		if booking.ProjectID != projectID || booking.Date != date {
			continue
		}

		project, exists := db.GetProjectByID(booking.ProjectID)
		if !exists {
			continue
		}

		bStartTime, err := parseDateTime(booking.Date, booking.Time)
		if err != nil {
			continue
		}
		bEndTime := bStartTime.Add(time.Duration(project.Duration) * time.Minute)

		if timeOverlap(startTime, endTime, bStartTime, bEndTime) {
			return true
		}
	}
	return false
}

func (db *Database) CheckCoachConflict(coachID, date, timeStr string, duration int) bool {
	startTime, err := parseDateTime(date, timeStr)
	if err != nil {
		return true
	}
	endTime := startTime.Add(time.Duration(duration) * time.Minute)

	for _, booking := range db.Bookings {
		if booking.CoachID != coachID || booking.Date != date {
			continue
		}

		project, exists := db.GetProjectByID(booking.ProjectID)
		if !exists {
			continue
		}

		bStartTime, err := parseDateTime(booking.Date, booking.Time)
		if err != nil {
			continue
		}
		bEndTime := bStartTime.Add(time.Duration(project.Duration) * time.Minute)

		if timeOverlap(startTime, endTime, bStartTime, bEndTime) {
			return true
		}
	}
	return false
}

func parseDateTime(date, timeStr string) (time.Time, error) {
	return time.ParseInLocation("2006-01-02 15:04", date+" "+timeStr, time.Local)
}

func timeOverlap(start1, end1, start2, end2 time.Time) bool {
	return start1.Before(end2) && end1.After(start2)
}
