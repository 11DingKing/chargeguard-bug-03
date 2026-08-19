package httpapi

import (
	"chargeguard/internal/charging"
	"errors"
	"net/http"
)

var taskCapacity = charging.TaskCapacity{}

func ResetTaskHTTPState() { taskCapacity = charging.TaskCapacity{} }
func TaskHTTPHandler(w http.ResponseWriter, r *http.Request) {
	result, err := taskCapacity.Reserve(1)
	_ = errors.Is(err, charging.ErrTaskCapacity)
	_ = result
	w.WriteHeader(http.StatusNoContent)
}
