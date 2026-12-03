package copy

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"goth/internal/models"
	repo "goth/internal/repositories/fs"
)

type fakeFS struct {
	mu      sync.Mutex
	started chan string
	release chan struct{}
	fail    error
	count   int
}

func (f *fakeFS) ListFolders(string) ([]models.Folder, error) {
	return nil, nil
}

func (f *fakeFS) FolderStatus(string, string) (string, error) {
	return "", nil
}

func (f *fakeFS) SetFolderStatus(string, string, string) error {
	return nil
}

func (f *fakeFS) CopyFolder(ctx context.Context, _, _, name string, onProgress repo.ProgressFunc) (int64, error) {
	f.mu.Lock()
	f.count++
	f.mu.Unlock()

	if f.fail != nil {
		return 0, f.fail
	}

	if f.started != nil {
		f.started <- name
	}
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	if onProgress != nil {
		onProgress(10, 10)
	}
	return 10, nil
}

func (f *fakeFS) copies() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.count
}

func TestQueueDedupeAndRequeue(t *testing.T) {
	filesystem := &fakeFS{started: make(chan string, 4), release: make(chan struct{})}
	svc := NewWithFS(filesystem)
	defer svc.Close()

	if err := svc.Enqueue("main", "src", "dest", "foo"); err != nil {
		t.Fatal(err)
	}
	waitStarted(t, filesystem)

	if err := svc.Enqueue("main", "src", "dest", "foo"); !errors.Is(err, ErrAlreadyQueued) {
		t.Fatalf("expected duplicate rejection, got %v", err)
	}

	close(filesystem.release)
	waitQueueEmpty(t, svc)

	if err := svc.Enqueue("main", "src", "dest", "foo"); err != nil {
		t.Fatal(err)
	}
	waitQueueEmpty(t, svc)

	if got := filesystem.copies(); got != 2 {
		t.Fatalf("expected 2 copies, got %d", got)
	}
}

func TestCancelQueuedAndRunning(t *testing.T) {
	filesystem := &fakeFS{started: make(chan string, 4), release: make(chan struct{})}
	svc := NewWithFS(filesystem)
	defer svc.Close()

	if err := svc.Enqueue("main", "src", "dest", "first"); err != nil {
		t.Fatal(err)
	}
	waitStarted(t, filesystem)

	if err := svc.Enqueue("main", "src", "dest", "second"); err != nil {
		t.Fatal(err)
	}
	second := waitJob(t, svc, "second")
	if err := svc.Cancel(second.ID); err != nil {
		t.Fatal(err)
	}
	waitJobGone(t, svc, "second")

	first := waitJob(t, svc, "first")
	if err := svc.Cancel(first.ID); err != nil {
		t.Fatal(err)
	}
	waitJobGone(t, svc, "first")
	close(filesystem.release)

	if got := filesystem.copies(); got != 1 {
		t.Fatalf("expected only the running copy to start, got %d", got)
	}
}

func TestErrorKeptUntilDismissed(t *testing.T) {
	filesystem := &fakeFS{fail: errors.New("boom")}
	svc := NewWithFS(filesystem)
	defer svc.Close()

	if err := svc.Enqueue("main", "src", "dest", "foo"); err != nil {
		t.Fatal(err)
	}
	job := waitStatus(t, svc, "foo", models.StatusError)
	if job.Error != "boom" {
		t.Fatalf("unexpected error message: %q", job.Error)
	}

	if err := svc.Enqueue("main", "src", "dest", "foo"); err != nil {
		t.Fatal(err)
	}
	job = waitStatus(t, svc, "foo", models.StatusError)

	if err := svc.Cancel(job.ID); err != nil {
		t.Fatal(err)
	}
	waitQueueEmpty(t, svc)
}

func TestSubscribeReceivesUpdates(t *testing.T) {
	filesystem := &fakeFS{started: make(chan string, 4), release: make(chan struct{})}
	svc := NewWithFS(filesystem)
	defer svc.Close()

	updates, unsubscribe := svc.Subscribe()
	defer unsubscribe()

	select {
	case initial := <-updates:
		if len(initial.Jobs) != 0 {
			t.Fatalf("expected empty initial snapshot, got %+v", initial.Jobs)
		}
	case <-time.After(time.Second):
		t.Fatal("no initial snapshot")
	}

	if err := svc.Enqueue("main", "src", "dest", "foo"); err != nil {
		t.Fatal(err)
	}
	select {
	case update := <-updates:
		if len(update.Jobs) != 1 || update.Jobs[0].Name != "foo" {
			t.Fatalf("unexpected update: %+v", update)
		}
	case <-time.After(time.Second):
		t.Fatal("no queue update")
	}

	close(filesystem.release)
	waitQueueEmpty(t, svc)
}

func TestPairsShareQueue(t *testing.T) {
	filesystem := &fakeFS{started: make(chan string, 8), release: make(chan struct{})}
	svc := NewWithFS(filesystem)
	defer svc.Close()

	if err := svc.Enqueue("main", "src1", "dest1", "shared"); err != nil {
		t.Fatal(err)
	}
	waitStarted(t, filesystem)

	if err := svc.Enqueue("mini", "src2", "dest2", "shared"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Enqueue("main", "src1", "dest1", "other"); err != nil {
		t.Fatal(err)
	}

	// same pair+name is rejected while queued/running
	if err := svc.Enqueue("mini", "src2", "dest2", "shared"); !errors.Is(err, ErrAlreadyQueued) {
		t.Fatalf("expected duplicate rejection, got %v", err)
	}

	// shared queue, pair-tagged jobs with their own roots
	jobs := svc.Snapshot().Jobs
	if len(jobs) != 3 {
		t.Fatalf("unexpected jobs: %+v", jobs)
	}
	if jobs[0].Pair != "main" || jobs[0].Name != "shared" || jobs[0].SrcRoot != "src1" || jobs[0].DestRoot != "dest1" {
		t.Fatalf("unexpected first job: %+v", jobs[0])
	}
	if jobs[1].Pair != "mini" || jobs[1].Name != "shared" || jobs[1].SrcRoot != "src2" || jobs[1].DestRoot != "dest2" {
		t.Fatalf("unexpected second job: %+v", jobs[1])
	}

	close(filesystem.release)
	waitQueueEmpty(t, svc)

	if got := filesystem.copies(); got != 3 {
		t.Fatalf("expected 3 copies, got %d", got)
	}
}

func waitStarted(t *testing.T, filesystem *fakeFS) {
	t.Helper()
	select {
	case <-filesystem.started:
	case <-time.After(time.Second):
		t.Fatal("copy did not start")
	}
}

func waitJob(t *testing.T, svc Service, name string) models.CopyJob {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		for _, job := range svc.Snapshot().Jobs {
			if job.Name == name {
				return job
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("job %q not found", name)
	return models.CopyJob{}
}

func waitJobGone(t *testing.T, svc Service, name string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		found := false
		for _, job := range svc.Snapshot().Jobs {
			if job.Name == name {
				found = true
			}
		}
		if !found {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("job %q still present: %+v", name, svc.Snapshot().Jobs)
}

func waitStatus(t *testing.T, svc Service, name string, status models.CopyStatus) models.CopyJob {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		for _, job := range svc.Snapshot().Jobs {
			if job.Name == name && job.Status == status {
				return job
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("job %q never reached %s: %+v", name, status, svc.Snapshot().Jobs)
	return models.CopyJob{}
}

func waitQueueEmpty(t *testing.T, svc Service) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if len(svc.Snapshot().Jobs) == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("queue never emptied: %+v", svc.Snapshot().Jobs)
}

func TestQueueFull(t *testing.T) {
	filesystem := &fakeFS{started: make(chan string, maxQueuedJobs+2), release: make(chan struct{})}
	svc := NewWithFS(filesystem)
	defer svc.Close()

	if err := svc.Enqueue("main", "src", "dest", "running"); err != nil {
		t.Fatal(err)
	}
	waitStarted(t, filesystem)

	for i := 0; i < maxQueuedJobs-1; i++ {
		if err := svc.Enqueue("main", "src", "dest", fmt.Sprintf("job-%d", i)); err != nil {
			t.Fatalf("enqueue %d failed: %v", i, err)
		}
	}
	if err := svc.Enqueue("main", "src", "dest", "overflow"); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("expected queue full, got %v", err)
	}

	close(filesystem.release)
	waitQueueEmpty(t, svc)
}
