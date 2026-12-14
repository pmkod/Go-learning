# 2.6. Visual Studio Code, `gopls` et débogage avec Delve (`dlv`)

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 2 — Environnement de développement et chaîne d'outils Go
- **Point du sommaire** : `2.6` (`sources/table_of_contents.md`)

---

## 1. Intuition

La chaîne d'outils `go` en ligne de commande suffit à compiler et tester un programme, mais développer efficacement un projet de taille réelle nécessite trois capacités intégrées dans l'éditeur :
1. **analyse en temps réel** (complétion, navigation vers les définitions, refactoring, diagnostics immédiats d'erreurs de types et d'analyse statique) ;
2. **formatage et gestion automatique des imports** à chaque sauvegarde ;
3. **débogage interactif pas à pas** (points d'arrêt, inspection des variables et de la pile d'appels, suivi des goroutines) lorsque les logs seuls ne suffisent plus à comprendre un bug.

En Go, ces trois rôles reposent sur l'extension officielle **Go pour VS Code**, le serveur de langage officiel **`gopls`** et le débogueur dédié à Go **`dlv` (Delve)**.

---

## 2. Explication structurée

### 2.1. Architecture de l'environnement d'édition Go

```text
Visual Studio Code (+ extension officielle golang.go)
        │
        ├── Protocole LSP ──▶ gopls (serveur de langage officiel Go)
        │                       • complétion, navigation, renommage sûr
        │                       • formatage & organisation des imports
        │                       • diagnostics de compilation et analyseurs statiques
        │
        └── Protocole DAP ──▶ dlv / Delve (débogueur natif Go)
                                • points d'arrêt (breakpoints), pas à pas
                                • inspection des variables, expressions, pile et goroutines
```

- **LSP (*Language Server Protocol*)** : protocole standard permettant à `gopls` de fonctionner aussi bien dans VS Code que dans Neovim, Helix, Emacs ou Zed.
- **DAP (*Debug Adapter Protocol*)** : protocole permettant à Delve (`dlv dap`) de piloter une session de débogage directement depuis l'interface graphique de VS Code.

### 2.2. Installation des outils (`gopls`, `dlv`, `staticcheck`)

1. Installez l'extension officielle **Go** (`golang.go`, éditée par *Go Team at Google*) dans Visual Studio Code.
2. Installez (ou mettez à jour) les outils binaires dans `$(go env GOPATH)/bin` :
   - soit via la palette de commandes VS Code : `Go: Install/Update Tools` ;
   - soit directement depuis le terminal :

```bash
go install golang.org/x/tools/gopls@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install honnef.co/go/tools/cmd/staticcheck@latest
```

Vérifiez ensuite que ces binaires sont accessibles dans votre `PATH` :

```bash
gopls version
dlv version
```

### 2.3. Configuration recommandée dans VS Code (`settings.json`)

Voici une configuration concise et éprouvée pour travailler en Go dans VS Code :

```json
{
  "[go]": {
    "editor.formatOnSave": true,
    "editor.codeActionsOnSave": {
      "source.organizeImports": "explicit"
    }
  },
  "go.useLanguageServer": true,
  "go.lintTool": "staticcheck",
  "go.lintOnSave": "package",
  "gopls": {
    "ui.semanticTokens": true,
    "analyses": {
      "unusedparams": true,
      "shadow": true
    },
    "staticcheck": true
  }
}
```

Ce que fait concrètement cette configuration :
- **`editor.formatOnSave`** + **`source.organizeImports`** : applique le formatage standard (`gofmt`) et ajoute/supprime automatiquement les imports à chaque sauvegarde.
- **`gopls.analyses.unusedparams`** : signale les paramètres de fonction jamais utilisés.
- **`gopls.analyses.shadow`** : alerte en cas de masquage accidentel d'une variable dans un bloc interne (piège fréquent avec `:=` en Go).
- **`staticcheck`** : active des analyses statiques plus poussées que `go vet` directement dans l'éditeur.

### 2.4. Déboguer avec Delve (`dlv`) — en CLI et dans VS Code

Pourquoi un débogueur spécifique à Go plutôt que `gdb` ?
Parce que les binaires Go embarquent un runtime avec des **goroutines** multiplexées sur des threads OS, des piles dynamiques et des types composites (slices, strings, maps, interfaces) que `gdb` interprète mal. **Delve (`dlv`)** comprend nativement les goroutines, les types Go et les métadonnées du compilateur Go.

#### Utilisation de Delve en ligne de commande (utile en SSH ou hors IDE)

```bash
# Compiler avec optimisations désactivées et lancer le débogueur sur le package courant
dlv debug .

# Déboguer un test précis
dlv test ./calc -- -test.run TestAverage
```

Commandes interactives essentielles dans la console `dlv` :

| Commande `dlv` | Raccourci | Action |
| :--- | :--- | :--- |
| `break main.go:18` | `b main.go:18` | Pose un point d'arrêt à la ligne 18 de `main.go` |
| `continue` | `c` | Exécute jusqu'au prochain point d'arrêt |
| `next` | `n` | Passe à la ligne suivante (sans entrer dans les fonctions appelées) |
| `step` | `s` | Entre dans la fonction appelée sur la ligne courante |
| `stepout` | `so` | Sort de la fonction courante |
| `print x` | `p x` | Évalue et affiche la valeur de la variable ou expression `x` |
| `locals` | — | Affiche toutes les variables locales du cadre courant |
| `stack` | `bt` | Affiche la pile d'appels (*stack trace*) |
| `goroutines` | `grs` | Liste toutes les goroutines actives |
| `quit` | `q` | Quitte Delve |

#### Utilisation dans VS Code (`.vscode/launch.json`)

Pour déboguer avec arguments personnalisés ou variables d'environnement dans VS Code :

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Go Package",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}",
      "args": []
    }
  ]
}
```

De plus, dans tout fichier `*_test.go`, VS Code affiche automatiquement des liens **`run test | debug test`** au-dessus de chaque fonction `TestXxx`, permettant de lancer Delve sur un seul test en un clic.

---

## 3. Pratique / Code

Un programme de démonstration dédié au débogage est disponible dans [`exercises/main.go`](./exercises/main.go) (avec son [`exercises/go.mod`](./exercises/go.mod)). Il calcule le total et le maximum d'une série de mesures avec un filtre de seuil.

```go
package main

import "fmt"

type Summary struct {
	Count int
	Sum   int
	Max   int
}

func summarizeAbove(values []int, threshold int) Summary {
	var s Summary
	for _, v := range values {
		if v <= threshold {
			continue
		}
		if s.Count == 0 || v > s.Max {
			s.Max = v
		}
		s.Sum += v
		s.Count++
	}
	return s
}

func main() {
	readings := []int{4, 12, 7, 25, 9, 18}
	summary := summarizeAbove(readings, 10)
	fmt.Printf("count=%d sum=%d max=%d\n", summary.Count, summary.Sum, summary.Max)
}
```

**Manipulation recommandée** :
1. Ouvrez [`exercises/main.go`](./exercises/main.go) dans VS Code (ou lancez `dlv debug .` dans `exercises/`).
2. Posez un point d'arrêt sur la ligne `if v <= threshold {` à l'intérieur de `summarizeAbove`.
3. Avancez pas à pas (`n` / `F10`) et observez l'évolution des champs de `s` (`Count`, `Sum`, `Max`) et de `v` à chaque itération.

---

## 4. Pièges courants et compromis

- **Ouvrir un répertoire parent contenant plusieurs modules sans `go.work` dans VS Code** : si le dossier racine ouvert dans VS Code contient plusieurs projets Go indépendants (comme ce dossier `courses/` qui contient plusieurs petits modules `exercises/`), `gopls` peut afficher un avertissement indiquant que plusieurs modules coexistent. Solution : ouvrir directement le dossier du module concerné, ou configurer un fichier `go.work` (vu en Chapitre 9).
- **Déboguer un binaire compilé normalement avec optimisations** : le compilateur Go applique par défaut l'*inlining* et des optimisations de registres qui peuvent rendre certaines variables invisibles au débogueur. `dlv debug` passe automatiquement `-gcflags="all=-N -l"` pour désactiver optimisations et *inlining* ; si vous compilez manuellement un binaire destiné à `dlv exec`, ajoutez explicitement ce flag.
- **Compromis `dlv` vs logs structurés / tests ciblés** : Delve est très efficace pour inspecter un état local complexe ou un blocage de goroutines en développement. Pour les bugs concurrents sensibles au timing (*race conditions*), poser des points d'arrêt modifie l'ordonnancement : préférez alors `go test -race`, des logs structurés (`log/slog`) ou `go tool trace`.
- **Autorisations macOS pour Delve** : lors de la première exécution sur macOS, les outils ligne de commande Xcode (`xcode-select --install`) sont requis pour que Delve puisse attacher un processus.

---

## 5. Vérification

1. Quel est le rôle respectif de **`gopls`** et de **`dlv` (Delve)** dans l'environnement VS Code ?
2. Pourquoi utilise-t-on Delve plutôt que `gdb` pour déboguer des programmes Go ?
3. Pourquoi `dlv debug` compile-t-il automatiquement avec `-gcflags="all=-N -l"`, et pourquoi ne faut-il jamais utiliser ce flag pour un binaire de production ?
4. **Mini-exercice** : exécutez [`exercises/main.go`](./exercises/main.go) avec `go run .` puis posez un point d'arrêt dans `summarizeAbove` (avec VS Code ou `dlv debug .`) pour vérifier la valeur de `s.Max` juste après le traitement de `v = 25`.

---

## 6. À retenir

- **`gopls`** est le serveur de langage officiel (LSP) qui fournit complétion, navigation, formatage, gestion des imports et analyses statiques dans VS Code et les autres éditeurs.
- **`dlv` (Delve)** est le débogueur officiel de l'écosystème Go, conçu pour comprendre les goroutines et les types Go.
- Activez le formatage et l'organisation des imports à la sauvegarde (`formatOnSave` + `source.organizeImports`) dès le premier jour.
- Pour un bug de timing ou de concurrence, complétez toujours le débogage pas à pas par `go test -race` et des tests reproductibles.

---

### Références fiables

- *VS Code Go extension* — `github.com/golang/vscode-go`
- *gopls documentation* — `pkg.go.dev/golang.org/x/tools/gopls`
- *Delve documentation* — `github.com/go-delve/delve/tree/master/Documentation`
