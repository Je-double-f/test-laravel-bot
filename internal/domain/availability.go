package domain

// Availability debounces outages without suppressing a subsequent recovery.
type Availability struct {
	Last     string
	failures int
}

func (a *Availability) Observe(status string) (changed bool) {
	if status == "DOWN" {
		a.failures++
		if a.failures < 3 {
			return false
		}
	} else {
		a.failures = 0
	}
	old := a.Last
	a.Last = status
	return old != status && !(old == "" && status == "UP")
}
