package models

type Activity struct {
	ID         string `json:"id"`
	EntityID   string `json:"entityId"`
	EntityName string `json:"entityName"`
	EntityType string `json:"entityType"`
	Segment    string `json:"segment"`
	Region     string `json:"region"`
	VisitDate  string `json:"visitDate"`
	Status     string `json:"status"`
	SalesName  string `json:"salesName"`
	CreatedAt  string `json:"createdAt,omitempty"`
	UpdatedAt  string `json:"updatedAt,omitempty"`
}

type ActivitySummary struct {
	Total      int `json:"total"`
	Visited    int `json:"visited"`
	NotVisited int `json:"notVisited"`
}

type CreateActivityRequest struct {
	EntityID  string `json:"entityId"`
	Segment   string `json:"segment"`
	VisitDate string `json:"visitDate"`
	SalesName string `json:"salesName"`
}

type UpdateActivityRequest struct {
	Status    string `json:"status"`
	SalesName string `json:"salesName"`
}
