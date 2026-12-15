# 9.4. Commandes de gestion de dépendances (`go get`, `go mod tidy`, `go mod vendor`, `replace`)

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 9 — Packages, modules et architecture de projet
- **Point du sommaire** : `9.4` (`sources/table_of_contents.md`)

---

## 1. Intuition

Au fil de la vie d'un projet Go, vous ajoutez des bibliothèques, montez des versions pour appliquer des correctifs de sécurité, retirez des dépendances devenues inutiles, testez un correctif local dans une bibliothèque interne ou préparez un build complètement hors ligne.

La chaîne d'outils Go fournit un ensemble restreint de commandes dédiées — `go get`, `go mod tidy`, `go mod vendor` et les directives `replace` / `exclude` / `retract` / `tool` — qui manipulent `go.mod` et `go.sum` de manière prévisible.

---

## 2. Explication structurée

### 2.1. `go get` : ajouter, mettre à jour ou rétrograder une dépendance

Depuis Go 1.18, `go get` modifie uniquement les dépendances du module courant (`go.mod` et `go.sum`) sans compiler ni installer de binaires exécutables (rôle réservé à `go install pkg@version`).

| Commande | Effet exact |
| :--- | :--- |
| `go get example.com/pkg` | Ajoute la dernière version stable (`@latest`) de la dépendance. |
| `go get example.com/pkg@v1.4.2` | Fixe la dépendance minimale exactement à `v1.4.2` (peut aussi rétrograder si aucune autre dépendance n'exige plus haut). |
| `go get example.com/pkg@none` | Supprime la dépendance (et rétrograde ou retire les modules qui en dépendent). |
| `go get -u ./...` | Met à jour les dépendances directes et transitives des packages du module vers les dernières versions mineures/patchs. |
| `go get -u=patch ./...` | Met à jour uniquement les versions **patch** (`v1.2.x`). |
| `go get -tool example.com/cmd/linter` | *(Go 1.24+)* Ajoute un outil exécutable via la directive `tool` dans `go.mod`, invocable ensuite par `go tool linter`. |

Note sur `go get -u` : évitez de lancer `go get -u ./...` à l'aveugle en production. Préférez cibler le module précis à mettre à jour (`go get module@version`) ou limiter aux correctifs patch (`-u=patch`), puis exécutez la suite complète de tests.

### 2.2. `go mod tidy` : synchroniser `go.mod` et `go.sum` avec le code source

`go mod tidy` analyse tous les packages (y compris les fichiers `*_test.go` et toutes les combinaisons OS/architecture pertinentes) du module courant :
1. Il ajoute dans `go.mod` toute dépendance importée par le code mais absente de `go.mod`.
2. Il supprime de `go.mod` les dépendances qui ne sont plus utilisées par aucun package du module.
3. Il met à jour `go.sum` avec les sommes manquantes et retire les entrées devenues inutiles.

Options utiles en CI :
- `go mod tidy -diff` (Go 1.23+) : affiche le diff qui serait appliqué sans modifier les fichiers, pratique pour vérifier en CI que `go.mod`/`go.sum` sont propres.

### 2.3. `go mod vendor` : embarquer les dépendances dans le dépôt

`go mod vendor` copie l'ensemble des fichiers sources des packages nécessaires à la compilation et aux tests du module principal dans un répertoire local **`vendor/`**, accompagné d'un manifeste `vendor/modules.txt`.

Fonctionnement avec les commandes `go build` / `go test` :
- Si le fichier `go.mod` indique `go 1.14` ou supérieur et qu'un répertoire `vendor/` existe à la racine du module, la chaîne d'outils utilise **automatiquement** le mode `-mod=vendor` (aucun accès réseau requis).
- Si `vendor/modules.txt` n'est plus synchronisé avec `go.mod`, Go signale une erreur explicite et vous invite à relancer `go mod vendor`.
- Pour forcer l'utilisation du cache de modules en ignorant `vendor/`, passez `-mod=readonly`.

Quand utiliser le vendoring :
- Environnements CI/CD ou serveurs de build **isolés du réseau** (*air-gapped*) sans proxy interne.
- Politiques d'audit strictes exigeant que tout le code compilé (y compris tiers) soit archivé dans le dépôt Git.
- En dehors de ces contraintes, le cache de modules + `GOPROXY` + `go.sum` suffit généralement et évite d'alourdir l'historique Git.

### 2.4. La directive `replace` (et `exclude`, `retract`)

La directive `replace` dans `go.mod` redirige un chemin de module (ou une version précise) vers une autre source : un répertoire local ou un fork distant.

```gomod
module example.com/app

go 1.25.0

require github.com/acme/sdk v1.2.0

// Redirection vers un répertoire local (développement simultané)
replace github.com/acme/sdk => ../sdk

// Redirection vers un fork corrigé (temporaire)
replace github.com/old/lib v1.0.0 => github.com/myorg/lib v1.0.1-fix
```

On peut la manipuler en ligne de commande via `go mod edit` :

```bash
go mod edit -replace github.com/acme/sdk=../sdk
go mod edit -dropreplace github.com/acme/sdk
```

**Règle critique de `replace`** :
> Les directives `replace` (et `exclude`) ne s'appliquent **que dans le module principal** (*main module*). Si votre module est une bibliothèque importée par un autre projet, vos directives `replace` sont **complètement ignorées** par les consommateurs.

Autres directives de `go.mod` :
- **`exclude`** : empêche MVS de sélectionner une version précise connue comme défectueuse dans le module principal (`exclude github.com/acme/lib v1.1.0`).
- **`retract`** : déclarée par l'auteur d'une bibliothèque dans son propre `go.mod` pour avertir les utilisateurs qu'une version déjà publiée ne doit plus être utilisée (`retract v1.0.1 // régression critique`).

### 2.5. Commandes de diagnostic et de maintenance

| Commande | Rôle |
| :--- | :--- |
| `go mod download` | Pré-télécharge les dépendances dans `GOMODCACHE` (utile dans une couche `Dockerfile` avant `COPY . .`). |
| `go mod verify` | Vérifie que le contenu de `GOMODCACHE` correspond aux hashes de `go.sum`. |
| `go mod why -m <module>` | Affiche le chemin d'importation le plus court expliquant pourquoi un module est dans le graphe. |
| `go list -m -u all` | Liste tous les modules utilisés en indiquant si une version plus récente existe (`[v1.5.0]`). |
| `go clean -modcache` | Vide entièrement le cache local des modules (`GOMODCACHE`). |

---

## 3. Pratique / Code

### Workflow type d'ajout, vérification et mise à jour

```bash
# 1. Ajouter une dépendance précise
go get golang.org/x/sync@v0.10.0

# 2. Nettoyer go.mod et go.sum après écriture du code
go mod tidy

# 3. Vérifier l'intégrité locale et lancer les tests
go mod verify
go test -race ./...

# 4. Vérifier les mises à jour disponibles sans rien modifier
go list -m -u all
```

### Utilisation dans un `Dockerfile` multi-étapes (optimisation du cache)

```dockerfile
FROM golang:1.25 AS builder
WORKDIR /src

# Copie uniquement les descripteurs de dépendances pour profiter du cache Docker
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN CGO_ENABLED=0 go build -o /out/app ./cmd/app
```

---

## 4. Pièges courants et compromis

1. **Laisser un `replace => ../local-lib` dans un commit Git** : le build fonctionne sur votre poste mais échoue immédiatement en CI et chez les autres développeurs. Pour travailler localement sur plusieurs modules en parallèle sans polluer `go.mod`, utilisez un workspace **`go.work`** (fiche `9.5`).
2. **Mettre un `replace` dans une bibliothèque publiée** : les utilisateurs de votre bibliothèque ne bénéficieront pas de ce `replace`, ce qui crée des comportements divergents entre vos tests locaux et les projets consommateurs.
3. **Oublier `go mod vendor` après `go get` ou `go mod tidy`** : si le dépôt utilise `vendor/`, toute modification de `go.mod` doit être suivie de `go mod vendor`, sinon les builds ultérieurs échoueront avec une erreur d'incohérence.
4. **Compromis `vendor/` vs `go mod download`** : commiter `vendor/` rend les builds 100 % autonomes hors réseau mais gonfle la taille du dépôt Git et les diffs de pull requests. Dans la majorité des projets modernes, un cache CI sur `GOMODCACHE` ou un proxy privé (ex. Athens, Artifactory) offre un meilleur compromis.

---

## 5. Vérification

1. **Question 1** : Quelle est la différence entre `go get github.com/foo/bar@v1.2.0` et `go install github.com/foo/bar/cmd/cli@v1.2.0` depuis Go 1.18 ?
2. **Question 2** : Vous ajoutez `replace github.com/ext/lib => github.com/monorg/lib v1.0.1` dans le `go.mod` de votre bibliothèque `github.com/monorg/mylib`. Un autre service importe `mylib`. Quelle version de `github.com/ext/lib` ce service va-t-il compiler ?
3. **Mini-exercice** : Écrivez la séquence de commandes permettant de vérifier en CI (sans modifier les fichiers du dépôt) que `go.mod`/`go.sum` sont synchronisés, que les archives téléchargées correspondent à `go.sum`, et que tous les tests passent avec le détecteur de races.

---

## 6. À retenir

- `go get` gère les versions dans `go.mod` (`@vX.Y.Z`, `@latest`, `@none`, `-u=patch`, `-tool`), tandis que `go install` installe des binaires.
- `go mod tidy` maintient `go.mod` et `go.sum` exactement alignés avec les imports du code source.
- `go mod vendor` matérialise les dépendances dans `vendor/` pour les builds hors ligne ; Go active `-mod=vendor` automatiquement lorsque le répertoire est présent.
- `replace` n'agit que dans le module principal : ne commitez jamais de `replace` vers un chemin local (préférez `go.work`).

### Références fiables

- *Go Modules Reference* — [Managing dependencies](https://go.dev/doc/modules/managing-dependencies) et [go.mod file reference](https://go.dev/ref/mod#go-mod-file)
- *Command go* — `go help get`, `go help mod tidy`, `go help mod vendor`, `go help mod edit` (`pkg.go.dev/cmd/go`)
- *Go 1.24 Release Notes* — [Tool dependencies (`tool` directive)](https://go.dev/doc/go1.24#tools)
