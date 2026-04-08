package leaf

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"testing"
	"time"
)

func TestSleep_RunShouldYield(t *testing.T) {
	sleep := NewSleep[int](time.Minute * 1)
	blackboard := 0
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := sleep.Run(ctx)
	if code != 0 {
		t.Log("Sleep failed to yield")
		t.Fail()
	}
}

func TestSleep_RunShouldYieldWhenExecutingBeforeTheTimeoutPasses(t *testing.T) {
	sleep := NewSleep[int](time.Minute * 1)
	blackboard := 0
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	now := time.Now()
	ctx.Now = func() time.Time {
		return now
	}
	code := sleep.Run(ctx)
	if code != 0 {
		t.Log("Sleep failed to yield")
		t.Fail()
	}
	ctx.Now = func() time.Time {
		return now.Add(time.Second * 30)
	}
	code = sleep.Run(ctx)
	if code != 0 {
		t.Log("Sleep failed to yield a second time")
		t.Fail()
	}
}

func TestSleep_RunShouldReturnSuccessAfterTheTimeoutPasses(t *testing.T) {
	sleep := NewSleep[int](time.Minute * 1)
	blackboard := 0
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	now := time.Now()
	ctx.Now = func() time.Time {
		return now
	}
	code := sleep.Run(ctx)
	if code != 0 {
		t.Log("Sleep failed to yield")
		t.Fail()
	}
	ctx.Now = func() time.Time {
		return now.Add(time.Minute * 2)
	}
	code = sleep.Run(ctx)
	if code != 1 {
		t.Log("Sleep failed to return success")
		t.Fail()
	}
	if _, exists := ctx.SleepState[sleep]; exists {
		t.Log("Sleep state was not removed")
		t.Fail()
	}
}
