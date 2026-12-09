package rest

import "time"

type CronJob struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	SessionID   string     `json:"sessionId"`
	Prompt      string     `json:"prompt"`
	CronExpr    string     `json:"cronExpr"`
	Status      string     `json:"status"`
	NextRunTime *time.Time `json:"nextRunTime"`
	LastRunTime *time.Time `json:"lastRunTime"`
}

// List cronjobs of a session
const (
	ListCronJobsEndpoint = "/api/v1/sessions/:id/cronjobs"
	ListCronJobsMethod   = GET
)

type ListCronJobsResponse struct {
	CronJobs []*CronJob `json:"cronjobs"`
}

// Delete a cronjob
const (
	DeleteCronJobEndpoint = "/api/v1/cronjobs/:id"
	DeleteCronJobMethod   = DELETE
)
