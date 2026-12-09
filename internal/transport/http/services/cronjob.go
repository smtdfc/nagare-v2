package services

import (
	"context"

	"github.com/smtdfc/nagare/core/cronjob"
	"github.com/smtdfc/nagare/core/transport/http/mappers"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type CronJobService struct {
	cronJobMgr *cronjob.Manager
	mapper     *mappers.CronJobMapper
}

func (s *CronJobService) ListBySession(ctx context.Context, sessionID string) (*rest.ListCronJobsResponse, error) {
	jobs, err := s.cronJobMgr.ListBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	return &rest.ListCronJobsResponse{CronJobs: s.mapper.ToDtoList(jobs)}, nil
}

func (s *CronJobService) Delete(ctx context.Context, id string) error {
	return s.cronJobMgr.Delete(ctx, id)
}

// @Injectable
func NewCronJobService(cronJobMgr *cronjob.Manager, mapper *mappers.CronJobMapper) *CronJobService {
	return &CronJobService{
		cronJobMgr: cronJobMgr,
		mapper:     mapper,
	}
}
