package vedismm

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPagerFollowsOpaqueCursorAndStops(t *testing.T) {
	seen := make([]*string, 0, 2)
	pages := []Page[map[string]int]{
		{Data: []map[string]int{{"id": 1}}, NextCursor: pointer("opaque+cursor")},
		{Data: []map[string]int{{"id": 2}}},
	}
	pager := NewPager(func(_ context.Context, cursor *string) (Page[map[string]int], error) {
		seen = append(seen, cursor)
		page := pages[0]
		pages = pages[1:]
		return page, nil
	}, nil)

	var ids []int
	for {
		item, ok, err := pager.Next(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		ids = append(ids, item["id"])
	}
	if len(seen) != 2 || seen[0] != nil || seen[1] == nil || *seen[1] != "opaque+cursor" {
		t.Fatalf("seen cursors = %#v", seen)
	}
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
		t.Fatalf("ids = %v", ids)
	}
}

func TestPagerRejectsCursorLoops(t *testing.T) {
	pager := NewPager(func(_ context.Context, cursor *string) (Page[int], error) {
		return Page[int]{Data: []int{1}, NextCursor: pointer("same")}, nil
	}, pointer("same"))
	_, _, err := pager.Next(context.Background())
	var pagination *PaginationError
	if !errors.As(err, &pagination) {
		t.Fatalf("error = %#v", err)
	}
}

func TestWaitForJobHandlesSuccessFailureTimeoutAndCancellation(t *testing.T) {
	jobs := []map[string]any{{"id": "job_1", "status": "queued"}, {"id": "job_1", "status": "succeeded"}}
	clock := time.Unix(1000, 0)
	job, err := WaitForJob(context.Background(), func(context.Context) (map[string]any, error) {
		job := jobs[0]
		jobs = jobs[1:]
		return job, nil
	}, WaitOptions{
		Timeout:      time.Second,
		PollInterval: 100 * time.Millisecond,
		Now:          func() time.Time { return clock },
		Sleeper: func(_ context.Context, duration time.Duration) error {
			clock = clock.Add(duration)
			return nil
		},
	})
	if err != nil || job["status"] != "succeeded" {
		t.Fatalf("job=%#v error=%v", job, err)
	}

	_, err = WaitForJob(context.Background(), func(context.Context) (map[string]any, error) {
		return map[string]any{"id": "job_2", "status": "failed"}, nil
	}, WaitOptions{})
	var failed *JobFailedError
	if !errors.As(err, &failed) {
		t.Fatalf("failure = %#v", err)
	}

	timeoutClock := time.Unix(0, 0)
	_, err = WaitForJob(context.Background(), func(context.Context) (map[string]any, error) {
		return map[string]any{"id": "job_3", "status": "running"}, nil
	}, WaitOptions{
		Timeout:      10 * time.Millisecond,
		PollInterval: 10 * time.Millisecond,
		Now:          func() time.Time { return timeoutClock },
		Sleeper: func(_ context.Context, duration time.Duration) error {
			timeoutClock = timeoutClock.Add(duration)
			return nil
		},
	})
	var timeout *TimeoutError
	if !errors.As(err, &timeout) {
		t.Fatalf("timeout = %#v", err)
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = WaitForJob(cancelled, func(context.Context) (map[string]any, error) {
		return nil, errors.New("must not be called")
	}, WaitOptions{})
	var cancellation *CancelledError
	if !errors.As(err, &cancellation) {
		t.Fatalf("cancellation = %#v", err)
	}
}

func TestIdempotencyKeyIsUUIDV4(t *testing.T) {
	key, err := newIdempotencyKey(strings.NewReader(strings.Repeat("\x00", 16)))
	if err != nil {
		t.Fatal(err)
	}
	if key != "00000000-0000-4000-8000-000000000000" {
		t.Fatalf("key = %q", key)
	}
}

func TestWebhookVerifierUsesRawBytesTimestampAndAtomicReplay(t *testing.T) {
	store := NewMemoryReplayStore(func() time.Time { return time.Unix(1784361600, 0) })
	options := WebhookVerificationOptions{
		Secret:      "whsec_test_vedismm_fixture",
		Timestamp:   "1784361600",
		Signature:   "v1=a2797dd81ea7a742832102bb7f3ec5f95d1d9b5fa9da1098f3a21ac39fab647d",
		Body:        []byte(`{"event":"post.published","id":"evt_fixture_01"}`),
		Tolerance:   5 * time.Minute,
		Now:         time.Unix(1784361600, 0),
		EventID:     "evt_fixture_01",
		ReplayStore: store,
	}
	valid, err := VerifyWebhook(context.Background(), options)
	if err != nil || !valid {
		t.Fatalf("first verification = %v, %v", valid, err)
	}
	valid, err = VerifyWebhook(context.Background(), options)
	if err != nil || valid {
		t.Fatalf("replay verification = %v, %v", valid, err)
	}
	options.EventID = ""
	options.ReplayStore = nil
	options.Body = append(options.Body, '\n')
	valid, err = VerifyWebhook(context.Background(), options)
	if err != nil || valid {
		t.Fatalf("mutated body verification = %v, %v", valid, err)
	}
}

func pointer[T any](value T) *T { return &value }
