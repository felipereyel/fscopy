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
	fail    error
	count   int
}

func (f *fakeFS) ListFolders(string) ([]models.Folder, error) {
	return nil, nil
}

func (f *fakeFS) CopyFolder(ctx context.Context, _, _, name string, _ time.Duration, onProgress repo.ProgressFunc) (int64, error) {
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
	waitQueueEmpty(t, svc)

	if err := svc.Enqueue("foo"); err != nil {
		t.Fatal(err)
	}
	waitQueueEmpty(t, svc)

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
	svc := NewWithFS("src", "dest", 0, filesystem)
	defer svc.Close()

	if err := svc.Enqueue("foo"); err != nil {
		t.Fatal(err)
	}
	job := waitStatus(t, svc, "foo", models.StatusError)
	if job.Error != "boom" {
		t.Fatalf("unexpected error message: %q", job.Error)
	}

	if err := svc.Enqueue("foo"); err != nil {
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
	waitQueueEmpty(t, svc)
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
