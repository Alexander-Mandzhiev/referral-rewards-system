package closer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"

	"go.uber.org/zap"

	"referral-rewards-system/pkg/logger"
)

const shutdownTimeout = 5 * time.Second

type Closer struct {
	mu    sync.Mutex
	once  sync.Once
	done  chan struct{}
	funcs []func(context.Context) error
}

var globalCloser = New()

func AddNamed(name string, f func(context.Context) error) {
	globalCloser.AddNamed(name, f)
}

func Add(f ...func(context.Context) error) {
	globalCloser.Add(f...)
}

func CloseAll(ctx context.Context) error {
	return globalCloser.CloseAll(ctx)
}

func Configure(signals ...os.Signal) {
	go globalCloser.handleSignals(signals...)
}

func New(signals ...os.Signal) *Closer {
	c := &Closer{
		done: make(chan struct{}),
	}

	if len(signals) > 0 {
		go c.handleSignals(signals...)
	}

	return c
}

func (c *Closer) handleSignals(signals ...os.Signal) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, signals...)
	defer signal.Stop(ch)

	select {
	case <-ch:
		logger.Info("System signal received, starting graceful shutdown")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer shutdownCancel()

		if err := c.CloseAll(shutdownCtx); err != nil {
			logger.Error("Error closing resources", zap.Error(err))
		}

	case <-c.done:
	}
}

func (c *Closer) AddNamed(name string, f func(context.Context) error) {
	c.Add(func(ctx context.Context) error {
		start := time.Now()
		logger.Info(fmt.Sprintf("Closing %s...", name))

		err := f(ctx)

		duration := time.Since(start)
		if err != nil {
			logger.Error(fmt.Sprintf("Error closing %s: %v (took %s)", name, err, duration), zap.Error(err))
		} else {
			logger.Info(fmt.Sprintf("%s closed successfully in %s", name, duration))
		}
		return err
	})
}

func (c *Closer) Add(f ...func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.funcs = append(c.funcs, f...)
}

func (c *Closer) CloseAll(ctx context.Context) error {
	var result error

	c.once.Do(func() {
		defer close(c.done)

		c.mu.Lock()
		funcs := c.funcs
		c.funcs = nil
		c.mu.Unlock()

		if len(funcs) == 0 {
			logger.Info("No functions to close")
			return
		}

		logger.Info("Starting graceful shutdown process")

		errCh := make(chan error, len(funcs))
		var wg sync.WaitGroup

		for i := len(funcs) - 1; i >= 0; i-- {
			f := funcs[i]
			wg.Add(1)
			go func(f func(context.Context) error) {
				defer wg.Done()

				defer func() {
					if r := recover(); r != nil {
						errCh <- errors.New("panic recovered in closer")
						logger.Error("Panic in close function", zap.Any("error", r))
					}
				}()

				if err := f(ctx); err != nil {
					errCh <- err
				}
			}(f)
		}

		go func() {
			wg.Wait()
			close(errCh)
		}()

		for {
			select {
			case <-ctx.Done():
				logger.Info("Context cancelled during shutdown", zap.Error(ctx.Err()))
				if result == nil {
					result = ctx.Err()
				}
				return
			case err, ok := <-errCh:
				if !ok {
					logger.Info("All resources closed successfully")
					return
				}
				logger.Error("Error during close", zap.Error(err))
				if result == nil {
					result = err
				}
			}
		}
	})

	return result
}
