package main

import "time"

type ProjectType string

const (
	TypeHighAltitude ProjectType = "高空"
	TypeGround       ProjectType = "地面"
	TypeWater        ProjectType = "水上"
	TypeIndoor       ProjectType = "室内"
)

func (pt ProjectType) IsValid() bool {
	switch pt {
	case TypeHighAltitude, TypeGround, TypeWater, TypeIndoor:
		return true
	}
	return false
}

type CoachCert ProjectType

func (cc CoachCert) IsValid() bool {
	switch cc {
	case CoachCert(TypeHighAltitude), CoachCert(TypeGround), CoachCert(TypeWater), CoachCert(TypeIndoor):
		return true
	}
	return false
}

type Project struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Type     ProjectType `json:"type"`
	Capacity int         `json:"capacity"`
	Duration int         `json:"duration"`
}

type Coach struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Phone     string      `json:"phone"`
	Certified []CoachCert `json:"certified"`
}

type Booking struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Group     string    `json:"group"`
	Contact   string    `json:"contact"`
	Date      string    `json:"date"`
	Time      string    `json:"time"`
	CoachID   string    `json:"coach_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Database struct {
	Projects []Project `json:"projects"`
	Coaches  []Coach   `json:"coaches"`
	Bookings []Booking `json:"bookings"`
}
