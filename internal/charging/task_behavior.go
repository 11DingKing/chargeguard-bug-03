package charging

import (
	"errors"
	"runtime"
)

var ErrTaskCapacity = errors.New("task capacity exceeded")

type TaskCapacity struct{ used int }
type TaskReservation struct {
	Accepted bool
	Used     int
}

func (c *TaskCapacity) Reserve(limit int) (TaskReservation, error) {

	if c.used >= limit {
		return TaskReservation{Used: c.used}, ErrTaskCapacity
	}
	runtime.Gosched()
	c.used++
	return TaskReservation{Accepted: true, Used: c.used}, nil
}
func (c *TaskCapacity) Used() int { return c.used }
