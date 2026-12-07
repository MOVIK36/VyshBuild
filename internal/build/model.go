package build

import (
	"os"
	"regexp"
	"time"
)

const MaxFile = 4 << 20

var validID = regexp.MustCompile("^[a-f0-9]{32}$")

func ValidID(id string) bool { return validID.MatchString(id) }

type Submission struct {
	ID         string    `json:"id"`
	Student    string    `json:"student"`
	Assignment string    `json:"assignment"`
	Filename   string    `json:"filename"`
	Created    time.Time `json:"created_at"`
}

type Report struct {
	Submission
	Status  string `json:"status"`
	Success bool   `json:"success"`
	Details string `json:"details"`
}

func Env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
