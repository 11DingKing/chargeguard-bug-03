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
	if errors.Is(err, charging.ErrTaskCapacity) {
		http.Error(w, "capacity exceeded", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	if !result.Accepted || result.Used > 1 {
		http.Error(w, "invalid reservation", 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
