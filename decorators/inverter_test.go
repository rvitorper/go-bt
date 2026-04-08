package decorators

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
)

func TestInverter_RunShouldInvertTheResult(t *testing.T) {
	inv := NewInverter[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		return 1
	}))
	blackboard := 123
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := inv.Run(ctx)
	if code != -1 {
		t.Log("Inverter did not invert the return code")
		t.Fail()
	}
}
