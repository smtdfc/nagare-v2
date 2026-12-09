package cronjob

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/pkgs/logger"
)

var cronParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)

type Manager struct {
	logger      *logger.Logger
	cronJobRepo *repositories.CronJobRepository
}

func (m *Manager) logError(message string, args ...any) {
	if m.logger == nil {
		return
	}
	m.logger.Error(message, args...)
}

func (m *Manager) Create(ctx context.Context, sessionID, name, prompt, cronExpr string) (*domains.CronJob, error) {
	sessionID = strings.TrimSpace(sessionID)
	name = strings.TrimSpace(name)
	prompt = strings.TrimSpace(prompt)
	cronExpr = strings.TrimSpace(cronExpr)

	switch {
	case sessionID == "":
		return nil, apperrors.ErrCronJobSessionMissing
	case name == "":
		return nil, apperrors.ErrCronJobNameEmpty
	case prompt == "":
		return nil, apperrors.ErrCronJobPromptEmpty
	}

	schedule, err := cronParser.Parse(cronExpr)
	if err != nil {
		m.logError("parse cron expression failed", "err", err, "cron_expr", cronExpr)
		return nil, apperrors.ErrCronJobExpressionInvalid
	}

	nextRun := schedule.Next(time.Now())
	job := &domains.CronJob{
		Name:        name,
		SessionID:   sessionID,
		Prompt:      prompt,
		CronExpr:    cronExpr,
		IsActive:    true,
		NextRunTime: &nextRun,
	}
	if err := m.cronJobRepo.Create(ctx, job); err != nil {
		m.logError("create cronjob failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrCreateCronJobFailed
	}

	return job, nil
}

func (m *Manager) ListBySession(ctx context.Context, sessionID string) ([]*domains.CronJob, error) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil, apperrors.ErrCronJobSessionMissing
	}

	jobs, err := m.cronJobRepo.ListBySession(ctx, sessionID)
	if err != nil {
		m.logError("list cronjobs failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrListCronJobsFailed
	}

	return jobs, nil
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	if err := m.cronJobRepo.Delete(ctx, id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrCronJobNotFound
		}
		m.logError("delete cronjob failed", "err", err, "cronjob_id", id)
		return apperrors.ErrDeleteCronJobFailed
	}

	return nil
}

func (m *Manager) Due(ctx context.Context, at time.Time) ([]*domains.CronJob, error) {
	jobs, err := m.cronJobRepo.ListDue(ctx, at)
	if err != nil {
		m.logError("list due cronjobs failed", "err", err)
		return nil, apperrors.ErrListCronJobsFailed
	}

	return jobs, nil
}

func (m *Manager) Advance(ctx context.Context, job *domains.CronJob, now time.Time) error {
	schedule, err := cronParser.Parse(job.CronExpr)
	if err != nil {
		m.logError("parse cron expression failed", "err", err, "cron_expr", job.CronExpr)
		return apperrors.ErrCronJobExpressionInvalid
	}

	nextRun := schedule.Next(now)
	job.NextRunTime = &nextRun
	job.LastRunTime = &now

	if err := m.cronJobRepo.Update(ctx, job); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrCronJobNotFound
		}
		m.logError("advance cronjob failed", "err", err, "cronjob_id", job.ID)
		return apperrors.ErrAdvanceCronJobFailed
	}

	return nil
}

// @Injectable
func NewCronJobManager(logger *logger.Logger, cronJobRepo *repositories.CronJobRepository) *Manager {
	return &Manager{
		logger:      logger,
		cronJobRepo: cronJobRepo,
	}
}
