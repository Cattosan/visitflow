package models

type Entity struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Segment string `json:"segment"`
	Region  string `json:"region"`
	Source  string `json:"source"`
}
