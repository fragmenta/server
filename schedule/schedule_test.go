package schedule

import (
	"sync/atomic"
	"testing"
	"time"
)

// testContext is a Context which counts the messages logged
type testContext struct {
	logs atomic.Int64
}

func (c *testContext) Config(key string) string     { return "" }
func (c *testContext) Production() bool             { return true }
func (c *testContext) Set(key string, data any)     {}
func (c *testContext) Get(key string) any           { return nil }
func (c *testContext) Log(message string)           { c.logs.Add(1) }
func (c *testContext) Logf(format string, v ...any) { c.logs.Add(1) }

// TestAtPast tests that a time in the past without an interval above 0
// is refused, as it used to loop forever.
func TestAtPast(t *testing.T) {
	past := time.Now().UTC().Add(-time.Hour)

	for _, interval := range []time.Duration{0, -time.Second} {
		var calls atomic.Int64
		c := &testContext{}
		done := make(chan chan struct{})
		go func() {
			done <- At(func(Context) { calls.Add(1) }, c, past, interval)
		}()

		select {
		case task := <-done:
			// The task returned can be closed as usual
			close(task)
		case <-time.After(2 * time.Second):
			t.Fatalf("At did not return for time in past with interval:%s", interval)
		}

		time.Sleep(20 * time.Millisecond)
		if calls.Load() != 0 {
			t.Errorf("At called action for time in past with interval:%s", interval)
		}
		if c.logs.Load() != 1 {
			t.Errorf("At did not log refusal for interval:%s", interval)
		}
	}
}

// TestAt tests that actions are called once without an interval,
// and repeatedly with one, including for a time in the past.
func TestAt(t *testing.T) {
	c := &testContext{}

	// A time in the future without an interval is called once
	var once atomic.Int64
	task := At(func(Context) { once.Add(1) }, c, time.Now().UTC().Add(20*time.Millisecond), 0)
	time.Sleep(150 * time.Millisecond)
	close(task)
	if once.Load() != 1 {
		t.Errorf("At called action %d times without interval, want 1", once.Load())
	}

	// A time in the past with an interval is moved forward and called repeatedly
	var repeat atomic.Int64
	task = At(func(Context) { repeat.Add(1) }, c, time.Now().UTC().Add(-time.Hour), 20*time.Millisecond)
	time.Sleep(150 * time.Millisecond)
	close(task)
	if repeat.Load() < 2 {
		t.Errorf("At called action %d times with interval, want at least 2", repeat.Load())
	}
}
