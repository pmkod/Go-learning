# 2.5. La chaîne d'outils Go (`go run`, `go build`, `go fmt`, `go vet`, `go doc`, `go test`)

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 2 — Environnement de développement et chaîne d'outils Go
- **Point du sommaire** : `2.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

Dans beaucoup d'écosystèmes, compiler, formater, vérifier statiquement, générer la documentation et lancer les tests nécessitent de choisir, installer et configurer cinq ou six outils tiers différents.

En Go, une **chaîne d'outils unifiée** est livrée nativement avec le langage sous la commande unique `go`. Maîtriser ces six sous-commandes dès le début installe immédiatement un flux de travail professionnel : écrire → formater → analyser → tester → compiler.

---

## 2. Explication structurée

### 2.1. Vue d'ensemble des commandes essentielles

| Commande | Rôle principal | Effet sur le disque | Usage typique |
| :--- | :--- | :--- | :--- |
| **`go run`** | Compile dans un répertoire temporaire et exécute immédiatement le package `main` | Aucun binaire conservé dans le projet | Développement local rapide, essais, petits scripts |
| **`go build`** | Compile un package (ou un exécutable `package main`) et ses dépendances | Produit un binaire exécutable pour `package main` ; pour une bibliothèque, vérifie la compilation et remplit le cache de build | Production d'un binaire à exécuter, distribuer ou déployer |
| **`go fmt` / `gofmt`** | Reformate le code source selon la norme officielle Go | Modifie les fichiers `.go` sur place | À chaque sauvegarde (via l'éditeur) et vérification en CI |
| **`go vet`** | Analyse statique officielle qui détecte les constructions suspectes mais syntaxiquement valides | Aucun (sortie diagnostics + code de sortie non nul en cas de problème) | Avant chaque commit et en CI |
| **`go doc`** | Affiche la documentation extraite directement du code source (stdlib, projet local ou dépendances) | Aucun | Consulter une signature ou un comportement depuis le terminal |
| **`go test`** | Compile et exécute les fichiers `*_test.go` (tests unitaires, benchmarks, fuzzing, exemples) | Aucun (met en cache les résultats des tests inchangés) | Validation continue du code |

### 2.2. Détail et options utiles de chaque commande

#### 1. `go run`
```bash
go run .              # Compile et exécute le package main du répertoire courant
go run ./cmd/api      # Exécute le binaire situé dans cmd/api
go run . --port=8080  # Passe des arguments au programme exécuté
```
> **À savoir** : préférez `go run .` à `go run main.go` dès que votre package `main` comporte plusieurs fichiers `.go`, car `go run main.go` ne compile que ce seul fichier.

#### 2. `go build`
```bash
go build .                                   # Produit un binaire portant le nom du module/dossier courant
go build -o bin/app ./cmd/app                # Choisit explicitement le chemin de sortie du binaire
go build ./...                               # Vérifie que TOUS les packages du module compilent
GOOS=linux GOARCH=amd64 go build -o bin/app . # Compilation croisée vers Linux x86-64
```
Le motif **`./...`** est une notation standard de la chaîne d'outils Go qui signifie : « le package du répertoire courant ainsi que tous les packages dans ses sous-répertoires récursivement ».

#### 3. `go fmt` vs `gofmt`
- `go fmt ./...` exécute en interne `gofmt -l -w` sur les packages Go spécifiés (réécrit les fichiers modifiés et affiche leurs noms).
- `gofmt` offre des options supplémentaires utiles en CI :
  - `gofmt -l .` : liste uniquement les fichiers mal formatés sans les modifier (utile pour faire échouer une CI si la sortie est non vide) ;
  - `gofmt -d .` : affiche le diff des modifications de formatage proposées ;
  - `gofmt -s -w .` : applique aussi certaines simplifications syntaxiques sûres (ex. `for i, _ := range s` → `for i := range s`).

#### 4. `go vet`
Le compilateur vérifie la syntaxe et les types ; **`go vet`** recherche des bugs probables qui compilent pourtant sans erreur, par exemple :
- incohérence entre les verbes `fmt.Printf` et les arguments (`fmt.Printf("%d", "texte")`) ;
- copie accidentelle d'un verrou (`sync.Mutex`) ;
- code inaccessible (*unreachable code*) ;
- étiquettes de struct (`struct tags`) mal formées ;
- résultats de `context.WithCancel` jamais annulés (*lostcancel*).

```bash
go vet ./...
go tool vet help   # Liste tous les analyseurs intégrés à go vet
```

#### 5. `go doc`
```bash
go doc fmt.Printf          # Documentation d'une fonction de la stdlib
go doc -all strings        # Documentation complète d'un package
go doc ./calc              # Documentation d'un package local de votre module
```
La documentation est générée directement à partir des commentaires placés immédiatement au-dessus d'un package, d'un type ou d'une fonction exportée (sans ligne vide entre le commentaire et la déclaration).

#### 6. `go test`
```bash
go test ./...              # Lance tous les tests du module
go test -v ./...           # Mode verbeux (affiche chaque test et sa durée)
go test -run TestAdd ./... # Filtre par expression régulière sur le nom du test
go test -race ./...        # Active le détecteur de data races (indispensable en concurrence)
go test -cover ./...       # Affiche le pourcentage de couverture par package
go test -count=1 ./...     # Force la ré-exécution sans utiliser le cache de tests
```

> **Comportement du cache de `go test`** : par défaut, si ni le code ni les entrées pertinentes n'ont changé, `go test ./...` affiche `(cached)` et retourne instantanément le résultat précédent. L'option `-count=1` désactive ce cache lorsque vous voulez forcer une nouvelle exécution.

---

## 3. Pratique / Code

Un mini-module complet muni de tests est prêt dans [`exercises/`](./exercises/) :

```text
exercises/
├── go.mod
├── main.go
└── calc/
    ├── calc.go
    └── calc_test.go
```

- [`exercises/calc/calc.go`](./exercises/calc/calc.go) expose une fonction `Average(values []float64) (float64, error)` documentée pour `go doc`.
- [`exercises/calc/calc_test.go`](./exercises/calc/calc_test.go) contient des tests unitaires vérifiant le cas nominal et le cas limite d'une slice vide.
- [`exercises/main.go`](./exercises/main.go) appelle `calc.Average` et affiche le résultat formaté.

Testez toute la chaîne d'outils dans cet ordre :

```bash
cd courses/part_01_fundamentals_and_go_environment/ch02_dev_environment_and_toolchain/05_go_toolchain/exercises

go fmt ./...
go vet ./...
go doc ./calc
go test -v -cover ./...
go run .
go build -o calc-cli . && ./calc-cli && rm calc-cli
```

---

## 4. Pièges courants et compromis

- **Lancer `go run main.go` dans un package multi-fichiers** : échoue avec `undefined: ...` pour les symboles définis dans les autres fichiers `.go` du même répertoire. Utilisez toujours `go run .` (ou le chemin du package).
- **Oublier `./...` avec `go test` ou `go vet`** : lancé sans argument, `go test` ne teste que le package du répertoire courant et ignore tous les sous-packages. Utilisez `./...` pour couvrir tout le module.
- **Confondre `go vet` et un linter complet** : `go vet` est conçu pour avoir un taux de faux positifs quasiment nul ; il ne remplace pas totalement des outils complémentaires comme `staticcheck` ou `golangci-lint` (abordés en Partie 6, Chapitre 18), mais il constitue le socle minimal obligatoire.
- **Oublier que `go test` met en cache les résultats** : si un test dépend d'une ressource externe (base de données, horloge, fichier hors du dossier courant), `go test ./...` peut renvoyer `(cached)`. Utilisez `-count=1` pour forcer une nouvelle exécution.

---

## 5. Vérification

1. Quelle est la différence pratique entre `go run .` et `go build .` ?
2. Pourquoi préfère-t-on `go run .` à `go run main.go` ?
3. Donnez un exemple concret d'erreur qui compile sans problème mais est attrapée par `go vet`.
4. Que signifie le motif `./...` dans `go test ./...`, et à quoi sert l'option `-count=1` ?
5. **Mini-exercice** : dans [`exercises/main.go`](./exercises/main.go), remplacez temporairement `%0.2f` par `%d` dans `fmt.Printf`, puis lancez `go vet ./...`. Observez le diagnostic, puis restaurez `%0.2f`.

---

## 6. À retenir

- La commande `go` regroupe nativement exécution (`go run`), compilation (`go build`), formatage (`go fmt` / `gofmt`), analyse statique (`go vet`), documentation (`go doc`) et tests (`go test`).
- Le motif **`./...`** cible le package courant et tous ses sous-packages.
- Un réflexe sain avant tout commit est d'enchaîner : `gofmt -l .`, `go vet ./...`, et `go test -race ./...`.
- Les commentaires immédiatement au-dessus des déclarations exportées constituent la documentation officielle lue par `go doc` et `pkg.go.dev`.

---

### Références fiables

- *Command `go`* — `pkg.go.dev/cmd/go`
- *Command `gofmt`* — `pkg.go.dev/cmd/gofmt`
- *Command `vet`* — `pkg.go.dev/cmd/vet`
- Aide intégrée : `go help`, `go help packages`, `go help testflag`
