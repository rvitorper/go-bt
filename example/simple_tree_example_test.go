package example

import (
	"context"
	"github.com/rvitorper/go-bt/composite"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
	"time"
)

type WorkerState struct {
	IsConnected  bool
	PendingTasks int
}

func BuildWorkerTree(cancel context.CancelFunc) core.Command[WorkerState] {
	return composite.NewSelector(
		composite.NewSequence(
			composite.NewSelector(
				leaf.NewCondition(func(blackboard *WorkerState) bool {
					// Assert connected
					// Here you'd check whether the connection is valid, etc.
					return blackboard.IsConnected
				}),
				leaf.NewAction(func(ctx *core.BTContext[WorkerState]) int {
					// Make a network connection
					// Here you'd actually connect to a database
					ctx.Blackboard.IsConnected = true
					return 1
				}),
			),
			leaf.NewAction(func(ctx *core.BTContext[WorkerState]) int {
				// Process Tasks if connected
				if ctx.Blackboard.PendingTasks <= 0 {
					cancel()
					return 1
				}
				ctx.Blackboard.PendingTasks--
				return 1
			}),
		),
	)
}

func TestSimpleTree_Run(t *testing.T) {
	state := &WorkerState{IsConnected: false, PendingTasks: 2}

	// Initialize the context with a global cancellation token
	ctx, cancel := context.WithCancel(context.Background())
	btCtx := core.NewBTContext(ctx, state)
	tree := BuildWorkerTree(cancel)

	// Create a Supervisor that ticks every 100ms
	supervisor := core.NewSupervisor(tree, 100*time.Millisecond, func(err any) {
		println("Tree panicked, safely recovered:", err)
	})

	// Start the daemon in the background
	wg := supervisor.Start(btCtx)

	// Wait for the global context to be cancelled
	wg.Wait()
}
