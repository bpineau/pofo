package fire

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"testing"
	"time"
)

func ExampleAcquire() {
	release, err := Acquire(context.Background())
	if err != nil {
		panic(err)
	}
	defer release()
	fmt.Println("FIRE computation admitted")
	// Output: FIRE computation admitted
}

func TestAcquireWaitsUntilCancelledOrReleased(t *testing.T) {
	var releases []func()
	for range slotLimit() {
		release, err := Acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, release)
	}
	defer func() {
		for _, release := range releases {
			release()
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := Acquire(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait: %v", err)
	}
	releases[0]()
	releases = releases[1:]
	release, err := Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	release()
	if _, err := Acquire(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired caller admitted: %v", err)
	}
}

func TestAcquireTracksGOMAXPROCS(t *testing.T) {
	prev := runtime.GOMAXPROCS(2)
	defer runtime.GOMAXPROCS(prev)

	r1, err := Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer r1()
	r2, err := Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer r2()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := Acquire(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected wait at GOMAXPROCS=2 (limit 2), got %v", err)
	}

	// Raising GOMAXPROCS opens a third slot dynamically.
	runtime.GOMAXPROCS(6)
	r3, err := Acquire(context.Background())
	if err != nil {
		t.Fatalf("expected slot at GOMAXPROCS=6 (limit 3), got %v", err)
	}
	r3()
}
