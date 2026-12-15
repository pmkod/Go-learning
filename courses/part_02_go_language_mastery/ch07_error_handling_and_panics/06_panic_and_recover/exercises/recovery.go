package recovery

import (
	"fmt"
	"runtime/debug"
)

// PanicError encapsule une valeur paniquée et la stack trace capturée au point de récupération.
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("panic recovered: %v", e.Value)
}

// SafeCall exécute fn et convertit tout panic survenu dans la goroutine courante
// en une erreur de type *PanicError grâce au retour nommé err.
func SafeCall(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &PanicError{
				Value: r,
				Stack: debug.Stack(),
			}
		}
	}()

	return fn()
}

// RunTaskInGoroutine exécute fn dans une goroutine dédiée protégée par SafeCall.
// Sans cette barrière interne à la goroutine enfant, un panic ferait crasher tout le processus.
func RunTaskInGoroutine(fn func() error) error {
	done := make(chan error, 1)
	go func() {
		done <- SafeCall(fn)
	}()
	return <-done
}
