# 9.5. Workspaces multi-modules avec `go.work`

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 9 — Packages, modules et architecture de projet
- **Point du sommaire** : `9.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'un projet est découpé en plusieurs modules Go distincts (par exemple une application `service-api` et une bibliothèque partagée `lib-auth` dans deux dépôts séparés ou dans un monorepo), modifier simultanément la bibliothèque et l'application qui l'importe imposait autrefois d'ajouter temporairement des directives `replace` dans `go.mod`, avec le risque constant de les commiter par erreur.

Introduit en Go 1.18, le fichier **`go.work`** définit un **workspace multi-modules** : il indique à la chaîne d'outils `go` et à `gopls` de traiter un ensemble de répertoires locaux comme les modules principaux d'un même espace de travail, sans jamais toucher aux fichiers `go.mod`.

---

## 2. Explication structurée

### 2.1. Anatomie d'un fichier `go.work`

Un fichier `go.work` se place généralement dans le répertoire parent commun aux modules concernés :

```text
workspace/
├── go.work
├── app/
│   ├── go.mod      (module example.com/app)
│   └── main.go
└── pricing/
    ├── go.mod      (module example.com/pricing)
    └── pricing.go
```

Contenu de `go.work` :

```gowork
go 1.25.0

use (
	./app
	./pricing
)
```

Directives supportées dans `go.work` :
- **`go`** : version minimale de la chaîne d'outils Go utilisée pour le workspace.
- **`toolchain`** *(optionnel, Go 1.21+)* : version exacte de la chaîne d'outils recommandée pour le workspace.
- **`use`** : ajoute un répertoire contenant un `go.mod` à la liste des modules du workspace.
- **`replace`** : identique à `replace` dans `go.mod`, mais appliqué à l'ensemble du workspace sans modifier aucun `go.mod`.

### 2.2. Commandes `go work`

| Commande | Action |
| :--- | :--- |
| `go work init ./app ./pricing` | Crée un fichier `go.work` listant les modules initiaux. |
| `go work use ./billing` | Ajoute le module `./billing` à un `go.work` existant. |
| `go work use -r .` | Parcourt récursivement le répertoire courant et ajoute tous les modules trouvés. |
| `go work edit -dropuse=./billing` | Retire un module du fichier `go.work`. |
| `go work sync` | Aligne les versions de dépendances dans les `go.mod` des modules du workspace sur la build list unifiée du workspace. |

### 2.3. Résolution des dépendances en mode workspace

Lorsqu'un fichier `go.work` est détecté (dans le répertoire courant ou un répertoire parent, ou via la variable `GOWORK`) :
1. Tous les modules listés par `use` deviennent les **modules principaux** du workspace.
2. Si `app` importe `example.com/pricing`, la chaîne d'outils utilise directement le code source local de `./pricing`, même si `app/go.mod` requiert une version publiée `example.com/pricing v1.2.0`.
3. MVS calcule une **build list unifiée** en prenant le maximum des versions minimales requises sur l'ensemble des modules du workspace.
4. `gopls` (VS Code, GoLand) charge automatiquement tous les modules du workspace : la navigation « Aller à la définition », le renommage de symboles et les diagnostics traversent les frontières des modules en temps réel.

### 2.4. Variable `GOWORK` et désactivation temporaire

La variable d'environnement `GOWORK` contrôle le mode workspace :
- **Par défaut** : Go remonte l'arborescence à partir du répertoire courant jusqu'à trouver un `go.work`.
- **`go env GOWORK`** : affiche le chemin absolu du `go.work` actif (ou chaîne vide si aucun).
- **`GOWORK=off`** : désactive complètement le mode workspace pour une commande donnée.

```bash
# Tester le module ./app isolément, comme en CI (sans tenir compte de go.work)
GOWORK=off go test ./...
```

---

## 3. Pratique / Code

Scénario concret de développement simultané sur une bibliothèque `./pricing` et un service `./app` :

```bash
# Structure initiale : deux modules indépendants
mkdir -p workspace/pricing workspace/app

# 1. Créer le module pricing
cd workspace/pricing
go mod init example.com/pricing
cat <<'EOF' > pricing.go
package pricing

func ApplyVAT(cents int64, ratePercent int64) int64 {
	return cents + (cents*ratePercent)/100
}
EOF

# 2. Créer le module app qui importe pricing
cd ../app
go mod init example.com/app
cat <<'EOF' > main.go
package main

import (
	"fmt"
	"example.com/pricing"
)

func main() {
	fmt.Println(pricing.ApplyVAT(1000, 20))
}
EOF

# 3. Initialiser le workspace au niveau parent (sans modifier app/go.mod avec replace)
cd ..
go work init ./app ./pricing

# 4. Exécuter et tester depuis le répertoire workspace
go run ./app
go test ./app/... ./pricing/...
```

Résultat attendu : `1200`. Toute modification dans `pricing/pricing.go` est immédiatement visible lors de `go run ./app` sans publication Git ni directive `replace`.

---

## 4. Pièges courants et compromis

1. **Commiter `go.work` dans un dépôt mono-module ou une bibliothèque publiée** : la documentation officielle Go recommande de **ne pas commiter `go.work`** (ajoutez `go.work` et `go.work.sum` à `.gitignore`), sauf cas particulier d'un monorepo multi-modules conçu pour être toujours compilé comme un tout. En effet, `go.work` reflète une organisation locale de répertoires et peut masquer des dépendances manquantes dans les `go.mod` individuels.
2. **Oublier de tester avec `GOWORK=off` avant de pousser** : un module peut compiler dans le workspace parce qu'un autre module du workspace fournit une version plus récente d'une dépendance ou parce que la version locale de la bibliothèque n'a pas encore été publiée. Lancez toujours `GOWORK=off go test ./...` dans chaque module avant une release.
3. **Confondre `go.work` et la publication de dépendances** : `go.work` est un outil de **développement local**. Pour qu'un build CI isolé de `app` voie les changements de `pricing`, vous devez toujours publier une nouvelle version de `pricing` (tag Git SemVer) puis exécuter `go get example.com/pricing@vX.Y.Z` dans `app`.
4. **Ne pas multiplier les modules sans raison** : si deux composants changent toujours ensemble dans un même dépôt Git, un **seul module** avec plusieurs packages sous `internal/` est presque toujours plus simple qu'un monorepo multi-modules avec `go.work`.

---

## 5. Vérification

1. **Question 1** : Quel problème concret `go.work` résout-il par rapport à l'ajout de directives `replace` dans `go.mod` ?
2. **Question 2** : Pourquoi est-il recommandé de lancer `GOWORK=off go test ./...` dans un module avant d'ouvrir une pull request ?
3. **Question 3** : Dans quels cas vaut-il mieux garder un seul `go.mod` à la racine d'un dépôt plutôt que plusieurs modules coordonnés par `go.work` ?

---

## 6. À retenir

- `go.work` coordonne plusieurs modules locaux comme un seul espace de travail pour la commande `go` et `gopls`, sans modifier les fichiers `go.mod`.
- Les commandes principales sont `go work init`, `go work use`, `go work edit` et `go work sync`.
- En règle générale, ne commitez pas `go.work` dans Git et validez chaque module indépendamment avec `GOWORK=off`.
- Préférez un module unique tant que des cycles de versionnement indépendants ne sont pas strictement nécessaires.

### Références fiables

- *Go Modules Reference* — [Workspaces](https://go.dev/ref/mod#workspaces)
- *Tutorial: Getting started with multi-module workspaces* — [go.dev/doc/tutorial/workspaces](https://go.dev/doc/tutorial/workspaces)
- *Command go* — `go help work` (`pkg.go.dev/cmd/go`)
