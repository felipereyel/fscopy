package copy

import (
	"context"
	"errors"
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
	count   int
}

func (f *fakeFS) ListFolders(string) ([]models.Folder, error) {
	return nil, nil
}

func (f *fakeFS) CopyFolder(ctx context.Context, _, _, name string, _ time.Duration, onProgress repo.ProgressFunc) (int64, error) {
	f.mu.Lock()
	f.count++
	f.mu.Unlock()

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
	svc := NewWithFS("src", "dest", 0, filesystem)
	defer svc.Close()

	if err := svc.Enqueue("foo"); err != nil {
		t.Fatal(err)
	}
	waitStarted(t, filesystem)

	if err := svc.Enqueue("foo"); !errors.Is(err, ErrAlreadyQueued) {
		t.Fatalf("expected duplicate rejection, got %v", err)
	}

	close(filesystem.release)
	waitAllDone(t, svc, 1)

	if err := svc.Enqueue("foo"); err != nil {
		t.Fatal(err)
	}
	waitAllDone(t, svc, 2)

	if got := filesystem.copies(); got != 2 {
		t.Fatalf("expected 2 copies, got %d", got)
	}
}

func TestCancelQueuedAndRunning(t *testing.T) {
	filesystem := &fakeFS{started: make(chan string, 4), release: make(chan struct{})}
	svc := NewWithFS("src", "dest", 0, filesystem)
	defer svc.Close()

	if err := svc.Enqueue("first"); err != nil {
		t.Fatal(err)
	}
	waitStarted(t, filesystem)

	if err := svc.Enqueue("second"); err != nil {
		t.Fatal(err)
	}
	second := waitJob(t, svc, "second")
	if err := svc.Cancel(second.ID); err != nil {
		t.Fatal(err)
	}
	waitStatus(t, svc, second.ID, models.StatusCanceled)

	first := waitJob(t, svc, "first")
	if err := svc.Cancel(first.ID); err != nil {
		t.Fatal(err)
	}
	waitStatus(t, svc, first.ID, models.StatusCanceled)
	close(filesystem.release)

	if got := filesystem.copies(); got != 1 {
		t.Fatalf("expected only the running copy to start, got %d", got)
	}
}

func TestSubscribeReceivesUpdates(t *testing.T) {
	filesystem := &fakeFS{started: make(chan string, 4), release: make(chan struct{})}
	svc := NewWithFS("src", "dest", 0, filesystem)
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

	if err := svc.Enqueue("foo"); err != nil {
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

func waitStatus(t *testing.T, svc Service, id string, status models.CopyStatus) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		for _, job := range svc.Snapshot().Jobs {
			if job.ID == id && job.Status == status {
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("job %s never reached %s: %+v", id, status, svc.Snapshot().Jobs)
}

func waitAllDone(t *testing.T, svc Service, count int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		jobs := svc.Snapshot().Jobs
		if len(jobs) == count {
			done := true
			for _, job := range jobs {
				if job.Status != models.StatusDone {
					done = false
				}
			}
			if done {
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("jobs never finished: %+v", svc.Snapshot().Jobs)
}
