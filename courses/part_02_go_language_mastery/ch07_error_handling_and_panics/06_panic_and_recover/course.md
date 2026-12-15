# 7.6. `panic` et `recover` : fonctionnement, cas légitimes et erreurs à éviter

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 7 — Gestion des erreurs et panics
- **Point du sommaire** : `7.6` (`sources/table_of_contents.md`)

---

## 1. Intuition

Certaines défaillances ne sont pas des erreurs opérationnelles attendues (fichier absent, entrée utilisateur invalide, timeout réseau), mais des **bugs de programmation** ou des **violations d'invariants internes** rendant la poursuite normale impossible : déréférencement d'un pointeur `nil`, accès hors bornes sur une slice, écriture sur une `map` `nil`, division entière par zéro.

Pour ces situations, Go dispose du mécanisme `panic` / `recover`. Contrairement à `error`, `panic` interrompt immédiatement le contrôle de flux normal et déroule la pile d'appels de la goroutine courante.

---

## 2. Explication structurée

### 2.1. Mécanisme exact de `panic`

Lorsque `panic(v)` est appelé (explicitement par le code ou déclenché par le runtime) :
1. L'exécution normale de la fonction courante s'arrête immédiatement.
2. Toutes les fonctions enregistrées via **`defer`** dans la fonction courante sont exécutées en ordre **LIFO** (dernier déclaré, premier exécuté).
3. Le runtime remonte au cadre de pile (*stack frame*) de l'appelant et exécute ses fonctions `defer` à son tour, et ainsi de suite jusqu'au sommet de la **goroutine courante**.
4. Si aucune fonction `defer` n'a appelé `recover()`, le runtime affiche la valeur passée à `panic` ainsi que la trace de pile (*stack trace*) et **termine immédiatement l'ensemble du processus** avec un code de sortie non nul (généralement `2`).

```text
main()
  └─> f()          [defer d1]
        └─> g()    [defer d2]
              └─> panic("invariant violated")
                  1. exécute d2 (dans g)
                  2. exécute d1 (dans f)
                  3. si non récupéré : arrêt du processus entier
```

### 2.2. Mécanisme exact de `recover`

La fonction intégrée `recover() any` permet d'intercepter un `panic` en cours et de reprendre le contrôle de flux normal dans la fonction appelante. Elle obéit à des règles strictes de la spécification Go :

1. **`recover()` ne fonctionne que lorsqu'il est appelé directement à l'intérieur d'une fonction `defer`** :
   - appelé dans du code normal (hors `defer`), il retourne toujours `nil` ;
   - appelé indirectement depuis une fonction appelée par un `defer` (un niveau d'appel supplémentaire), il retourne également `nil`.
2. **`recover()` ne porte que sur la goroutine courante** : un `defer recover()` dans `main` ne capture **jamais** un `panic` survenu dans une autre goroutine lancée par `go func() { ... }()`. Un `panic` non récupéré dans n'importe quelle goroutine arrête tout le programme.
3. **Conversion en `error` via valeur de retour nommée** : pour transformer un `panic` en erreur retournée à l'appelant, la fonction doit utiliser un **paramètre de retour nommé** (ex. `(err error)`), afin que le `defer` puisse lui assigner une valeur avant le retour effectif :

```go
func SafeExecute(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic recovered: %v", r)
		}
	}()
	return fn()
}
```

4. **Cas particulier de `panic(nil)` (Go 1.21+)** : depuis Go 1.21, appeler `panic(nil)` provoque un `panic` dont la valeur récupérée par `recover()` est un `*runtime.PanicNilError` non-`nil`. Ainsi, le test `if r := recover(); r != nil` détecte toujours qu'un `panic` a bien eu lieu.

### 2.3. Cas légitimes de `panic` et `recover`

| Mécanisme | Cas légitimes en Go idiomatique | Cas à proscrire |
| :--- | :--- | :--- |
| **`panic`** | 1. Violation d'un invariant interne prouvant un bug du programme.<br>2. Fonctions d'initialisation `Must*` appelées au démarrage sur des constantes connues (`regexp.MustCompile`, `template.Must`).<br>3. Échec d'initialisation irrécupérable dans `main` avant de servir du trafic. | Erreurs attendues (I/O, réseau, parsing d'entrées externes, validation métier, ressources introuvables). |
| **`recover`** | 1. **Frontière de serveur / worker** : empêcher qu'un bug dans une requête HTTP (`net/http` le fait nativement par requête), un handler gRPC ou un job de worker ne fasse tomber tout le serveur.<br>2. **Frontière de package interne** : un parseur complexe (ex. `encoding/json` ou `text/template` en interne) peut utiliser un `panic` d'un type sentinelle interne et le convertir en `error` à sa frontière publique. | Contrôle de flux ordinaire à la place de `if err != nil` ; avaler silencieusement un `panic` sans le journaliser ni le convertir en erreur. |

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) :

```text
exercises/
├── go.mod
├── recovery.go
└── recovery_test.go
```

- [`exercises/recovery.go`](./exercises/recovery.go) implémente :
  - `PanicError`, un type d'erreur dédié transportant la valeur paniquée et la stack trace capturée via `runtime/debug.Stack()` ;
  - `SafeCall(fn func() error) (err error)`, qui exécute `fn`, préserve son erreur normale s'il n'y a pas de `panic`, et convertit tout `panic` (chaîne, erreur ou `nil`) en `*PanicError` ;
  - `RunTaskInGoroutine(fn func() error) error`, qui montre comment installer une barrière `recover()` **à l'intérieur** d'une goroutine enfant et renvoyer l'erreur au parent via un channel.
- [`exercises/recovery_test.go`](./exercises/recovery_test.go) teste l'exécution nominale, le retour d'erreur normal, la récupération d'un `panic("...")`, d'un `panic(err)`, d'un `panic(nil)` (Go 1.21+), ainsi que la récupération dans une goroutine enfant avec `-race`.

Exécutez les vérifications :

```bash
cd courses/part_02_go_language_mastery/ch07_error_handling_and_panics/06_panic_and_recover/exercises
gofmt -l .
go vet ./...
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

- **Laisser un `panic` traverser la frontière d'une bibliothèque publique** : une bibliothèque doit retourner des `error`, pas faire planter le processus de son consommateur (sauf fonctions explicitement préfixées `Must*`).
- **Oublier la barrière `recover()` dans les goroutines lancées manuellement** : même si `net/http` récupère les panics dans la goroutine de la requête, toute goroutine additionnelle lancée par votre handler (`go sendEmail()`) **n'est pas protégée** par `net/http` et fera crasher tout le serveur en cas de `panic`.
- **Récupérer un `panic` sans inspecter l'état partagé** : si une goroutine panique au milieu d'une mutation d'une structure partagée en mémoire, récupérer le `panic` peut laisser cette structure dans un état corrompu. Lorsque `recover()` est utilisé à une frontière de service, journalisez la stack trace (`debug.Stack()`), incrémentez une métrique d'erreur critique et assurez-vous que l'état partagé reste cohérent (notamment en libérant les `sync.Mutex` via `defer mu.Unlock()`).
- **Appeler `recover()` dans un helper appelé depuis `defer`** :
  ```go
  // NE FONCTIONNE PAS : recover() n'est pas appelé directement par la fonction différée.
  func tryRecover() any { return recover() }
  defer func() { _ = tryRecover() }()
  ```
  `recover()` doit être invoqué directement dans le corps de la fonction passée à `defer`.

---

## 5. Vérification

1. Dans quel ordre les fonctions `defer` s'exécutent-elles lorsqu'un `panic` survient ?
2. Pourquoi un `defer recover()` placé dans `main()` n'empêche-t-il pas un `panic` survenu dans une goroutine lancée par `go worker()` de tuer le programme ?
3. Depuis Go 1.21, que retourne `recover()` après l'exécution de `panic(nil)` ?
4. **Mini-exercice** : dans [`exercises/recovery.go`](./exercises/recovery.go), ajoutez une méthode `Unwrap() error` sur `*PanicError` qui retourne `e.Value.(error)` si `e.Value` implémente `error` (et `nil` sinon). Ajoutez un test dans [`exercises/recovery_test.go`](./exercises/recovery_test.go) vérifiant qu'après `SafeCall(func() error { panic(sentinelErr) })`, `errors.Is(err, sentinelErr)` retourne `true`.

---

## 6. À retenir

- `panic` déroule la pile de la goroutine courante en exécutant ses `defer` en ordre LIFO ; non récupéré, il termine tout le processus.
- `recover()` ne fonctionne que s'il est appelé **directement** dans une fonction `defer` de la **même goroutine**.
- Un paramètre de retour nommé `(err error)` permet de convertir un `panic` récupéré en `error` structurée (avec `debug.Stack()`).
- Réservez `panic` aux bugs/invariants rompus et aux helpers `Must*` au démarrage ; réservez `recover` aux frontières d'isolation (serveurs, workers, goroutines).

---

### Références fiables

- *Defer, Panic, and Recover* — `go.dev/blog/defer-panic-and-recover`
- *The Go Programming Language Specification — Handling panics* — `go.dev/ref/spec#Handling_panics`
- *Effective Go — Panic & Recover* — `go.dev/doc/effective_go#panic`
- Package standard `runtime/debug` (`Stack`) — `pkg.go.dev/runtime/debug#Stack`
