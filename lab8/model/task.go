package model

import "time"

// VideoTask — повідомлення завдання на обробку відео (JSON у черзі).
type VideoTask struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	Resolution string    `json:"resolution"`
	CreatedAt  time.Time `json:"created_at"`
}

// SupportedResolutions — дозволені значення resolution.
var SupportedResolutions = map[string]bool{
	"360p":  true,
	"480p":  true,
	"720p":  true,
	"1080p": true,
}
