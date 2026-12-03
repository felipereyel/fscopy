package copy

import (
	"context"
	"errors"
	"sync"
	"time"

	"goth/internal/models"
	repo "goth/internal/repositories/fs"
)

var (
	ErrAlreadyQueued = errors.New("folder already in queue")
	ErrNotFound      = errors.New("copy job not found")
	ErrQueueFull     = errors.New("copy queue is full")
)

const maxQueuedJobs = 128

type Service interface {
	Enqueue(pair, srcRoot, destRoot, name string) error
	Cancel(id string) error
	Snapshot() models.QueueSnapshot
	Subscribe() (<-chan models.QueueSnapshot, func())
	Close()
}

type service struct {
	fs repo.FS

	mu        sync.RWMutex
	jobs      []*models.CopyJob
	currentID string
	cancel    context.CancelFunc
	subs      map[chan models.QueueSnapshot]struct{}
	wake      chan struct{}
	done      chan struct{}
}

func New() Service {
	return NewWithFS(repo.New())
}

func NewWithFS(filesystem repo.FS) Service {
	s := &service{
		fs:   filesystem,
		subs: make(map[chan models.QueueSnapshot]struct{}),
		wake: make(chan struct{}, 1),
		done: make(chan struct{}),
	}
	go s.run()
	return s
}

func (s *service) run() {
	for {
		select {
		case <-s.done:
			return
		case <-s.wake:
			for {
				job := s.next()
				if job == nil {
					break
				}
				s.process(job)
			}
		}
	}
}

func (s *service) next() *models.CopyJob {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, job := range s.jobs {
		if job.Status == models.StatusQueued {
			job.Status = models.StatusRunning
			job.BytesCopied = 0
			s.currentID = job.ID
			return job
		}
	}

	s.currentID = ""
	return nil
}

func (s *service) process(job *models.CopyJob) {
	ctx, cancel := context.WithCancel(context.Background())

	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()

	var last time.Time
	_, err := s.fs.CopyFolder(ctx, job.SrcRoot, job.DestRoot, job.Name, func(copied, total int64) {
		s.mu.Lock()
		current := s.find(job.ID)
		if current != nil {
			current.BytesCopied = copied
			current.TotalBytes = total
		}
		var snap models.QueueSnapshot
		now := time.Now()
		if now.Sub(last) >= 100*time.Millisecond || copied == total {
			last = now
			snap = s.snapshotLocked()
		}
		s.mu.Unlock()
		if snap.Jobs != nil {
			s.publish(snap)
		}
	})

	s.mu.Lock()
	current := s.find(job.ID)
	if current != nil {
		switch {
		case err == nil, errors.Is(err, context.Canceled):
			s.removeLocked(job.ID)
		default:
			current.Status = models.StatusError
			current.Error = err.Error()
		}
	}
	s.cancel = nil
	s.currentID = ""
	snap := s.snapshotLocked()
	s.mu.Unlock()
	s.publish(snap)

	cancel()
}

func (s *service) Enqueue(pair, srcRoot, destRoot, name string) error {
	s.mu.Lock()
	if len(s.jobs) >= maxQueuedJobs {
		s.mu.Unlock()
		return ErrQueueFull
	}
	for _, job := range s.jobs {
		if job.Pair == pair && job.Name == name && (job.Status == models.StatusQueued || job.Status == models.StatusRunning) {
			s.mu.Unlock()
			return ErrAlreadyQueued
		}
	}

	kept := s.jobs[:0]
	for _, job := range s.jobs {
		if job.Pair == pair && job.Name == name && job.Status == models.StatusError {
			continue
		}
		kept = append(kept, job)
	}
	s.jobs = append(kept, &models.CopyJob{
		ID:       models.GenerateId(),
		Pair:     pair,
		Name:     name,
		Status:   models.StatusQueued,
		SrcRoot:  srcRoot,
		DestRoot: destRoot,
	})
	snap := s.snapshotLocked()
	s.mu.Unlock()

	s.publish(snap)
	s.notify()
	return nil
}

func (s *service) Cancel(id string) error {
	s.mu.Lock()
	found := false
	var cancel context.CancelFunc
	kept := s.jobs[:0]
	for _, job := range s.jobs {
		if job.ID != id {
			kept = append(kept, job)
			continue
		}
		found = true
		switch job.Status {
		case models.StatusRunning:
			kept = append(kept, job)
			cancel = s.cancel
		}
	}
	s.jobs = kept
	snap := s.snapshotLocked()
	s.mu.Unlock()

	if !found {
		return ErrNotFound
	}
	if cancel != nil {
		cancel()
	}
	s.publish(snap)
	return nil
}

func (s *service) Snapshot() models.QueueSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshotLocked()
}

func (s *service) Subscribe() (<-chan models.QueueSnapshot, func()) {
	ch := make(chan models.QueueSnapshot, 16)

	s.mu.Lock()
	s.subs[ch] = struct{}{}
	ch <- s.snapshotLocked()
	s.mu.Unlock()

	unsubscribe := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, ok := s.subs[ch]; ok {
			delete(s.subs, ch)
			close(ch)
		}
	}

	return ch, unsubscribe
}

func (s *service) Close() {
	select {
	case <-s.done:
		return
	default:
		close(s.done)
	}
}

func (s *service) find(id string) *models.CopyJob {
	for _, job := range s.jobs {
		if job.ID == id {
			return job
		}
	}
	return nil
}

func (s *service) removeLocked(id string) {
	kept := s.jobs[:0]
	for _, job := range s.jobs {
		if job.ID != id {
			kept = append(kept, job)
		}
	}
	s.jobs = kept
}

func (s *service) snapshotLocked() models.QueueSnapshot {
	jobs := make([]models.CopyJob, 0, len(s.jobs))
	var current *models.CopyJob
	for _, job := range s.jobs {
		item := *job
		jobs = append(jobs, item)
		if item.ID == s.currentID {
			current = &item
		}
	}
	return models.QueueSnapshot{Jobs: jobs, Current: current}
}

func (s *service) publish(snap models.QueueSnapshot) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for ch := range s.subs {
		select {
		case ch <- snap:
		default:
		}
	}
}

func (s *service) notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}
