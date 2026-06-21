package main

import "time"

type ProjectType string

const (
	TypeHighAltitude ProjectType = "高空"
	TypeGround       ProjectType = "地面"
	TypeWater        ProjectType = "水上"
	TypeIndoor       ProjectType = "室内"
)

var ValidProjectTypes = map[ProjectType]bool{
	TypeHighAltitude: true,
	TypeGround:       true,
	TypeWater:        true,
	TypeIndoor:       true,
}

type CoachCert ProjectType

var ValidCoachCerts = map[CoachCert]bool{
	CoachCert(TypeHighAltitude): true,
	CoachCert(TypeGround):       true,
	CoachCert(TypeWater):        true,
	CoachCert(TypeIndoor):       true,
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
