package charging

import (
	"errors"
	"sync"
)

var ErrTaskCapacity = errors.New("task capacity exceeded")

type TaskCapacity struct {
	used int
	mu   sync.Mutex
}
type TaskReservation struct {
	Accepted bool
	Used     int
}

func (c *TaskCapacity) Reserve(limit int) (TaskReservation, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used >= limit {
		return TaskReservation{Used: c.used}, ErrTaskCapacity
	}
	c.used++
	return TaskReservation{Accepted: true, Used: c.used}, nil
}
func (c *TaskCapacity) Used() int { c.mu.Lock(); defer c.mu.Unlock(); return c.used }
