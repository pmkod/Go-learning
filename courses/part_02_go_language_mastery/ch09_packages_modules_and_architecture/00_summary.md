# Synthèse — Chapitre 9 : Packages, modules et architecture de projet

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 9 — Packages, modules et architecture de projet (`9.1` à `9.7`)

---

## Points essentiels du chapitre

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[9.1 — Packages, visibilité et cycles](./01_packages_visibility_and_cycles/course.md)** | Un répertoire = un package (hors `package <nom>_test`) ; visibilité par casse (majuscule = exporté, minuscule = package entier) ; graphe d'importation strictement acyclique (DAG) ; casser un cycle par inversion de dépendance (interface côté consommateur), extraction ou fusion. |
| **[9.2 — Fonction `init()`](./02_init_function/course.md)** | Signature `func init()` sans paramètres ni retour ; ordre déterministe (packages importés en profondeur → variables globales → `init()` → `main()`) ; *blank import* (`import _`) ; éviter I/O, config et état global mutable dans `init()` au profit de constructeurs explicites (`New...`/`Open`). |
| **[9.3 — Modules, SemVer, MVS, `go.sum` et proxy](./03_modules_semver_mvs_and_proxy/course.md)** | SemVer + *Semantic Import Versioning* (`/v2` obligatoire dès `v2.0.0`) ; algorithme MVS (maximum des versions minimales requises, reproductible sans lockfile séparé) ; `go.sum` + `GOSUMDB` pour l'intégrité cryptographique ; `GOPROXY` et `GOPRIVATE`. |
| **[9.4 — Commandes de gestion de dépendances](./04_dependency_management_commands/course.md)** | `go get` (`@vX.Y.Z`, `@latest`, `@none`, `-u=patch`, `-tool`), `go mod tidy` (`-diff`), `go mod vendor` (`-mod=vendor` auto), `go mod verify`, `go mod why` ; directives `replace` (module principal uniquement), `exclude`, `retract`. |
| **[9.5 — Workspaces multi-modules (`go.work`)](./05_multi_module_workspaces/course.md)** | Développement local multi-modules sans polluer `go.mod` avec `replace` ; `go work init`, `go work use`, `go work sync` ; build list unifiée ; ne pas commiter `go.work` par défaut et tester isolément avec `GOWORK=off`. |
| **[9.6 — Répertoire `internal/`](./06_internal_directory/course.md)** | Règle appliquée par le compilateur : `<parent>/internal/...` n'est importable que dans l'arborescence de `<parent>/` ; utilisable à la racine du module et dans des sous-packages pour isoler les détails d'implémentation. |
| **[9.7 — Structuration idiomatique de projet](./07_idiomatic_project_layout/course.md)** | Progression selon la taille ; `cmd/<app>/main.go` mince (câblage explicite + `run()`) ; `internal/` par défaut ; éviter `pkg/` et `utils/` inutiles ; organisation par **domaine métier** plutôt que par couches techniques génériques. |

---

## Antisèche des commandes indispensables

```bash
# Gestion et audit des dépendances
go get example.com/pkg@v1.4.2
go get -u=patch ./...
go mod tidy
go mod verify
go list -m all
go list -m -u all
go mod why -m example.com/pkg
go mod graph

# Vendoring (builds hors ligne)
go mod vendor

# Workspaces multi-modules
go work init ./app ./lib
go work use ./autre-module
GOWORK=off go test -race ./...

# Validation qualité d'un module
test -z "$(gofmt -l .)" && go vet ./... && go test -v -race ./...
```

---

## Checklist de validation avant de passer à la Partie 3

- [ ] Je sais contrôler la visibilité d'un type/champ/méthode par la casse et résoudre un cycle d'importation par une interface définie côté consommateur.
- [ ] Je connais l'ordre d'exécution exact de `init()` et je privilégie des constructeurs explicites avec retour d'`error` pour toute I/O ou configuration.
- [ ] Je peux prédire la version choisie par MVS sur un graphe de dépendances et expliquer le rôle du suffixe `/v2`, de `go.sum`, de `GOPROXY` et de `GOPRIVATE`.
- [ ] Je maîtrise `go get`, `go mod tidy`, `go mod vendor`, `replace` et `go.work` (y compris `GOWORK=off`).
- [ ] J'ai compilé, exécuté et testé les exercices des points [`9.6`](./06_internal_directory/exercises/) (`internal/` multi-niveaux) et [`9.7`](./07_idiomatic_project_layout/exercises/) (squelette `cmd/` + `internal/` par domaine).
