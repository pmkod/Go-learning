# 2.4. Premier module Go (`go mod init`) et structure de `go.mod` / `go.sum`

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 2 — Environnement de développement et chaîne d'outils Go
- **Point du sommaire** : `2.4` (`sources/table_of_contents.md`)

---

## 1. Intuition

Tout projet Go réel a besoin d'une identité unique pour ses packages internes et d'un mécanisme fiable pour déclarer, versionner et vérifier ses dépendances externes afin qu'une compilation produise le même résultat sur votre machine, celle d'un collègue et un serveur CI.

En Go, cette unité de gestion et de versionnement s'appelle un **module**. Il est défini par un fichier **`go.mod`** placé à la racine du projet et complété automatiquement par un fichier **`go.sum`** dès que le module dépend de modules externes.

---

## 2. Explication structurée

### 2.1. Hiérarchie : dépôt, module, package, fichier

Il est important de distinguer quatre niveaux dès le début :

| Niveau | Définition exacte en Go | Exemple |
| :--- | :--- | :--- |
| **Dépôt (*repository*)** | Dépôt de contrôle de version (ex. Git) ; contient généralement un seul module à sa racine | `github.com/acme/orders` |
| **Module** | Ensemble de packages Go versionnés ensemble, délimité par un fichier `go.mod` à sa racine | `module github.com/acme/orders` |
| **Package** | Ensemble des fichiers `.go` d'un même répertoire partageant la même déclaration `package <nom>` | `internal/pricing` |
| **Fichier source** | Fichier `.go` appartenant à un package | `internal/pricing/tax.go` |

### 2.2. Créer un module avec `go mod init`

Pour initialiser un nouveau module dans le répertoire courant :

```bash
go mod init <module-path>
```

**Comment choisir `<module-path>` ?**
- **Projet publié ou hébergé sur GitHub/GitLab** : utilisez l'URL du dépôt sans le schéma `https://`, par exemple `github.com/votre-compte/mon-projet`. Cela permet à `go get` et `pkg.go.dev` de localiser le module directement.
- **Projet purement local ou d'exercice** : utilisez un préfixe non ambigu qui ne risque pas d'entrer en conflit avec la bibliothèque standard (qui n'a pas de point dans le premier segment), par exemple `example.com/firstmodule` ou `local/firstmodule`.
- **Conventions de chemin** : minuscules uniquement, pas d'espaces, pas de caractères accentués.

### 2.3. Anatomie complète d'un fichier `go.mod`

Voici un exemple annoté de fichier `go.mod` moderne :

```gomod
module example.com/firstmodule

go 1.25.0

toolchain go1.25.6

require (
	golang.org/x/sync v0.10.0
	golang.org/x/sys v0.28.0 // indirect
)
```

Directives principales (spécification officielle `go.dev/ref/mod`) :

1. **`module`** : déclare le chemin racine du module. Tous les packages internes du projet seront importés relativement à ce préfixe (ex. `example.com/firstmodule/greet`).
2. **`go`** : indique la version minimale du langage Go requise pour compiler ce module (ex. `go 1.25.0`). Le compilateur applique la sémantique de langage correspondant à cette version.
3. **`toolchain`** *(optionnel, Go 1.21+)* : suggère la version exacte de la chaîne d'outils Go à utiliser (jamais inférieure à la directive `go`).
4. **`require`** : liste les dépendances externes et leur version minimale requise (versionnement sémantique *SemVer* `vMAJEUR.MINEUR.PATCH`).
   - Une dépendance directe est importée directement par votre code.
   - Le commentaire `// indirect` signale une dépendance transitive (requise par une de vos dépendances directes, ou présente dans `go.mod` sans import direct).
5. **Autres directives avancées** (approfondies en Partie 2, Chapitre 9) :
   - `replace` : redirige temporairement un module vers un répertoire local ou un fork (uniquement pris en compte dans le module principal) ;
   - `exclude` : interdit une version précise d'une dépendance ;
   - `retract` : signale aux utilisateurs d'une bibliothèque publiée qu'une version publiée ne doit plus être utilisée ;
   - `tool` *(introduit en Go 1.24)* : déclare des outils exécutables suivis par le module (`go tool`).

### 2.4. Rôle exact de `go.sum`

Dès que votre module utilise au moins une dépendance externe, la chaîne d'outils Go crée et met à jour le fichier **`go.sum`** à côté de `go.mod`.

Exemple de lignes dans `go.sum` :

```text
golang.org/x/sync v0.10.0 h1:3NQrjMpgggwD2Estate...=
golang.org/x/sync v0.10.0/go.mod h1:Czt+wKu1gCyEFDUtn0jG5QVvpJ6rzVqr5aXyt9drQfk=
```

Chaque dépendance y figure généralement sur **deux lignes** :
- le hash SHA-256 (`h1:...`) de l'archive complète du code source du module ;
- le hash SHA-256 du fichier `go.mod` seul (utilisé lors de la résolution du graphe de dépendances).

**Point essentiel** : `go.sum` n'est **pas** un fichier de verrouillage (*lockfile*) au sens de `package-lock.json` ou `poetry.lock` :
- le choix exact des versions est déjà déterministe et stocké dans **`go.mod`** (via l'algorithme *Minimal Version Selection*, étudié en Chapitre 9) ;
- `go.sum` est une **base de sommes cryptographiques** vérifiant qu'aucun module téléchargé n'a été altéré entre deux machines ou deux builds.

### 2.5. Commandes de base pour maintenir un module

- `go mod init <path>` : crée `go.mod`.
- `go get <module>@<version>` (ou `@latest`) : ajoute ou met à jour une dépendance.
- `go mod tidy` : synchronise `go.mod` et `go.sum` avec les imports réels du code source (ajoute les dépendances manquantes, retire celles qui ne sont plus utilisées).
- `go mod verify` : vérifie que le contenu en cache local (`GOMODCACHE`) correspond toujours exactement aux hashes enregistrés dans `go.sum`.

---

## 3. Pratique / Code

Un module complet et exécutable avec un sous-package interne est disponible dans [`exercises/`](./exercises/) :

```text
exercises/
├── go.mod
├── main.go
└── greet/
    └── greet.go
```

- [`exercises/go.mod`](./exercises/go.mod) :
  ```gomod
  module example.com/firstmodule

  go 1.25.0
  ```
- [`exercises/greet/greet.go`](./exercises/greet/greet.go) :
  ```go
  package greet

  import "fmt"

  // Message retourne un message d'accueil formaté pour le nom fourni.
  func Message(name string) string {
  	if name == "" {
  		return "Bonjour, ingénieur Go !"
  	}
  	return fmt.Sprintf("Bonjour, %s !", name)
  }
  ```
- [`exercises/main.go`](./exercises/main.go) :
  ```go
  package main

  import (
  	"fmt"

  	"example.com/firstmodule/greet"
  )

  func main() {
  	fmt.Println(greet.Message("Monde"))
  }
  ```

Exécution depuis le terminal :

```bash
cd courses/part_01_fundamentals_and_go_environment/ch02_dev_environment_and_toolchain/04_first_go_module/exercises
go run .
```

Remarquez comment `main.go` importe le package local via le chemin complet du module : `"example.com/firstmodule/greet"`. En Go, on n'utilise **pas** d'imports relatifs comme `"./greet"`.

---

## 4. Pièges courants et compromis

- **Utiliser des imports relatifs (`import "./greet"`)** : invalide dans un module Go. Tous les imports internes doivent utiliser `<module-path>/<sous-repertoire>`.
- **Ignorer `go.sum` dans `.gitignore`** : erreur classique de débutant. `go.sum` doit **toujours être commité dans Git** (au même titre que `go.mod`), afin que toute l'équipe et la CI vérifient les mêmes sommes cryptographiques.
- **Modifier `go.sum` à la main** : ne jamais éditer `go.sum` manuellement ; laissez `go get` et `go mod tidy` le gérer.
- **Créer plusieurs `go.mod` dans un même dépôt sans raison forte** : un dépôt multi-modules complique le versionnement et les mises à jour internes. Par défaut, un dépôt = un seul `go.mod` à la racine.
- **Absence de `go.sum` quand il n'y a aucune dépendance externe** : c'est tout à fait normal ! Tant qu'un module n'utilise que la bibliothèque standard, aucun `go.sum` n'est généré.

---

## 5. Vérification

1. Quelle est la différence entre un **module** Go et un **package** Go ?
2. Pourquoi `go.sum` doit-il toujours être commité dans Git, même si les versions des dépendances figurent déjà dans `go.mod` ?
3. Comment importe-t-on un package situé dans le répertoire `internal/mathutil` d'un module déclaré `module github.com/acme/calc` ?
4. **Mini-exercice** : créez un dossier temporaire en dehors du dépôt, initialisez un module `example.com/demo` avec `go mod init`, ajoutez un `main.go` minimal et exécutez `go run .` puis `go mod tidy`.

---

## 6. À retenir

- Un **module Go** regroupe un ensemble de packages versionnés ensemble et commence par `go mod init <module-path>`.
- **`go.mod`** définit l'identité du module, la version minimale de Go et la liste des dépendances.
- **`go.sum`** stocke les sommes cryptographiques SHA-256 des dépendances pour garantir l'intégrité des builds ; il doit être versionné dans Git.
- Les packages internes s'importent toujours via `<module-path>/<chemin-du-package>`, jamais par chemin relatif.
- `go mod tidy` maintient `go.mod` et `go.sum` propres et synchronisés avec les imports réels.

---

### Références fiables

- *Tutorial: Create a Go module* — `go.dev/doc/tutorial/create-module`
- *Go Modules Reference* — `go.dev/ref/mod`
- Aide intégrée : `go help modules`, `go help go.mod`, `go help module-auth`
