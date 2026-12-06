// Author: Lutong.li
package cronjob

import (
	"context"
)

type JobRepository interface {
	Preempt(ctx context.Context) (DoJob, error)
	Release(ctx context.Context, job DoJob) error
	UpdateUtime(ctx context.Context, id int64, NextTime int64) error
	Stop(ctx context.Context, job DoJob) error
}
type PreemptJobRepository struct {
	dao JobDao
}

func (p *PreemptJobRepository) Preempt(ctx context.Context) (DoJob, error) {
	j, err := p.dao.Preempt(ctx)
	if err != nil {
		return DoJob{}, err
	}
	return DoJob{
		Cfg: j.Cfg,
	}, nil
}

func (p *PreemptJobRepository) Release(ctx context.Context, domainjob DoJob) error {
	job := Job{
		Id:  domainjob.Id,
		Cfg: domainjob.Cfg,
	}
	return p.dao.Release(ctx, job)
}

func (p *PreemptJobRepository) UpdateUtime(ctx context.Context, id int64) error {
	return p.dao.UpdateUtime(ctx, id)
}

func (p *PreemptJobRepository) UpdateNextTime(ctx context.Context, id int64, NextTime int64) error {
	return p.dao.UpdateNextTime(ctx, id, NextTime)
}

func (p *PreemptJobRepository) Stop(ctx context.Context, job DoJob) error {
	return p.dao.Stop(ctx, job.Id)
}
