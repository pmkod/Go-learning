# 6.9. Composition vs héritage : concevoir sans classes en Go

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 6 — Méthodes, interfaces et système de types
- **Point du sommaire** : `6.9` (`sources/table_of_contents.md`)

---

## 1. Intuition

Go a délibérément écarté l'héritage de classes (`extends`, hiérarchies de sous-types, classes abstraites, `super`, surcharge virtuelle de méthodes). Les hiérarchies d'héritage profondes créent un couplage fort entre classes parentes et enfants : modifier une classe de base risque de casser des sous-classes imprévues (*fragile base class problem*).

À la place, Go sépare nettement deux mécanismes indépendants :
1. **Réutilisation de données et d'implémentation** → **composition de structs** (champ nommé explicite ou *struct embedding*).
2. **Polymorphisme et substituabilité** → **interfaces** satisfaites implicitement.

Comprendre cette séparation est indispensable pour ne pas transposer de mauvais réflexes orientés objet en Go.

---

## 2. Explication structurée

### 2.1. Pourquoi le *struct embedding* n'est PAS de l'héritage

Lorsqu'on imbrique un type `Base` dans `Derived` :

```go
type Base struct{}

func (b Base) Kind() string { return "Base" }
func (b Base) Describe() string {
    return "Kind=" + b.Kind()
}

type Derived struct {
    Base
}

func (d Derived) Kind() string { return "Derived" }
```

Trois différences fondamentales séparent ce mécanisme de l'héritage de classes :

1. **Pas de sous-typage (*no subtyping*)** : une fonction attendant un paramètre de type `Base` **refuse** une valeur de type `Derived`. `Derived` n'est pas un `Base` ; il **contient** un `Base`.
2. **Pas de dispatch virtuel sur le type englobant** : lorsque vous appelez `d.Describe()`, la méthode `Describe` promue s'exécute avec un récepteur `b` de type **`Base`**, et non `Derived`. L'appel interne `b.Kind()` invoque donc **`Base.Kind()`** (et retourne `"Kind=Base"`), **jamais** `Derived.Kind()`.
3. **Masquage (*shadowing*), pas surcharge (*overriding*)** : déclarer `Derived.Kind()` masque `d.Kind()`, mais `d.Base.Kind()` reste intact et toute méthode définie sur `Base` continue d'appeler `Base.Kind()`.

### 2.2. Les trois motifs de conception idiomatiques en Go

Puisqu'il n'y a ni classes ni héritage, comment structurer une application Go proprement ? On combine trois motifs simples :

| Besoin de conception | Approche en OOP classique | Approche idiomatique en Go |
| :--- | :--- | :--- |
| **Substituer plusieurs implémentations** | Classe abstraite / sous-classes | **Interface** définie côté consommateur (`Storage`, `Notifier`) |
| **Personnaliser une étape d'un algorithme** (*Template Method* / *Strategy*) | Classe parente appelant une méthode virtuelle surchargée par l'enfant | **Injection de dépendance** via un champ interface ou un champ fonction `func(...)` dans la struct |
| **Enrichir un comportement existant** (logging, métriques, retry, auth) | Sous-classe appelant `super.handle()` | **Décorateur / Middleware** : une struct ou fonction qui encapsule une interface et satisfait la même interface (`http.Handler`, `io.Reader`) |

### 2.3. Champ nommé explicite vs *struct embedding*

Faut-il imbriquer un champ anonymement (`type Server struct { Logger }`) ou le nommer explicitement (`type Server struct { logger Logger }`) ?

- **Champ nommé explicite (choix par défaut)** :
  - Préserve l'encapsulation : les méthodes internes de la dépendance ne fuient pas dans l'API publique de `Server`.
  - Rend les appels explicites (`s.logger.Info(...)`), ce qui améliore la lisibilité.
- ***Struct embedding* (à réserver à des cas précis)** :
  - Lorsque vous voulez **promouvoir volontairement** tout ou partie du comportement d'un champ pour satisfaire une interface (par exemple un décorateur qui imbrique `io.Reader` ou `http.ResponseWriter` pour ne redéfinir qu'une seule méthode).
  - Pour des structs internes/privées ou des données de domaine purement agrégées.

---

## 3. Pratique / Code

Exemple montrant :
1. Le remplacement d'un *Template Method* par injection de comportement (interface).
2. Le motif **décorateur** sur interface (sans héritage), qui compose logging et exécution métier.

```go
package main

import (
	"fmt"
	"time"
)

// Comportement commun exprimé par une petite interface.
type Job interface {
	Run() error
}

// Implémentation concrète simple.
type ReportJob struct {
	Name string
}

func (j ReportJob) Run() error {
	fmt.Printf("Génération du rapport %q...\n", j.Name)
	return nil
}

// Décorateur par composition explicite :
// TimingJob encapsule n'importe quel Job et satisfait lui-même Job.
type TimingJob struct {
	inner Job // champ nommé : pas de fuite de méthodes non désirées
	label string
}

func WithTiming(label string, inner Job) Job {
	return TimingJob{inner: inner, label: label}
}

func (t TimingJob) Run() error {
	start := time.Now()
	err := t.inner.Run()
	fmt.Printf("[%s] terminé en %v (err=%v)\n", t.label, time.Since(start), err)
	return err
}

// Deuxième décorateur composable : RetryJob.
type RetryJob struct {
	inner       Job
	maxAttempts int
}

func WithRetry(maxAttempts int, inner Job) Job {
	return RetryJob{inner: inner, maxAttempts: maxAttempts}
}

func (r RetryJob) Run() error {
	var err error
	for attempt := 1; attempt <= r.maxAttempts; attempt++ {
		if err = r.inner.Run(); err == nil {
			return nil
		}
	}
	return err
}

func main() {
	// Composition dynamique de comportements sans aucune hiérarchie de classes :
	var job Job = ReportJob{Name: "mensuel"}
	job = WithRetry(3, job)
	job = WithTiming("report-pipeline", job)

	_ = job.Run()
}
```

---

## 4. Pièges courants et compromis

### Piège 1 : imbriquer `sync.Mutex` dans une struct exportée

```go
// PIÈGE : Lock() et Unlock() sont promus dans l'API publique de Cache !
type Cache struct {
    sync.Mutex
    items map[string]string
}

// CORRECT : champ non exporté mu sync.Mutex
type Cache struct {
    mu    sync.Mutex
    items map[string]string
}
```

Imbriquer `sync.Mutex` dans un type exporté expose `Lock()` et `Unlock()` à tous les appelants externes, ce qui brise l'encapsulation du verrouillage et peut provoquer des deadlocks. Nommez toujours le champ `mu sync.Mutex`.

### Piège 2 : compter sur le polymorphisme via *embedding*

Si vous écrivez une méthode `Base.Process()` qui appelle `b.Validate()` en espérant que `Derived.Validate()` sera exécutée à sa place, cela ne fonctionnera **pas** en Go : `b` reste de type `Base`. Pour obtenir ce comportement, passez le validateur en paramètre ou en champ interface (`Validator`), ou utilisez un champ fonction (`validate func() error`).

### Piège 3 : abuser du *struct embedding* pour économiser quelques caractères

Imbriquer une struct volumineuse (par exemple `*sql.DB` ou `*http.Client`) dans un service métier expose involontairement des dizaines de méthodes bas niveau sur votre service (`Close`, `Stats`, `SetMaxOpenConns`, etc.). Préférez un champ nommé privé et exposez uniquement les méthodes métier utiles.

---

## 5. Vérification

1. Dans l'exemple de la section 2.1 (`Base` imbriqué dans `Derived`), que retourne `Derived{}.Describe()` ? Expliquez pourquoi.
2. Pourquoi ne faut-il pas imbriquer anonymement `sync.Mutex` dans une `struct` exportée ?
3. Comment remplacer en Go un motif *Template Method* (où une classe de base appelle une méthode redéfinie par une sous-classe) ?
4. **Mini-exercice** : en reprenant l'interface `Job` de la section 3, écrivez un décorateur `SkipIfDisabledJob` qui contient `enabled bool` et `inner Job`, et n'exécute `inner.Run()` que si `enabled` vaut `true`.

---

## 6. À retenir

- Go ne possède pas d'héritage de classes : il sépare la **composition de données/code** (structs) du **polymorphisme** (interfaces).
- Le *struct embedding* promeut des champs et des méthodes mais ne crée ni sous-typage ni dispatch virtuel vers le type englobant.
- Privilégiez les **champs nommés privés** par défaut pour éviter de faire fuiter des méthodes internes dans votre API publique (en particulier `sync.Mutex`).
- Pour étendre ou varier un comportement, utilisez l'**injection d'interfaces/fonctions** et le motif **décorateur** sur de petites interfaces.

---

### Références fiables

- *Effective Go — Embedding* — `go.dev/doc/effective_go#embedding`
- *Go FAQ — Is Go an object-oriented language?* — `go.dev/doc/faq#Is_Go_an_object-oriented_language`
- *Go FAQ — Why is there no type inheritance?* — `go.dev/doc/faq#inheritance`
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, erreur #10 (*Not being aware of the possible problems with type embedding*).
