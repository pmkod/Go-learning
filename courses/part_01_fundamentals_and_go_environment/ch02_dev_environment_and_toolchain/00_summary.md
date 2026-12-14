# Synthèse — Chapitre 2 : Environnement de développement et chaîne d'outils Go

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 2 — Environnement de développement et chaîne d'outils Go (`2.1` à `2.7`)

---

## Points essentiels du chapitre

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[2.1 — Ordinateur et bases OS](./01_computer_and_os_basics/course.md)** | CPU (registres, caches L1-L3), RAM, disque, réseau ; appels système (*syscalls*) vers le noyau ; processus (mémoire isolée, pile/tas, descripteurs de fichiers) vs threads OS vs goroutines ; `stdin`/`stdout`/`stderr`, codes de sortie, variables d'environnement, signaux (`SIGINT`, `SIGTERM`). |
| **[2.2 — Linux et terminal](./02_linux_and_terminal_basics/course.md)** | Navigation (`pwd`, `ls -la`, `cd`, `find`), permissions POSIX (`rwx`, `chmod`), texte (`grep`, `less`, `tail -f`), diagnostic (`ps`, `kill`, `lsof`/`ss`, `curl -i`), composition Unix (`\|`, `>`, `>>`, `2>&1`, `&&`). |
| **[2.3 — Installation et `go env`](./03_go_installation_and_config/course.md)** | Installation via `go.dev/dl` ; `GOROOT` (ne pas modifier), `GOPATH` (`$HOME/go`, ajouter `$GOPATH/bin` au `PATH`), `GOMODCACHE`, `GOPROXY`, `GOSUMDB`, `GOPRIVATE`, `GOTOOLCHAIN` ; configuration via `go env` / `go env -w`. |
| **[2.4 — Modules Go](./04_first_go_module/course.md)** | `go mod init <module-path>` ; structure de `go.mod` (`module`, `go`, `toolchain`, `require`) ; rôle cryptographique de `go.sum` ; imports internes par chemin complet du module ; `go mod tidy` et `go mod verify`. |
| **[2.5 — Chaîne d'outils Go](./05_go_toolchain/course.md)** | `go run .`, `go build ./...`, `go fmt ./...` / `gofmt -l .`, `go vet ./...`, `go doc`, `go test -v -race -cover ./...`, compilation croisée (`GOOS`/`GOARCH`), cache de tests (`-count=1`). |
| **[2.6 — VS Code, `gopls` et Delve](./06_vscode_gopls_and_delve/course.md)** | Extension officielle `golang.go` ; serveur LSP `gopls` (complétion, formatage/imports à la sauvegarde, `staticcheck`, analyses `shadow`/`unusedparams`) ; débogueur natif `dlv` (points d'arrêt, pas à pas, inspection pile et goroutines). |
| **[2.7 — Git et GitHub pour Go](./07_git_and_github_for_go/course.md)** | Commiter `*.go`, `go.mod` et `go.sum` ; ignorer binaires, `.out`/`.prof`, `.env` et `go.work` ; workflow `gofmt` + `go vet` + `go test -race` avant commit ; tags Git SemVer (`vMAJEUR.MINEUR.PATCH`) immuables une fois publiés. |

---

## Antisèche des commandes indispensables

```bash
# Inspecter l'environnement
go version
go env GOROOT GOPATH GOMODCACHE GOTOOLCHAIN

# Initialiser et entretenir un module
go mod init example.com/monprojet
go mod tidy
go mod verify

# Cycle de développement quotidien
go run .
go build -o bin/app .
go doc fmt.Printf

# Validation qualité avant commit
test -z "$(gofmt -l .)" && go vet ./... && go test -race -cover ./...
```

---

## Checklist de validation avant de passer à la Partie 2

- [ ] `go version` et `go env` fonctionnent dans mon terminal, et `$(go env GOPATH)/bin` est dans mon `PATH`.
- [ ] Je sais créer un module Go avec `go mod init`, importer un sous-package interne et expliquer le rôle de `go.mod` et `go.sum`.
- [ ] J'ai exécuté les exercices des points [`2.4`](./04_first_go_module/exercises/), [`2.5`](./05_go_toolchain/exercises/) et [`2.6`](./06_vscode_gopls_and_delve/exercises/) avec `go fmt`, `go vet`, `go test` et `go run`.
- [ ] Mon éditeur formate automatiquement à la sauvegarde via `gopls` et je sais poser un point d'arrêt avec Delve (`dlv`).
