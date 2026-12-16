package jobs

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestWorker_recoversJobThatBecomesOrphanedAfterStartup(t *testing.T) {
	db := testDB(t)
	store := NewStore(db)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	id, err := Enqueue(ctx, store, Options{Kind: "Recover"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.TouchWorker(ctx, WorkerPulse{ID: "previous"}); err != nil {
		t.Fatal(err)
	}
	if job, err := store.ClaimFor(ctx, DefaultQueue, "previous"); err != nil || job == nil {
		t.Fatalf("previous claim: %+v, %v", job, err)
	}

	reg := NewRegistry()
	reg.Register("Recover", func(context.Context, []byte) error { return nil })
	worker := NewWorker(WorkerConfig{
		Store: store, Registry: reg, PollInterval: 5 * time.Millisecond, SchedulerInterval: 10 * time.Millisecond,
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = worker.Run(ctx)
	}()
	t.Cleanup(func() { cancel(); <-done })

	awaitWorkerCondition(t, func() bool {
		live, err := store.ListLiveWorkers(ctx, DefaultWorkerStale)
		if err != nil {
			t.Fatal(err)
		}
		return len(live) == 2
	}, "new worker did not start while previous heartbeat was live")
	if _, err := db.ExecContext(ctx, "UPDATE job_workers SET heartbeat_at = datetime('now', '-1 minute') WHERE id = 'previous'"); err != nil {
		t.Fatal(err)
	}
	awaitWorkerCondition(t, func() bool {
		record, err := store.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return record.Status == StatusFinished && record.Attempts == 2
	}, "job was not recovered after the previous heartbeat expired")
}

func TestWorker_staleAttemptCannotUpdateNewClaim(t *testing.T) {
	for _, tc := range []struct {
		name        string
		maxAttempts int
		err         error
	}{
		{name: "successful handler", maxAttempts: 3},
		{name: "failed handler", maxAttempts: 3, err: errTestFail},
		{name: "manual retry resets attempts", maxAttempts: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore(testDB(t))
			ctx := context.Background()
			id, err := Enqueue(ctx, store, Options{Kind: "Recover", MaxAttempts: tc.maxAttempts})
			if err != nil {
				t.Fatal(err)
			}

			wantAttempts := 2
			if tc.maxAttempts == 1 {
				wantAttempts = 1
			}
			reclaim := func() error {
				if n, err := store.RequeueOrphaned(ctx, DefaultWorkerStale); err != nil || n != 1 {
					return fmt.Errorf("requeue: %d, %v", n, err)
				}
				if tc.maxAttempts == 1 {
					if err := store.RetryFailed(ctx, id); err != nil {
						return err
					}
				}
				// A manual retry can reuse both the worker ID and the attempt number.
				job, err := store.ClaimFor(ctx, DefaultQueue, "worker")
				if err != nil || job == nil || job.Attempts != wantAttempts {
					return fmt.Errorf("new claim: %+v, %v", job, err)
				}
				return nil
			}
			var reclaimErr error
			reg := NewRegistry()
			reg.Register("Recover", func(context.Context, []byte) error {
				reclaimErr = reclaim()
				return tc.err
			})
			worker := NewWorker(WorkerConfig{Store: store, Registry: reg})
			worker.id = "worker"
			if err := worker.pollOnce(ctx); err != nil {
				t.Fatal(err)
			}
			if reclaimErr != nil {
				t.Fatal(reclaimErr)
			}

			record, err := store.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if record.Status != StatusRunning || record.WorkerID != "worker" || record.Attempts != wantAttempts {
				t.Fatalf("old attempt overwrote active claim: %+v", record)
			}
		})
	}
}

func awaitWorkerCondition(t *testing.T, condition func() bool, failure string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal(failure)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
