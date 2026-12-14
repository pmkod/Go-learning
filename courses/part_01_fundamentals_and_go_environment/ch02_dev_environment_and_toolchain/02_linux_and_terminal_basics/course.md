# 2.2. Linux et commandes essentielles du terminal

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 2 — Environnement de développement et chaîne d'outils Go
- **Point du sommaire** : `2.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

La majorité des serveurs backend, conteneurs Docker, clusters Kubernetes et pipelines CI/CD exécutent **Linux** (et macOS partage la même famille de commandes POSIX via son terminal `zsh`/`bash`). La chaîne d'outils Go elle-même (`go build`, `go test`, `go mod`, `pprof`) a été conçue avant tout pour le terminal.

Maîtriser le shell et les commandes Unix essentielles permet de naviguer efficacement dans un projet Go, inspecter des processus, tester des requêtes HTTP, lire des logs et automatiser des tâches sans dépendre d'interfaces graphiques.

---

## 2. Explication structurée

### 2.1. Le shell, les chemins et les permissions

Le **shell** (`bash`, `zsh`, `sh`) est l'interpréteur de commandes qui lit vos instructions, résout les exécutables via la variable `PATH`, gère les redirections et lance les processus.

- **Chemins** :
  - Chemin absolu : commence par `/` (ex. `/usr/local/go/bin/go`).
  - Chemin relatif : part du répertoire courant (`.` = dossier courant, `..` = dossier parent, `~` = répertoire personnel `$HOME`).
- **Permissions POSIX (`rwx`)** : chaque fichier ou répertoire possède trois ensembles de droits : **propriétaire (`u`)**, **groupe (`g`)**, **autres (`o`)**.
  - `r` (4) = lecture ; `w` (2) = écriture ; `x` (1) = exécution (ou traversée pour un répertoire).
  - Exemple : `chmod 755 mon-binaire` accorde `rwx` au propriétaire et `r-x` au groupe et aux autres ; `chmod +x script.sh` rend un fichier exécutable.

### 2.2. Commandes essentielles classées par usage

#### Navigation et gestion des fichiers

| Commande | Rôle | Exemple concret |
| :--- | :--- | :--- |
| `pwd` | Affiche le répertoire de travail courant | `pwd` |
| `ls -la` | Liste tous les fichiers (y compris cachés `.git`, `.env`) avec permissions et tailles | `ls -la` |
| `cd <dir>` | Change de répertoire (`cd -` revient au précédent) | `cd cmd/api` |
| `mkdir -p <dir>` | Crée un répertoire et ses parents manquants | `mkdir -p internal/user` |
| `cp -r <src> <dst>` | Copie fichiers ou dossiers | `cp config.example.yaml config.yaml` |
| `mv <src> <dst>` | Déplace ou renomme un fichier/dossier | `mv old.go new.go` |
| `rm` / `rm -rf` | Supprime un fichier / un répertoire récursivement (**irréversible**) | `rm app` |

#### Lecture, recherche et traitement de texte

| Commande | Rôle | Exemple concret |
| :--- | :--- | :--- |
| `cat` / `less` | Affiche un fichier / feuillette un fichier long sans tout charger à l'écran | `less server.log` |
| `head -n 20` / `tail -n 50` | Affiche les 20 premières / 50 dernières lignes (`tail -f` suit un log en direct) | `tail -f app.log` |
| `grep -rn` | Recherche un motif récursivement avec numéros de ligne | `grep -rn "ListenAndServe" .` |
| `find` | Recherche des fichiers par nom, type ou date | `find . -name "*_test.go"` |
| `wc -l` | Compte les lignes | `find . -name "*.go" \| xargs wc -l` |

#### Processus, réseau et diagnostic (indispensables en backend Go)

| Commande | Rôle | Exemple concret |
| :--- | :--- | :--- |
| `ps aux` | Liste les processus en cours | `ps aux \| grep my-api` |
| `kill <PID>` / `kill -9 <PID>` | Envoie `SIGTERM` (arrêt propre) / `SIGKILL` (arrêt forcé) | `kill 12345` |
| `lsof -i :8080` (ou `ss -tulpn` sous Linux) | Identifie quel processus écoute sur le port TCP `8080` | `lsof -i :8080` |
| `curl -i` | Envoie une requête HTTP et affiche les en-têtes + le corps | `curl -i http://localhost:8080/healthz` |
| `which <cmd>` | Indique le chemin exact de l'exécutable résolu via `PATH` | `which go` |
| `env` / `export` | Affiche les variables d'environnement / définit une variable pour les processus enfants | `export PORT=9090` |

### 2.3. Pipes, redirections et enchaînement de commandes

La puissance du terminal Unix repose sur la composition de commandes via `stdin`, `stdout` et `stderr` :

- **Pipe (`|`)** : relie la sortie `stdout` d'une commande à l'entrée `stdin` de la suivante.
  ```bash
  go env | grep -E "GOROOT|GOPATH|GOMODCACHE"
  ```
- **Redirections** :
  - `>` : écrit `stdout` dans un fichier (écrase le fichier existant) ;
  - `>>` : ajoute `stdout` à la fin d'un fichier ;
  - `2>` : redirige `stderr` vers un fichier ;
  - `2>&1` : fusionne `stderr` dans `stdout` ;
  - `<` : alimente `stdin` à partir d'un fichier.
- **Enchaînement conditionnel via le code de sortie (`$?`)** :
  - `cmd1 && cmd2` : exécute `cmd2` uniquement si `cmd1` réussit (code de sortie `0`) ;
  - `cmd1 || cmd2` : exécute `cmd2` uniquement si `cmd1` échoue (code de sortie non nul).

```bash
# Exemple typique avant un commit Go :
gofmt -l . && go vet ./... && go test ./...
```

---

## 3. Pratique / Code

Testez directement ces commandes dans le répertoire de ce projet pour vérifier votre maîtrise du terminal :

```bash
# 1. Vérifier votre répertoire courant et le chemin du binaire go
pwd
which go
go version

# 2. Lister tous les fichiers .md du répertoire courses/
find courses -name "*.md" | sort

# 3. Filtrer les variables d'environnement Go pertinentes via un pipe
go env | grep -E "^(GOROOT|GOPATH|GOMODCACHE|GOOS|GOARCH)="

# 4. Vérifier le code de sortie de la dernière commande (0 = succès)
echo $?
```

Pour passer une variable d'environnement **uniquement pour une commande** (sans modifier la session shell courante), placez-la devant la commande :

```bash
GOOS=linux GOARCH=amd64 go env GOOS GOARCH
```

---

## 4. Pièges courants et compromis

- **`rm -rf` sans vérification** : sous Linux/macOS, `rm` ne passe pas par la corbeille. Vérifiez toujours le chemin cible (par exemple en listant d'abord avec `ls`) avant de supprimer récursivement.
- **Espaces dans les noms de répertoires** : un chemin comme `/Users/mac/Desktop/Learning/Apprentissage Go` contient un espace. Dans le shell, entourez **toujours** les variables et chemins contenant des espaces de guillemets doubles (`"$DIR"`), sinon le shell les découpe en plusieurs arguments distincts.
- **Confondre `export VAR=val` et `VAR=val cmd`** :
  - `export VAR=val` modifie la variable pour toutes les commandes suivantes du shell courant (jusqu'à la fermeture du terminal).
  - `VAR=val cmd` ne passe la variable qu'au processus `cmd` seul. C'est la forme recommandée pour des variables ponctuelles comme `GOOS=linux GOARCH=amd64 go build`.
- **Différences subtiles entre Linux (GNU) et macOS (BSD)** : certaines options de `sed`, `grep`, `date` ou `ss` (Linux) vs `lsof` (macOS/Linux) diffèrent légèrement. En contexte serveur/Docker, testez vos scripts dans un conteneur Linux si vous développez sur macOS.

---

## 5. Vérification

1. Quelle est la différence entre `>` et `>>`, et que signifie `2>&1` ?
2. Dans la commande `go vet ./... && go test ./...`, que se passe-t-il si `go vet` détecte une erreur et retourne un code de sortie non nul ?
3. Comment identifier sur macOS ou Linux quel processus bloque déjà le port TCP `8080` lorsque votre serveur Go renvoie `address already in use` ?
4. **Mini-exercice** : en une seule ligne de commande avec `find` et `wc -l`, comptez le nombre de fichiers `course.md` présents dans le dossier `courses/`.

---

## 6. À retenir

- Le shell exécute les programmes résolus dans `PATH` et permet de les composer via `stdin`, `stdout`, `stderr`, les pipes (`|`) et les redirections (`>`, `>>`, `2>`).
- L'opérateur `&&` enchaîne des étapes de vérification (`go vet && go test`) en s'arrêtant dès le premier code de sortie non nul.
- Savoir inspecter des processus (`ps`, `kill`), des ports (`lsof`/`ss`), des requêtes HTTP (`curl -i`) et des logs (`grep`, `tail -f`) est indispensable pour développer et déboguer des services Go.
- Toujours protéger les chemins contenant des espaces entre guillemets doubles dans le terminal.

---

### Références fiables

- Pages de manuel locales (`man ls`, `man grep`, `man curl`, `man zsh` / `man bash`)
- Documentation POSIX / GNU Coreutils (`www.gnu.org/software/coreutils/manual/`)
