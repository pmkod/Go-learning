# 9.7. Structuration idiomatique d'un projet Go (`cmd/`, `internal/`, `pkg/`, organisation par domaine)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 9 — Packages, modules et architecture de projet
- **Point du sommaire** : `9.7` (`sources/table_of_contents.md`)

---

## 1. Intuition

Contrairement à certains frameworks web d'autres langages, Go n'impose pas une arborescence de projet rigide. Ce degré de liberté provoque deux erreurs opposées chez les débutants : soit laisser tout le code grossir dans un seul package `main` difficile à tester, soit copier une arborescence sur-architecturée issue d'un autre écosystème (`controllers/`, `models/`, `services/`, `repositories/`, `utils/`) qui provoque des cycles d'importation et de la fragmentation inutile.

La documentation officielle Go (*Organizing a Go module*) recommande une approche **progressive et pragmatique** : partir simple, n'introduire des répertoires (`cmd/`, `internal/`) que lorsqu'ils répondent à un besoin concret, et regrouper les packages par **domaine métier** plutôt que par couche technique générique.

---

## 2. Explication structurée

### 2.1. Progression par taille et type de projet

Il n'existe pas une arborescence unique valable pour tous les projets. L'organisation doit correspondre à la nature du dépôt :

#### A. Petit outil CLI ou bibliothèque simple (1 package)
```text
mon-outil/
├── go.mod
├── main.go          # ou lib.go pour une bibliothèque
└── main_test.go
```
Pas besoin de `cmd/` ni de `internal/` tant que le projet tient proprement dans un seul package.

#### B. Service backend ou application multi-binaires (cas le plus courant en entreprise)
```text
tasksvc/
├── go.mod
├── go.sum
├── cmd/
│   ├── taskd/           # Serveur HTTP/gRPC principal (package main)
│   │   └── main.go
│   └── taskctl/         # Outil CLI d'administration (package main)
│       └── main.go
└── internal/
    ├── task/            # Domaine métier : entités, règles, interfaces de persistance
    │   ├── task.go
    │   ├── service.go
    │   └── service_test.go
    ├── store/
    │   └── memory/      # Implémentation technique de persistance (mémoire, postgres...)
    │       ├── store.go
    │       └── store_test.go
    └── httpapi/         # Couche transport HTTP (handlers, routage, DTOs)
        └── handler.go
```

### 2.2. Rôle exact des répertoires classiques (`cmd/`, `internal/`, `pkg/`)

| Répertoire | Rôle exact | Règle pratique |
| :--- | :--- | :--- |
| **`cmd/<nom>/`** | Contient un sous-répertoire par binaire exécutable (`package main`). Le nom du sous-répertoire détermine le nom du binaire généré par `go build ./cmd/<nom>`. | Garder `main.go` minimal : lecture de configuration, câblage des dépendances (*dependency injection* manuelle), lancement et arrêt gracieux. Aucune logique métier ici. |
| **`internal/`** | Code privé au module, protégé par le compilateur Go (fiche `9.6`). | Emplacement par défaut pour toute la logique d'une application ou d'un microservice. |
| **`pkg/`** | Convention historique (non reconnue par le compilateur) utilisée dans certains grands dépôts (ex. Kubernetes) pour signaler les packages destinés à être importés par d'autres modules. | **Non requis** par la documentation officielle Go (`go.dev/doc/modules/layout`). Dans une bibliothèque ou un projet mixte, placez directement les packages publics à la racine du module (ex. `client/`, `protocol/`), ce qui évite un segment `/pkg/` superflu dans les chemins d'importation. |

### 2.3. Organisation par domaine vs organisation par couche technique

Comparez ces deux découpages pour une application gérant des commandes (`order`) et des utilisateurs (`user`) :

**Découpage par couche technique (anti-pattern courant en Go)** :
```text
internal/
├── models/       # Order, User, Invoice mélangés → devient un package géant importé partout
├── repositories/ # OrderRepo, UserRepo
├── services/     # OrderService, UserService
└── handlers/     # OrderHandler, UserHandler
```
Problèmes concrets :
- Chaque fonctionnalité oblige à modifier 4 packages différents et à exporter tous les types intermédiaires.
- `models/` devient un goulot d'étranglement qui grossit indéfiniment et favorise les cycles d'importation.

**Découpage par domaine métier (idiomatique en Go)** :
```text
internal/
├── order/        # Order, Service, interface Repository, erreurs métier du domaine order
├── user/         # User, Service, interface Repository, erreurs métier du domaine user
├── store/
│   └── postgres/ # Implémente order.Repository et user.Repository
└── httpapi/      # Décode HTTP, appelle order.Service / user.Service, encode les réponses
```
Avantages concrets :
- **Forte cohésion** : tout ce qui concerne les règles métier d'une commande vit dans `internal/order`.
- **Faible couplage** : `internal/order` ne dépend ni de PostgreSQL ni de `net/http`. Il définit sa propre petite interface `Repository` côté consommateur.
- **Graphe d'importation acyclique et lisible** :
  ```text
  cmd/app ──▶ internal/httpapi ──▶ internal/order
     │                                   ▲
     └──────▶ internal/store/postgres ───┘
  ```
- **Testabilité directe** : `internal/order` se teste unitairement en quelques millisecondes avec un fake en mémoire, sans base de données ni serveur HTTP.

### 2.4. Principes d'assemblage dans `cmd/<app>/main.go`

Dans Go idiomatique, l'injection de dépendances se fait **explicitement par constructeurs** dans `main()` (sans framework de réflexion magique) :
1. `main()` appelle une fonction `run(ctx, args, stdout) error` (plus facile à tester et permettant d'exécuter les `defer` proprement avant `os.Exit`).
2. `run` charge la configuration, instancie les implémentations concrètes (`store`, clients externes), les passe aux constructeurs des services métier (`task.NewService(repo)`), puis lance l'interface (CLI ou serveur HTTP).
3. En cas d'erreur retournée par `run`, `main()` affiche l'erreur sur `os.Stderr` et termine avec `os.Exit(1)`.

---

## 3. Pratique / Code

Un squelette complet, compilable et testé d'application Go structurée de manière idiomatique (`cmd/` + `internal/` organisé par domaine) est fourni dans [`exercises/`](./exercises/) :

```text
exercises/
├── go.mod
├── cmd/
│   └── taskctl/
│       └── main.go
└── internal/
    ├── task/
    │   ├── task.go
    │   ├── service.go
    │   └── service_test.go
    └── store/
        └── memory/
            ├── store.go
            └── store_test.go
```

Architecture du module `example.com/tasksvc` :
- [`exercises/internal/task/task.go`](./exercises/internal/task/task.go) : type métier `Task` et erreurs sentinelles (`ErrNotFound`, `ErrEmptyTitle`).
- [`exercises/internal/task/service.go`](./exercises/internal/task/service.go) : interface `Repository` définie côté consommateur et logique métier `Service` (`Create`, `Complete`, `List`).
- [`exercises/internal/store/memory/store.go`](./exercises/internal/store/memory/store.go) : implémentation thread-safe (`sync.RWMutex`) de `task.Repository` stockant des copies défensives pour éviter le partage de mémoire mutable.
- [`exercises/cmd/taskctl/main.go`](./exercises/cmd/taskctl/main.go) : point d'entrée minimal qui câble `memory.NewStore()` dans `task.NewService(...)` et délègue à `run(...)`.
- [`exercises/internal/task/service_test.go`](./exercises/internal/task/service_test.go) et [`exercises/internal/store/memory/store_test.go`](./exercises/internal/store/memory/store_test.go) : tests unitaires (table-driven, isolation de copie mémoire, concurrence sous `-race`).

Exécution et validation depuis `07_idiomatic_project_layout/exercises/` :

```bash
go run ./cmd/taskctl
go vet ./...
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

1. **Suivre aveuglément des templates communautaires non officiels** : le dépôt populaire `golang-standards/project-layout` n'est **pas** un standard officiel de l'équipe Go. Il contient de nombreux répertoires (`api/`, `assets/`, `build/`, `deployments/`, `init/`, `pkg/`, `scripts/`, `web/`) inutiles pour la majorité des projets. Ne créez un répertoire que lorsque vous avez des fichiers concrets à y mettre.
2. **Mettre de la logique métier dans `cmd/<app>/main.go`** : le code dans `package main` ne peut pas être importé par d'autres packages. Gardez `cmd/` réservé au câblage et à l'interface processus (flags, signaux, codes de sortie).
3. **Créer un package `internal/utils` ou `internal/common`** : ces noms n'ont aucune frontière de responsabilité. Ce package accumule rapidement des dépendances hétérogènes et crée des cycles d'importation. Placez chaque fonction utilitaire dans le package qui l'utilise, ou créez un package au nom précis (`internal/clock`, `internal/idgen`).
4. **Retourner des pointeurs vers les structs internes d'un store en mémoire** : sans copie défensive lors de `Save`/`FindByID`, un appelant qui modifie le struct retourné corrompt silencieusement l'état interne du store et crée des *data races* en concurrence.

---

## 5. Vérification

1. **Question 1** : Pourquoi la documentation officielle Go recommande-t-elle de placer les packages métier d'un service applicatif dans `internal/` plutôt que dans `pkg/` ?
2. **Question 2** : Dans le squelette [`exercises/`](./exercises/), quel package définit l'interface `Repository` (`internal/task` ou `internal/store/memory`) et pourquoi ce choix évite-t-il un cycle d'importation ?
3. **Mini-exercice** : Ajoutez une méthode `Delete(id string) error` dans `task.Repository`, `task.Service` et `memory.Store` (dans [`exercises/`](./exercises/)), écrivez les tests correspondants (cas nominal + `ErrNotFound`), puis vérifiez avec `go test -v -race ./...`.

---

## 6. À retenir

- Commencez par une structure plate et ajoutez `cmd/` et `internal/` uniquement lorsque le projet grandit.
- `cmd/<nom>/main.go` reste mince : configuration, câblage explicite des dépendances et gestion du cycle de vie du processus.
- `internal/` protège par compilation le code privé du module ; `pkg/` est rarement nécessaire (préférez des packages directement à la racine pour une bibliothèque publique).
- Organisez `internal/` par **domaine métier** avec des interfaces définies côté consommateur pour garder un graphe d'importation acyclique, cohésif et facilement testable.

### Références fiables

- *Organizing a Go module* (documentation officielle Go) — [go.dev/doc/modules/layout](https://go.dev/doc/modules/layout)
- *Standard Package Layout* (Ben Johnson) — [gobeyond.dev/standard-package-layout](https://www.gobeyond.dev/standard-package-layout/)
- *100 Go Mistakes and How to Avoid Them* (Teiva Harsanyi) — Chapitre 2 (Code and Project Organization)
- *Let's Go* / *Let's Go Further* (Alex Edwards) — Structuration de projets web idiomatiques en Go
