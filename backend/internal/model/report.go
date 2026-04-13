package model

import "time"

type ReportListItem struct {
	ApplicationID     string
	ApplicationNumber string
	ClientFullName    string
	Status            string
	Score             int
	RiskCategory      string
	Decision          string
	CreatedAt         time.Time
}

type ReportDetails struct {
	ApplicationID     string
	ApplicationNumber string
	ClientFullName    string
	Status            string
	Score             int
	RiskCategory      string
	Decision          string
	OperatorComment   string
	DecisionTime      *time.Time
	GeneratedAt       time.Time
}
