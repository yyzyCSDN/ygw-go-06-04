package mailstatus

import (
	"sort"
	"sync"
	"time"
)

type RetryJob struct {
	MessageID string
	Attempt   int
	DueAt     time.Time
}

type RetryQueue struct {
	mu   sync.Mutex
	jobs []RetryJob
}

func (q *RetryQueue) Schedule(job RetryJob) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs = append(q.jobs, job)
	sort.SliceStable(q.jobs, func(i, j int) bool { return q.jobs[i].DueAt.Before(q.jobs[j].DueAt) })
}

func (q *RetryQueue) Due(now time.Time) []RetryJob {
	q.mu.Lock()
	defer q.mu.Unlock()
	index := 0
	for index < len(q.jobs) && !q.jobs[index].DueAt.After(now) {
		index++
	}
	due := append([]RetryJob(nil), q.jobs[:index]...)
	q.jobs = append([]RetryJob(nil), q.jobs[index:]...)
	return due
}
