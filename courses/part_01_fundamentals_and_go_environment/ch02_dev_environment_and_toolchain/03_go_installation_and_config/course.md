# 2.3. Installation de Go et configuration (`GOROOT`, `GOPATH`, `GOMODCACHE`, `go env`)

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 2 — Environnement de développement et chaîne d'outils Go
- **Point du sommaire** : `2.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Avant d'écrire et de compiler des modules Go, il est essentiel de comprendre où sont installés le compilateur, la bibliothèque standard, le cache des dépendances téléchargées et les outils CLI compilés avec `go install`.

Historiquement, Go imposait de placer tout son code source dans un répertoire unique (`GOPATH/src`). **Ce n'est plus le cas depuis les Go Modules (Go 1.11+ / défaut depuis Go 1.16)**. Aujourd'hui, vous pouvez placer vos projets **n'importe où sur votre disque**, tandis que `GOROOT`, `GOPATH`, `GOMODCACHE` et `GOTOOLCHAIN` gardent chacun un rôle précis qu'il faut connaître pour éviter les erreurs de configuration.

---

## 2. Explication structurée

### 2.1. Installation recommandée par système d'exploitation

La source officielle de téléchargement est **`go.dev/dl`**.

| Système | Méthode officielle / recommandée | Emplacement par défaut de `go` |
| :--- | :--- | :--- |
| **macOS** | Installeur `.pkg` officiel (`go.dev/dl`) ou Homebrew (`brew install go`) | `/usr/local/go/bin` (installeur officiel) ou `/opt/homebrew/bin` / `/usr/local/bin` (Homebrew) |
| **Linux** | Archive `.tar.gz` officielle décompressée dans `/usr/local/go` (`rm -rf /usr/local/go && tar -C /usr/local -xzf go1.x.y.linux-amd64.tar.gz`) | `/usr/local/go/bin` (à ajouter au `PATH`) |
| **Windows** | Installeur `.msi` officiel (`go.dev/dl`) | `C:\Program Files\Go\bin` (ajouté automatiquement au `PATH`) |

> **Remarque pratique (Linux)** : les paquets `golang` fournis par certains gestionnaires de paquets système (`apt` sur Debian/Ubuntu LTS par exemple) ont souvent plusieurs versions de retard par rapport aux releases officielles de Go. Utiliser l'archive officielle `go.dev/dl` garantit une version récente et supportée.

### 2.2. Les variables clés de l'environnement Go

La commande `go env` affiche l'ensemble des variables utilisées par la chaîne d'outils Go. Voici les plus importantes :

| Variable | Rôle exact | Valeur typique (macOS/Linux) | Doit-on la modifier ? |
| :--- | :--- | :--- | :--- |
| **`GOROOT`** | Répertoire d'installation de Go lui-même (compilateur, outils standards, code source de la bibliothèque standard) | `/usr/local/go` ou `/usr/local/Cellar/go/1.x.y/libexec` | **Non** : déterminé automatiquement par le binaire `go`. Le forcer manuellement est une source fréquente de conflits lors des mises à jour. |
| **`GOPATH`** | Répertoire de travail global de Go utilisé aujourd'hui pour le cache des modules (`pkg/mod`) et les binaires installés via `go install` (`bin/`) | `$HOME/go` (`%USERPROFILE%\go` sous Windows) | Rarement. Par contre, il faut ajouter **`$(go env GOPATH)/bin`** à votre `PATH` système pour exécuter les outils installés (`gopls`, `dlv`, `staticcheck`, etc.). |
| **`GOMODCACHE`** | Répertoire où Go télécharge et met en cache les modules externes en lecture seule | `$GOPATH/pkg/mod` (soit `$HOME/go/pkg/mod`) | Rarement (utile en CI/CD ou Docker pour partager un cache entre builds). |
| **`GOBIN`** | Répertoire cible où `go install` place les binaires compilés | Vide par défaut (utilise alors `$GOPATH/bin`) | Optionnel ; par défaut `$GOPATH/bin` convient très bien. |
| **`GOPROXY`** | URL(s) du proxy de modules utilisé pour télécharger les dépendances | `https://proxy.golang.org,direct` | Uniquement si votre organisation utilise un proxy privé interne (Artifactory, Athens, etc.). |
| **`GOSUMDB`** | Base de sommes cryptographiques pour vérifier l'intégrité des modules | `sum.golang.org` | Uniquement en réseau isolé ou avec des modules internes (utiliser plutôt `GOPRIVATE`). |
| **`GOPRIVATE`** | Motifs de chemins de modules privés qui ne doivent jamais transiter par `GOPROXY` ni `GOSUMDB` | Vide par défaut | Oui en entreprise (ex. `github.com/mon-org/*`). |
| **`GOTOOLCHAIN`** | Contrôle la gestion automatique de la version de la chaîne d'outils Go lorsqu'un `go.mod` demande une version plus récente (introduit en Go 1.21) | `auto` par défaut | Laisser `auto` dans la majorité des cas, ou `local` dans un environnement hors ligne / strictement figé. |

### 2.3. Configurer votre `PATH` pour les outils Go

Lorsque vous installerez des outils de développement avec `go install` (par exemple `dlv`, `staticcheck`, `govulncheck`), Go place les exécutables dans `$(go env GOPATH)/bin`. Pour pouvoir les lancer directement depuis n'importe quel répertoire, ajoutez cette ligne à votre fichier de profil shell (`~/.zshrc` sur macOS, `~/.bashrc` sur Linux) :

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Puis rechargez la configuration (`source ~/.zshrc` ou ouvrez un nouveau terminal).

### 2.4. Lire et modifier la configuration avec `go env`

Go fournit un fichier de configuration persistant (dont le chemin est donné par `go env GOENV`) modifiable proprement sans polluer les variables d'environnement globales du shell :

```bash
# Afficher toutes les variables Go
go env

# Afficher une ou plusieurs variables précises
go env GOROOT GOPATH GOMODCACHE GOTOOLCHAIN

# Afficher le chemin du fichier de configuration persistant de Go
go env GOENV

# Définir durablement une variable dans GOENV (ex. dépôts privés)
go env -w GOPRIVATE=github.com/mon-entreprise/*

# Réinitialiser une variable à sa valeur par défaut
go env -u GOPRIVATE
```

> **Priorité** : une variable définie dans le shell (`export GOPROXY=...` ou préfixe `GOOS=linux go build`) a toujours priorité sur la valeur enregistrée dans `go env -w`.

---

## 3. Pratique / Code

Exécutez cette séquence de vérification sur votre poste pour valider l'installation et la configuration :

```bash
# 1. Vérifier la version exacte de Go installée
go version

# 2. Vérifier les variables fondamentales
go env GOROOT GOPATH GOMODCACHE GOBIN GOPROXY GOSUMDB GOTOOLCHAIN

# 3. Vérifier si $(go env GOPATH)/bin est présent dans votre PATH
echo "$PATH" | tr ':' '\n' | grep "$(go env GOPATH)/bin" || echo "À ajouter au PATH"
```

Sur cette machine de travail, `go version` retourne `go1.25.6 darwin/amd64` et :
- `GOROOT` pointe vers l'installation Go gérée par Homebrew ;
- `GOPATH` vaut `$HOME/go` ;
- `GOMODCACHE` vaut `$HOME/go/pkg/mod` ;
- `GOPROXY` vaut `https://proxy.golang.org,direct` ;
- `GOSUMDB` vaut `sum.golang.org` ;
- `GOTOOLCHAIN` vaut `auto`.

---

## 4. Pièges courants et compromis

- **Placer ses nouveaux projets dans `$GOPATH/src`** : cette organisation héritée de Go < 1.11 n'est plus nécessaire ni recommandée. Placez vos projets dans votre répertoire habituel de développement (par exemple `~/projects/mon-service`) et initialisez-y un module avec `go mod init`.
- **Définir manuellement `GOROOT` dans `.zshrc`/`.bashrc`** : si vous mettez Go à jour plus tard dans un autre répertoire, un `GOROOT` codé en dur provoque des erreurs de version incohérente entre le binaire `go` et la bibliothèque standard. Ne fixez jamais `GOROOT` manuellement sauf cas très spécifique.
- **Oublier `$(go env GOPATH)/bin` dans `PATH`** : après un `go install ...@latest`, le terminal répond `command not found` alors que le binaire a bien été compilé.
- **Modifier les fichiers dans `GOMODCACHE`** : Go crée les répertoires dans `GOMODCACHE` en lecture seule pour préserver l'intégrité des sommes de contrôle (`go.sum`). Pour nettoyer le cache en cas de besoin, utilisez `go clean -modcache` plutôt que `rm -rf` manuel.
- **Compromis `GOTOOLCHAIN=auto` vs `GOTOOLCHAIN=local`** :
  - `auto` garantit qu'un projet déclarant une version plus récente dans `go.mod` compile automatiquement avec la bonne toolchain téléchargée et vérifiée par Go.
  - `local` interdit tout téléchargement automatique de toolchain (utile en environnement d'entreprise air-gapped ou en CI strictement reproductible sur une image Docker donnée).

---

## 5. Vérification

1. Quelle est la différence entre `GOROOT`, `GOPATH` et `GOMODCACHE` ?
2. Pourquoi est-il déconseillé de fixer manuellement `GOROOT` dans son fichier `~/.zshrc` ou `~/.bashrc` ?
3. À quoi sert l'ajout de `$(go env GOPATH)/bin` dans la variable système `PATH` ?
4. Quelle commande permet de nettoyer proprement le cache des modules téléchargés ?

---

## 6. À retenir

- **`GOROOT`** désigne l'installation de Go elle-même (gérée automatiquement, à ne pas surcharger manuellement).
- **`GOPATH`** (`$HOME/go` par défaut) sert aujourd'hui au cache des modules (`GOMODCACHE=$GOPATH/pkg/mod`) et aux binaires installés via `go install` (`$GOPATH/bin`).
- Vos projets Go peuvent vivre **n'importe où sur le disque** grâce aux Go Modules.
- `go env` (lecture), `go env -w` (écriture persistante) et `go env -u` (réinitialisation) constituent l'interface officielle pour inspecter et ajuster la configuration Go.

---

### Références fiables

- *Download and install Go* — `go.dev/doc/install`
- *Go Toolchains* — `go.dev/doc/toolchain`
- Aide intégrée : `go help environment` et `go help gopath`
