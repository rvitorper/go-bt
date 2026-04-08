package composite

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
	"time"
)

type RetryTestBlackboard struct {
	Count int
}

func TestRetry_RunShouldYieldWhenTheChildFails(t *testing.T) {
	retry := NewRetry[RetryTestBlackboard](
		leaf.NewAction[RetryTestBlackboard](func(ctx *core.BTContext[RetryTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}), 1*time.Microsecond, 3,
	)
	blackboard := &RetryTestBlackboard{}
	code := retry.Run(core.NewBTContext[RetryTestBlackboard](context.Background(), blackboard))
	if blackboard.Count != 1 {
		t.Log("Retry didn't run")
		t.Fail()
	}
	if code != 0 {
		t.Log("Retry didn't yield")
		t.Fail()
	}
}

func TestRetry_RunShouldReturnFailureWhenTheChildFailsTooManyTimes(t *testing.T) {
	retry := NewRetry[RetryTestBlackboard](
		leaf.NewAction[RetryTestBlackboard](func(ctx *core.BTContext[RetryTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}), 1*time.Microsecond, 3,
	)
	blackboard := &RetryTestBlackboard{}
	code := 1
	ctx := core.NewBTContext[RetryTestBlackboard](context.Background(), blackboard)
	for {
		code = retry.Run(ctx)
		if code != 0 {
			break
		}
	}
	if blackboard.Count != 4 {
		t.Log("Retry didn't run enough times")
		t.Fail()
	}
	if code != -1 {
		t.Log("Retry didn't fail")
		t.Fail()
	}
	if _, exists := ctx.RetryState[retry]; exists {
		t.Log("Retry state was not removed")
		t.Fail()
	}
	if _, exists := ctx.RetryTimeState[retry]; exists {
		t.Log("Retry state was not removed")
		t.Fail()
	}
}

func TestRetry_RunShouldReturnSuccessWhenTheChildEventuallyReturnsSuccess(t *testing.T) {
	retry := NewRetry[RetryTestBlackboard](
		leaf.NewAction[RetryTestBlackboard](func(ctx *core.BTContext[RetryTestBlackboard]) int {
			ctx.Blackboard.Count++
			if ctx.Blackboard.Count > 1 {
				return 1
			}
			return -1
		}), 1*time.Microsecond, 3,
	)
	blackboard := &RetryTestBlackboard{}
	code := -1
	ctx := core.NewBTContext[RetryTestBlackboard](context.Background(), blackboard)
	for {
		code = retry.Run(ctx)
		if code != 0 {
			break
		}
	}
	if blackboard.Count != 2 {
		t.Log("Retry didn't run enough times")
		t.Fail()
	}
	if code != 1 {
		t.Log("Retry didn't fail")
		t.Fail()
	}
	if _, exists := ctx.RetryState[retry]; exists {
		t.Log("Retry state was not removed")
		t.Fail()
	}
	if _, exists := ctx.RetryTimeState[retry]; exists {
		t.Log("Retry state was not removed")
		t.Fail()
	}
}

func TestRetry_RunShouldYieldWhenEnoughTimeHasntPassed(t *testing.T) {
	retry := NewRetry[RetryTestBlackboard](
		leaf.NewAction[RetryTestBlackboard](func(ctx *core.BTContext[RetryTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}), 1*time.Minute, 3,
	)
	blackboard := &RetryTestBlackboard{}
	now := time.Now()
	ctx := core.NewBTContext[RetryTestBlackboard](context.Background(), blackboard)
	ctx.Now = func() time.Time {
		return now
	}
	code := retry.Run(ctx)
	if code != 0 {
		t.Log("Retry didn't yield")
		t.Fail()
	}
	if blackboard.Count != 1 {
		t.Log("Retry didn't run")
		t.Fail()
	}
	ctx.Now = func() time.Time {
		return now.Add(1 * time.Second)
	}
	code = retry.Run(ctx)
	if code != 0 {
		t.Log("Retry didn't yield")
		t.Fail()
	}
	if blackboard.Count != 1 {
		t.Log("Retry ran when it shouldn't have")
		t.Fail()
	}
}

func TestRetry_RunShouldYieldWhenTheChildYields(t *testing.T) {
	retry := NewRetry[RetryTestBlackboard](
		leaf.NewAction[RetryTestBlackboard](func(ctx *core.BTContext[RetryTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 0
		}), 1*time.Microsecond, 3,
	)
	blackboard := &RetryTestBlackboard{}
	code := retry.Run(core.NewBTContext[RetryTestBlackboard](context.Background(), blackboard))
	if blackboard.Count != 1 {
		t.Log("Retry didn't run")
		t.Fail()
	}
	if code != 0 {
		t.Log("Retry didn't yield")
		t.Fail()
	}
}
