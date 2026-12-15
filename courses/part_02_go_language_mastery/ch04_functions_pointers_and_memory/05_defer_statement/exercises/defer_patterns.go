package deferpatterns

import "errors"

// LIFOTrace enregistre l'ordre d'exécution d'appels différés.
func LIFOTrace() []string {
	var events []string
	record := func(s string) {
		events = append(events, s)
	}

	func() {
		record("start")
		defer record("defer-1")
		defer record("defer-2")
		defer record("defer-3")
		record("end")
	}()

	return events
}

// ArgEvaluationVsClosure montre la différence entre un argument évalué
// immédiatement à l'enregistrement du defer et une variable capturée par closure.
func ArgEvaluationVsClosure() (immediateVal, closureVal int) {
	x := 10
	captureImmediate := func(v int) { immediateVal = v }

	func() {
		defer captureImmediate(x) // x est évalué immédiatement -> 10
		defer func() {
			closureVal = x // x est lu au retour -> 42
		}()
		x = 42
	}()

	return immediateVal, closureVal
}

// Resource simule une ressource (fichier, connexion) qui trace son état de fermeture.
type Resource struct {
	Name     string
	Closed   bool
	CloseErr error
}

// Close marque la ressource comme fermée et renvoie l'erreur configurée.
func (r *Resource) Close() error {
	r.Closed = true
	return r.CloseErr
}

// WriteWithSafeClose démontre la combinaison idiomatique d'un retour nommé (err error)
// et de defer + errors.Join afin de ne jamais perdre une erreur de Close().
func WriteWithSafeClose(r *Resource, writeFn func() error) (err error) {
	if r == nil {
		return errors.New("ressource nil")
	}
	defer func() {
		if cErr := r.Close(); cErr != nil {
			err = errors.Join(err, cErr)
		}
	}()

	if writeFn != nil {
		if wErr := writeFn(); wErr != nil {
			return wErr
		}
	}
	return nil
}

// ProcessAll traite une liste de ressources en évitant le piège du defer dans une boucle :
// chaque itération appelle une fonction auxiliaire processOne dont le defer s'exécute
// immédiatement à la fin de l'itération.
func ProcessAll(resources []*Resource, onStep func(r *Resource) error) error {
	for _, r := range resources {
		if err := processOne(r, onStep); err != nil {
			return err
		}
	}
	return nil
}

func processOne(r *Resource, onStep func(r *Resource) error) (err error) {
	if r == nil {
		return errors.New("ressource nil")
	}
	defer func() {
		if cErr := r.Close(); cErr != nil {
			err = errors.Join(err, cErr)
		}
	}()
	if onStep != nil {
		return onStep(r)
	}
	return nil
}
