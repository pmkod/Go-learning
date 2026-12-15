# 4.5. Instruction `defer` : ordre d'exécution LIFO, évaluation des arguments et cas d'usage

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base
- **Point du sommaire** : `4.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'une fonction acquiert une ressource — un descripteur de fichier (`os.Open`), un verrou (`sync.Mutex`), une connexion réseau ou une transaction SQL — elle doit impérativement la libérer sur **tous** les chemins de sortie : retour normal, retour anticipé sur erreur, ou même `panic`. Sans mécanisme dédié, il faut dupliquer l'appel de nettoyage devant chaque `return`, ce qui est source d'oublis et de fuites de ressources.

L'instruction `defer` enregistre un appel de fonction qui sera exécuté **automatiquement juste avant le retour de la fonction englobante**, quelle que soit la manière dont celle-ci se termine. Cela permet d'écrire l'acquisition et la libération d'une ressource sur deux lignes consécutives.

---

## 2. Explication structurée

### 2.1. Les trois règles fondamentales de `defer`

La spécification Go et le billet officiel *Defer, Panic, and Recover* définissent trois règles précises :

1. **Évaluation immédiate des arguments** : lorsqu'une instruction `defer f(expr1, expr2)` est atteinte, la fonction `f` (y compris son récepteur si c'est une méthode) et **toutes les expressions d'arguments** sont évaluées immédiatement, mais l'exécution du corps de `f` est différée jusqu'au retour de la fonction englobante.
2. **Ordre d'exécution LIFO (*Last-In, First-Out*)** : si une fonction exécute plusieurs `defer`, ils sont empilés et exécutés dans l'ordre inverse de leur enregistrement (le dernier enregistré s'exécute en premier). Cela correspond naturellement à la libération de ressources dépendantes (ex. fermer une requête avant la connexion).
3. **Accès aux valeurs de retour nommées** : les appels différés s'exécutent **après** que l'instruction `return` a évalué et affecté ses valeurs de retour, mais **avant** que la fonction ne rende la main à l'appelant. Une closure différée peut donc lire et modifier une valeur de retour nommée (typiquement `(err error)`).

### 2.2. Séquence exacte d'un `return` avec `defer`

Pour une fonction `func f() (res int)` contenant `return expr` :
1. Évaluation de `expr` et affectation `res = expr`.
2. Exécution des appels `defer` empilés (ordre LIFO). Si une closure différée modifie `res`, la nouvelle valeur est conservée.
3. Retour effectif de `res` à l'appelant.

```go
func incrementOnExit() (n int) {
    defer func() {
        n++ // s'exécute après n = 10 et avant le retour à l'appelant
    }()
    return 10 // renvoie 11
}
```

### 2.3. Évaluation immédiate vs capture par closure

Comparez ces deux formes :

```go
// Forme A : argument évalué immédiatement à l'enregistrement du defer
x := 1
defer fmt.Println(x) // imprimera 1 (x est copié au moment du defer)
x = 2

// Forme B : variable capturée par référence dans une closure différée
y := 1
defer func() {
    fmt.Println(y) // imprimera 2 (y est lu lors de l'exécution du defer)
}()
y = 2
```

### 2.4. Cas d'usage idiomatiques

- **Libération de ressources** : `f, err := os.Open(path); if err != nil { return err }; defer f.Close()`. Toujours vérifier `err` **avant** d'enregistrer `defer f.Close()` (sinon `f` peut être `nil`).
- **Déverrouillage de mutex** : `mu.Lock(); defer mu.Unlock()`.
- **Annulation de contexte** : `ctx, cancel := context.WithTimeout(...); defer cancel()`.
- **Capture d'erreur de fermeture en écriture** : pour un fichier ouvert en écriture, `f.Close()` vide les tampons et peut retourner une erreur réelle (disque plein, erreur I/O). On combine alors retour nommé `(err error)` et `defer` (ou `errors.Join`) pour ne pas perdre cette erreur.
- **Mesure de durée / traçage** :
  ```go
  start := time.Now()
  defer func() {
      log.Printf("durée : %v", time.Since(start))
  }()
  ```
- **Récupération de `panic`** : `recover()` n'a d'effet que lorsqu'il est appelé directement à l'intérieur d'une fonction différée (vu en détail au Chapitre 7).

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) :
- [`exercises/defer_patterns.go`](./exercises/defer_patterns.go) : ordre LIFO, évaluation immédiate vs closure, fermeture sécurisée avec propagation d'erreur via `errors.Join` et retour nommé, et nettoyage dans une boucle via fonction auxiliaire ;
- [`exercises/defer_patterns_test.go`](./exercises/defer_patterns_test.go) : tests unitaires vérifiant chaque comportement.

Extrait minimal illustrant l'ordre LIFO et la propagation d'erreur de `Close()` :

```go
package main

import (
	"errors"
	"fmt"
)

type fakeWriter struct {
	closeErr error
}

func (w *fakeWriter) Close() error { return w.closeErr }

func writeAndClose(writeErr, closeErr error) (err error) {
	w := &fakeWriter{closeErr: closeErr}
	defer func() {
		if cErr := w.Close(); cErr != nil {
			err = errors.Join(err, cErr)
		}
	}()

	if writeErr != nil {
		return writeErr
	}
	return nil
}

func main() {
	fmt.Println("erreur écriture seule :", writeAndClose(errors.New("write fail"), nil))
	fmt.Println("erreur fermeture seule:", writeAndClose(nil, errors.New("close fail")))
	fmt.Println("deux erreurs          :", writeAndClose(errors.New("write fail"), errors.New("close fail")))
}
```

Pour exécuter les tests de ce point :

```bash
cd exercises && go test -v -race ./...
```

---

## 4. Pièges courants et compromis

### Pièges courants

1. **`defer` dans une boucle `for`** : `defer` est lié à la **fonction englobante**, pas au bloc `{}` de la boucle ! Si vous ouvrez 10 000 fichiers dans une boucle avec `defer f.Close()`, aucun fichier n'est fermé avant la fin de toute la fonction, ce qui provoque une exhaustion des descripteurs de fichiers (`too many open files`) et une accumulation de mémoire.
   - **Solution** : extraire le corps de l'itération dans une fonction dédiée (ou une fonction anonyme immédiatement appelée) afin que `defer` s'exécute à chaque tour de boucle.
2. **Enregistrer `defer r.Close()` avant de vérifier `err != nil`** : si `os.Open` échoue, le pointeur retourné est `nil` ; appeler `defer f.Close()` avant `if err != nil` provoquera un `panic` lors du retour.
3. **Évaluation trop précoce dans `defer time.Since(start)`** : écrire `defer log.Println(time.Since(start))` évalue `time.Since(start)` **immédiatement** au début de la fonction (affichant ~0 ns) au lieu de la fin ! Il faut envelopper l'appel dans une closure : `defer func() { log.Println(time.Since(start)) }()`.
4. **Ignorer l'erreur de `Close()` sur un flux en écriture** : `defer f.Close()` sans vérification ignore silencieusement une erreur de flush disque. Pour un fichier en lecture seule, c'est généralement toléré ; pour un fichier en écriture, utilisez un retour nommé `(err error)` et une closure différée qui propage l'erreur.
5. **Appeler `os.Exit` ou `log.Fatal`** : `os.Exit` termine immédiatement le processus **sans exécuter aucun `defer`**. N'appelez jamais `os.Exit` / `log.Fatal` au milieu d'une logique métier qui repose sur `defer` ; remontez l'erreur jusqu'à `main`.

### Compromis d'ingénierie

- **Coût runtime de `defer`** : historiquement coûteux, `defer` a été fortement optimisé depuis Go 1.14 via les *open-coded defers* (inlinés directement dans le cadre de pile sans allocation sur le tas dans le cas courant, coût de l'ordre de quelques nanosecondes). Dans la quasi-totalité du code applicatif, la sûreté apportée par `defer` l'emporte largement sur son coût négligeable. Seules des boucles ultra-chaudes (millions d'appels par seconde sur un mutex court) justifient parfois un `Unlock()` explicite mesuré par benchmark.

---

## 5. Vérification

1. **Question 1** : Qu'affiche le code suivant ? Justifiez chaque ligne affichée.
   ```go
   func demo() {
       for i := 1; i <= 3; i++ {
           defer fmt.Print(i, " ")
       }
   }
   ```
2. **Question 2** : Pourquoi `defer fmt.Println("durée:", time.Since(start))` n'affiche-t-il pas la durée réelle de la fonction ? Comment le corriger ?
3. **Mini-exercice** : Dans [`exercises/`](./exercises/), vérifiez comment `ProcessAll` évite le piège du `defer` en boucle, puis ajoutez un test qui vérifie que si une ressource échoue à l'ouverture à l'itération 2 sur 4, les ressources déjà ouvertes ont bien été fermées immédiatement à la fin de leur itération respective.

---

## 6. À retenir

- `defer` diffère l'exécution d'un appel jusqu'à la sortie de la **fonction englobante** (et non du bloc courant).
- Les arguments d'un `defer` sont évalués **immédiatement** ; les appels différés s'exécutent en ordre **LIFO**.
- Une closure différée peut lire et modifier une valeur de retour nommée, ce qui permet de ne jamais perdre une erreur de `Close()`.
- Ne placez jamais `defer` directement dans une boucle `for` qui acquiert des ressources : déléguez chaque itération à une fonction auxiliaire.
- `os.Exit` (et `log.Fatal`) court-circuite tous les `defer`.

### Références fiables

- *The Go Programming Language Specification* — [Defer statements](https://go.dev/ref/spec#Defer_statements)
- Blog officiel Go — [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Mistake #47 (*Ignoring how defer arguments and receivers are evaluated*) et #79 (*Not closing transient resources*)
