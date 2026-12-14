# 2.7. Git et GitHub pour un projet Go

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 2 — Environnement de développement et chaîne d'outils Go
- **Point du sommaire** : `2.7` (`sources/table_of_contents.md`)

---

## 1. Intuition

En Go, Git n'est pas seulement un outil d'historique de code : il est **étroitement lié au fonctionnement des modules Go**. Les chemins de modules (`github.com/<user>/<repo>`), les versions sémantiques consommées par `go get` (tags Git `v1.2.3`) et la reproductibilité des builds dépendent directement de la manière dont un dépôt Git est structuré et versionné.

Savoir quoi commiter, quoi ignorer, comment nommer ses commits/branches et comment poser des tags SemVer évite dès le départ des erreurs classiques sur les dépôts Go.

---

## 2. Explication structurée

### 2.1. Que faut-il commiter (et ne pas commiter) dans un dépôt Go ?

| Fichier / Dossier | Versionner dans Git ? | Justification technique |
| :--- | :--- | :--- |
| `*.go`, `*_test.go`, `testdata/` | **Oui** | Code source, tests et jeux de données de test |
| `go.mod` | **Oui** | Définition du module, version Go minimale et dépendances |
| `go.sum` | **Oui** | Sommes cryptographiques garantissant l'intégrité et la reproductibilité des dépendances |
| `README.md`, `LICENSE`, `.gitignore` | **Oui** | Documentation, licence open source et règles d'exclusion |
| Binaires compilés (`app`, `*.exe`, `bin/`) | **Non** | Artefacts générés spécifiques à un OS/architecture ; gonflent inutilement l'historique Git |
| Fichiers de profilage et couverture (`*.out`, `*.prof`, `*.test`, `coverage.html`) | **Non** | Fichiers temporaires générés par `go test -coverprofile` ou `pprof` |
| Fichiers d'environnement locaux (`.env`, clés privées, certificats locaux) | **Non (critique)** | Risque de fuite de secrets (mots de passe, tokens API, clés de base de données) |
| Fichiers spécifiques à l'OS ou l'IDE (`.DS_Store`, `.idea/`, `go.work` local) | **Non** | Dépendances locales au poste du développeur (`go.work` ne doit généralement pas être commité sauf monorepo multi-modules explicitement conçu pour cela) |
| Dossier `vendor/` | **Selon politique d'équipe** | Optionnel : non commité par défaut dans la majorité des projets modernes (le proxy et `go.sum` suffisent), commité si l'organisation exige des builds totalement hors ligne |

#### Exemple de `.gitignore` adapté à un projet Go

```gitignore
# Binaires compilés et artefacts de build
/bin/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Binaires de test et fichiers de couverture / profilage
*.test
*.out
*.prof

# Workspace Go local
go.work
go.work.sum

# Secrets et configuration locale
.env
.env.local

# Fichiers système et éditeurs
.DS_Store
```

### 2.2. Flux de travail Git quotidien sur un projet Go

Les commandes essentielles d'un flux propre sur une branche de fonctionnalité :

```bash
# 1. Vérifier l'état du dépôt avant de commencer
git status

# 2. Créer une branche dédiée pour une fonctionnalité ou un correctif
git switch -c feat/add-healthcheck

# 3. Avant de commiter : vérifier formatage, analyse statique et tests
gofmt -l .
go vet ./...
go test -race ./...

# 4. Inspecter exactement les changements puis indexer de manière ciblée
git diff
git add internal/http/health.go internal/http/health_test.go

# 5. Commiter avec un message clair et précis
git commit -m "http: add /healthz endpoint and unit tests"

# 6. Pousser la branche sur GitHub pour ouvrir une Pull Request
git push -u origin feat/add-healthcheck
```

> **Convention de message de commit répandue dans l'écosystème Go** : le projet Go lui-même préfixe souvent les commits par le package concerné (`net/http: handle ...`, `cmd/api: add ...`), ou utilise *Conventional Commits* (`feat:`, `fix:`, `refactor:`, `test:`, `docs:`). L'essentiel est de choisir une convention cohérente dans le dépôt et d'expliquer **pourquoi** le changement est fait lorsque cela n'est pas évident à la lecture du diff.

### 2.3. Tags Git et versionnement sémantique (SemVer) en Go

Pour une bibliothèque ou un outil Go hébergé sur GitHub, les versions sont directement pilotées par les **tags Git annotés** respectant le format **`vMAJEUR.MINEUR.PATCH`** :

- `v0.1.0` : version initiale de développement (API encore instable) ;
- `v1.0.0` : première version stable ;
- `v1.1.0` : ajout rétrocompatible de fonctionnalités ;
- `v1.1.1` : correction de bug rétrocompatible ;
- `v2.0.0` : changement cassant (*breaking change*).

**Spécificité majeure de Go (*Semantic Import Versioning*)** : à partir de la version majeure **`v2`** (et suivantes), la spécification des modules Go impose que le chemin du module se termine par `/v2` (ex. `module github.com/acme/lib/v2`). Cette règle permet à un même programme d'importer simultanément `v1` et `v2` d'une dépendance sans conflit de symboles (approfondi en Chapitre 9).

Création et publication d'un tag annoté :

```bash
git tag -a v0.1.0 -m "Release v0.1.0: initial version"
git push origin v0.1.0
```

### 2.4. GitHub et contrôle qualité automatisé (aperçu CI)

Sur GitHub, un dépôt Go professionnel repose sur :
- **Pull Requests (PR)** pour relire chaque changement sur `main` ;
- **GitHub Actions** exécutant automatiquement à chaque PR :
  - vérification du formatage (`gofmt`) ;
  - `go vet ./...` ;
  - `go test -race ./...` ;
  - vérification des vulnérabilités (`govulncheck ./...`) ;
- **Protection de la branche `main`** empêchant de fusionner du code qui ne compile pas ou dont les tests échouent.

(La mise en place complète d'un pipeline GitHub Actions est traitée en Partie 10, Chapitre 28.)

---

## 3. Pratique / Code

Vérifiez l'état Git de ce dépôt d'apprentissage directement dans votre terminal :

```bash
# Inspecter le .gitignore du projet
cat .gitignore

# Vérifier l'état des fichiers suivis et non suivis
git status

# Consulter l'historique condensé
git log --oneline -n 10
```

Avant tout commit sur un projet Go contenant du code, vous pouvez utiliser cette commande composite de validation :

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test -race ./...
```

Explication : `gofmt -l .` affiche les fichiers non formatés ; `test -z "..."` réussit (code `0`) uniquement si cette liste est vide. Si un seul fichier n'est pas formaté, la chaîne s'arrête immédiatement avant même de lancer `go vet`.

---

## 4. Pièges courants et compromis

- **Commiter un binaire compilé (`go build` sans `-o` à la racine du dépôt)** : si vous lancez `go build .` dans un dépôt dont le module s'appelle `mon-app`, Go crée un fichier exécutable `mon-app` dans le répertoire courant. Sans vigilance lors d'un `git add .`, ce binaire de plusieurs Mo entre dans Git. Préférez `go build -o bin/mon-app .` avec `/bin/` dans `.gitignore`, et inspectez toujours `git status` avant de commiter.
- **Déplacer ou supprimer un tag Git déjà publié (`v1.x.y`)** : une fois qu'une version a été téléchargée via `proxy.golang.org` et enregistrée dans `sum.golang.org`, son empreinte cryptographique est figée publiquement. Réécrire un tag déjà publié casse la vérification `GOSUMDB` pour tous les utilisateurs. Pour corriger une erreur, publiez toujours une nouvelle version patch (`v1.0.1`) et, si besoin, rétractez l'ancienne via `retract` dans `go.mod`.
- **Utiliser `git add .` aveuglément** : risque d'inclure un `.env`, un binaire ou un fichier temporaire. Privilégiez `git status`, `git diff` et l'ajout explicite des fichiers modifiés (ou `git add -p`).
- **Omettre `go.sum` dans Git** : affaiblit la sécurité de la chaîne d'approvisionnement et empêche des builds reproductibles.

---

## 5. Vérification

1. Pourquoi ne doit-on jamais déplacer un tag Git (`v1.0.0`) après qu'il a été consommé par la chaîne d'outils Go via `proxy.golang.org` et `sum.golang.org` ?
2. Quels sont les fichiers liés aux modules Go qui doivent être commités dans Git, et lesquels doivent être ignorés dans `.gitignore` ?
3. Pourquoi le lancement de `go build .` à la racine d'un dépôt suivi par Git présente-t-il un risque avec `git add .` ?
4. Quelle commande en une ligne permet de vérifier à la fois que tous les fichiers sont formatés (`gofmt`), que `go vet` passe et que les tests passent avec le détecteur de *data races* ?

---

## 6. À retenir

- Versionnez toujours le code source, les tests, **`go.mod`** et **`go.sum`** ; ignorez les binaires compilés, fichiers de profilage/couverture, `.env` et `go.work` local dans `.gitignore`.
- En Go, les versions de modules reposent sur des **tags Git SemVer** (`v1.2.3`) qui ne doivent jamais être réécrits une fois publiés.
- Vérifiez systématiquement `gofmt`, `go vet ./...` et `go test -race ./...` avant de commiter et automatisez ces contrôles via CI (GitHub Actions).

---

### Références fiables

- *Publishing a module* — `go.dev/doc/modules/publishing`
- *Module version numbering* — `go.dev/doc/modules/version-numbers`
- *Git documentation* — `git-scm.com/doc`
