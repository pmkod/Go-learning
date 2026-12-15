# 9.2. Fonction `init()` : ordre d'exécution et risques de couplage caché

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 9 — Packages, modules et architecture de projet
- **Point du sommaire** : `9.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

En Go, avant que `main()` ne démarre, chaque package importé doit initialiser ses variables globales. Lorsque l'initialisation d'un état de package ne peut pas s'exprimer par une simple affectation de variable (par exemple, précalculer une table, enregistrer un pilote de base de données ou valider une expression régulière statique), Go fournit une fonction spéciale : `func init()`.

Bien que pratique dans quelques cas précis, `init()` exécute du code par **effet de bord implicite** au chargement du package. Mal utilisée, elle rend l'ordre de démarrage fragile, masque la gestion d'erreurs et complique l'écriture de tests isolés.

---

## 2. Explication structurée

### 2.1. Caractéristiques syntaxiques de `init()`

Selon la spécification Go (*Package initialization*) :
- Sa signature est obligatoirement `func init()` : **aucun paramètre** et **aucune valeur de retour**.
- Elle ne peut être **ni appelée explicitement**, ni référencée comme valeur de fonction ailleurs dans le code.
- Un même fichier `.go` peut déclarer **plusieurs** fonctions `init()`, et plusieurs fichiers d'un même package peuvent chacun en déclarer.
- L'initialisation d'un package est garantie de s'exécuter **une seule fois** dans une même goroutine séquentielle avant le lancement de `main()`, même si le package est importé par plusieurs autres packages.

### 2.2. Ordre exact d'exécution au démarrage

L'ordre d'initialisation défini par la spécification Go et la chaîne d'outils `go` est strictement déterministe :

```text
1. Packages importés (parcours en profondeur du graphe d'importation)
   └── Pour chaque package importé (une seule fois) :
       a. Initialisation des variables de niveau package (ordre de dépendance, puis ordre de déclaration)
       b. Exécution des fonctions init() du package
2. Package main
   a. Initialisation des variables de niveau package de main
   b. Exécution des fonctions init() de main
3. Exécution de func main()
```

Règles de tri à l'intérieur d'un même package :
- **Variables de niveau package** : le compilateur résout d'abord les dépendances entre variables (si `var a = b + 1` et `var b = 2`, `b` est initialisée avant `a`, quel que soit leur ordre dans le fichier). En l'absence de dépendance, elles suivent l'ordre de déclaration.
- **Fonctions `init()` dans un même fichier** : exécutées dans l'ordre d'apparition du haut vers le bas.
- **Plusieurs fichiers `.go` dans un même package** : la spécification recommande aux compilateurs de présenter les fichiers par **ordre lexicographique de leur nom de fichier** (`a.go` avant `b.go`). C'est ce que fait la commande `go`. Ne dépendez jamais de cet ordre pour la logique métier : renommer un fichier changerait le comportement du programme.

### 2.3. L'importation anonyme (*blank import*) : `import _ "..."`

Lorsqu'un programme a besoin uniquement des effets de bord de la fonction `init()` d'un package sans appeler aucune de ses fonctions exportées, il utilise un *blank import* :

```go
import (
	"database/sql"
	_ "github.com/lib/pq" // Enregistre le driver PostgreSQL dans database/sql via son init()
)
```

C'est le mécanisme utilisé dans la bibliothèque standard par :
- `database/sql` avec les drivers SQL (`pgx`, `sqlite`, `mysql`) ;
- `image` avec les décodeurs (`_ "image/png"`, `_ "image/jpeg"`) ;
- `net/http/pprof` qui enregistre des routes de profilage sur `http.DefaultServeMux`.

### 2.4. Risques de couplage caché et problèmes en ingénierie

Utiliser `init()` pour de la logique applicative (lecture de configuration, ouverture de connexions réseau/BDD, démarrage de goroutines) introduit quatre défauts structurels majeurs :

1. **Aucune propagation d'erreur possible** : `init()` ne retourne pas `error`. En cas d'échec (fichier absent, base de données inaccessible), le seul recours est `panic` ou `os.Exit`, ce qui retire à `main()` le contrôle sur la gestion d'erreurs, les logs structurés et les codes de sortie.
2. **Impossible à paramétrer ou à injecter** : `init()` ne prend aucun argument (`context.Context`, configuration, logger). Le code dépend alors obligatoirement de variables globales ou de variables d'environnement lues implicitement.
3. **Effets de bord dans les tests unitaires** : le simple fait d'importer un package dans un test déclenche son `init()`. Si `init()` ouvre une connexion base de données ou lit un fichier sur disque, tous les tests unitaires du package (et des packages qui l'importent) deviennent lents, fragiles ou dépendants de l'environnement.
4. **Dépendances cachées sur l'ordre d'exécution** : si `init()` modifie un état global partagé, le comportement du programme peut varier selon les imports actifs ou le renommage d'un fichier.

### 2.5. Cas légitimes vs alternatives idiomatiques

| Cas d'usage | `init()` acceptable ? | Alternative idiomatique recommandée |
| :--- | :--- | :--- |
| Précalcul pur en mémoire (table de lookup statique) | Oui (sans I/O, déterministe, ne peut pas échouer) | Variable globale initialisée par une fonction pure |
| Enregistrement de plugin/driver (`sql.Register`, `image.RegisterFormat`) | Oui (pattern standard de la stdlib) | Enregistrement explicite dans `main()` si l'API vous appartient |
| Lecture de config / variables d'environnement | **Non** | Fonction `LoadConfig() (Config, error)` appelée depuis `main()` |
| Connexion base de données / HTTP / Redis | **Non** | Constructeur `NewDB(ctx, dsn) (*DB, error)` appelé depuis `main()` |
| Initialisation paresseuse coûteuse et thread-safe | **Non** | `sync.Once` / `sync.OnceValue` (Chapitre 13) |

---

## 3. Pratique / Code

### Exemple 1 : Observer l'ordre d'initialisation

```go
package main

import "fmt"

var step = record("1. variable de niveau package")

func record(label string) string {
	fmt.Println(label)
	return label
}

func init() {
	fmt.Println("2. premier init()")
}

func init() {
	fmt.Println("3. second init()")
}

func main() {
	fmt.Println("4. main() — valeur de step :", step)
}
```

Sortie garantie :
```text
1. variable de niveau package
2. premier init()
3. second init()
4. main() — valeur de step : 1. variable de niveau package
```

### Exemple 2 : Refactorer un `init()` risqué en constructeur explicite

**À éviter (couplage caché, impossible à tester proprement, `panic` au chargement)** :

```go
package storage

import (
	"database/sql"
	"os"
)

var DB *sql.DB

func init() {
	dsn := os.Getenv("DATABASE_URL")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		panic(err) // Impossible à gérer proprement par l'appelant
	}
	DB = db
}
```

**Idiomatique (explicite, testable, sans état global)** :

```go
package storage

import (
	"context"
	"database/sql"
	"fmt"
)

type Store struct {
	db *sql.DB
}

// Open crée et valide la connexion explicitement, avec contexte et retour d'erreur.
func Open(ctx context.Context, driverName, dsn string) (*Store, error) {
	if dsn == "" {
		return nil, fmt.Errorf("storage: empty dsn")
	}
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("storage: open %s: %w", driverName, err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("storage: ping: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
```

---

## 4. Pièges courants et compromis

1. **Importer `net/http/pprof` dans un package bibliothèque** : `net/http/pprof` possède un `init()` qui enregistre `/debug/pprof/` sur `http.DefaultServeMux`. Si une bibliothèque fait `import _ "net/http/pprof"`, elle expose involontairement des endpoints de diagnostic sur le serveur HTTP global de toute application qui l'importe. Réservez les *blank imports* de ce type au package `main`.
2. **Démarrer des goroutines dans `init()`** : cela crée des tâches de fond impossibles à arrêter proprement (`context.Context` absent) et provoque des fuites de goroutines dans les tests.
3. **Compromis avec `sync.Once` / `sync.OnceValue`** : si une ressource coûteuse pure en mémoire n'est pas toujours nécessaire à chaque exécution, `sync.OnceValue` (Go 1.21+) évite de pénaliser le temps de démarrage de tous les binaires qui importent le package.

---

## 5. Vérification

1. **Question 1** : Si le package `main` importe `a` et `b`, et que `a` importe aussi `b`, combien de fois la fonction `init()` de `b` est-elle exécutée, et dans quel ordre par rapport à `a` et `main` ?
2. **Question 2** : Citez deux raisons concrètes pour lesquelles ouvrir une connexion réseau ou lire un fichier de configuration dans `init()` pose problème en production et dans les tests.
3. **Mini-exercice** : Vous avez un package `config` qui lit les variables d'environnement dans `init()` et remplit une variable globale `var Current Config`. Proposez la signature d'une fonction de remplacement permettant de tester facilement des configurations différentes en parallèle (`t.Parallel()`).

---

## 6. À retenir

- `init()` s'exécute automatiquement, une seule fois par package, après l'initialisation des variables globales du package et avant `main()`, en suivant l'ordre topologique des imports.
- Un fichier ou un package peut contenir plusieurs `init()`, mais la logique ne doit jamais dépendre de l'ordre alphabétique des fichiers.
- `init()` ne prend ni paramètres ni `error` en retour : évitez toute opération d'I/O, de configuration ou d'état mutable global dans `init()`.
- Préférez des constructeurs explicites (`New...`, `Open(ctx, ...)`) appelés depuis `main()`, et réservez `init()` aux précalculs statiques purs ou aux patterns d'enregistrement standards (`import _`).

### Références fiables

- *The Go Programming Language Specification* — [Package initialization](https://go.dev/ref/spec#Package_initialization)
- *Effective Go* — [The init function](https://go.dev/doc/effective_go#init)
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi) — Mistake #4: *Overusing getters and setters* / Mistake #5: *Interface pollution* / Mistake #12: *Not knowing when to use `init` functions* (Mistake #12 dans l'édition Manning : *Project misorganization* / *init functions*)
