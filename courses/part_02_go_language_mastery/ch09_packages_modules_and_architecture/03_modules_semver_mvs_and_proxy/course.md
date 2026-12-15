# 9.3. Modules Go en profondeur : versionnement sémantique, Minimal Version Selection (MVS), `go.sum` et proxy

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 9 — Packages, modules et architecture de projet
- **Point du sommaire** : `9.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Dans de nombreux écosystèmes, résoudre les dépendances d'un projet repose sur un solveur de contraintes (SAT solver) qui choisit automatiquement les versions les plus récentes compatibles, obligeant à maintenir un fichier de verrouillage (*lockfile*) séparé pour préserver la reproductibilité des builds.

Go adopte un modèle radicalement différent fondé sur quatre piliers complémentaires : le **versionnement sémantique strict** (incluant la version majeure dans le chemin d'importation à partir de `v2`), l'algorithme **Minimal Version Selection (MVS)** pour une résolution déterministe sans lockfile séparé, le fichier cryptographique **`go.sum`** vérifié par une base de transparence (`GOSUMDB`), et un **proxy de modules** (`GOPROXY`) garantissant la disponibilité et l'immuabilité des archives téléchargées.

---

## 2. Explication structurée

### 2.1. Versionnement sémantique (SemVer) et *Import Compatibility Rule*

Chaque version publiée d'un module Go suit le format SemVer préfixé par `v` :

```text
vMAJEUR.MINEUR.PATCH[-pre-release]
Exemple : v1.4.2, v0.9.0, v2.0.0-rc.1
```

- **PATCH** (`v1.4.2` → `v1.4.3`) : corrections de bugs rétrocompatibles.
- **MINEUR** (`v1.4.2` → `v1.5.0`) : ajouts de fonctionnalités rétrocompatibles.
- **MAJEUR** (`v1.x.y` → `v2.0.0`) : changements incompatibles (*breaking changes*).
- **`v0.x.y`** : phase initiale sans garantie de stabilité entre versions mineures.
- **Pseudo-versions** (ex. `v0.0.0-20250115103000-abcdef123456`) : générées automatiquement par Go lorsqu'un module pointe vers un commit Git non tagué.

#### Semantic Import Versioning (SIV) : le suffixe `/v2`, `/v3`

Go applique la règle de compatibilité d'importation (*Import Compatibility Rule*) :
> Si un ancien package et un nouveau package ont le même chemin d'importation, le nouveau doit être rétrocompatible avec l'ancien.

En conséquence, dès qu'un module atteint la version majeure **`v2` ou supérieure**, son chemin de module **doit** inclure le suffixe `/vN` :

```gomod
// go.mod d'un module en v2
module github.com/acme/parser/v2

go 1.25.0
```

```go
// Code appelant important la v2 (le nom du package reste "parser")
import "github.com/acme/parser/v2"
```

Conséquence directe : `github.com/acme/parser` (`v1.x`) et `github.com/acme/parser/v2` (`v2.x`) sont traités par le compilateur comme **deux modules distincts**. Un même programme peut donc utiliser `v1` (via une dépendance tierce pas encore migrée) et `v2` (dans son propre code) simultanément, sans conflit de version.

*(Note : les anciens dépôts créés avant les modules Go qui possèdent un tag `v2+` sans fichier `go.mod` reçoivent le suffixe `+incompatible` dans `go.mod`, ex. `v2.1.0+incompatible`.)*

### 2.2. Minimal Version Selection (MVS)

Lorsque votre module principal `M` dépend de `A` et `B`, qui dépendent tous deux de `C` à des versions différentes, comment Go choisit-il la version de `C` ?

```text
      M (module principal)
     / \
  A v1.0  B v1.0
    |       |
  C v1.2  C v1.4   (supposons que C v1.6 existe sur le registre)
```

L'algorithme **Minimal Version Selection (MVS)** suit une règle simple :
> Pour chaque module du graphe de dépendances, Go sélectionne la **plus haute des versions minimales requises** (*maximum of minimums*) parmi tous les fichiers `go.mod` atteignables.

Dans l'exemple ci-dessus :
- `A v1.0` requiert au minimum `C v1.2`.
- `B v1.0` requiert au minimum `C v1.4`.
- Le maximum des versions minimales requises pour `C` est **`C v1.4`** — **et non `C v1.6`**, même si `C v1.6` vient d'être publiée.

Propriétés d'ingénierie de MVS :
1. **Reproductibilité absolue** : deux développeurs compilant le même `go.mod` à des dates différentes obtiennent exactement le même graphe de versions (`C v1.4`), sans mise à jour silencieuse.
2. **Pas de lockfile séparé** : `go.mod` contient déjà toute l'information nécessaire au calcul déterministe du graphe (contrairement à `package.json` + `package-lock.json`).
3. **Mises à jour explicites** : passer à `C v1.6` exige une action explicite (`go get C@v1.6` ou `go get -u`).
4. **Haute fidélité aux tests des auteurs** : les versions sélectionnées sont proches de celles avec lesquelles les dépendances ont effectivement été testées.

#### Élagage du graphe (*Module graph pruning*, Go 1.17+)

Depuis Go 1.17, lorsqu'un `go.mod` déclare `go 1.17` ou supérieur, Go ne charge plus les fichiers `go.mod` des dépendances transitives dont aucun package n'est importé par le module principal. En contrepartie, `go.mod` enregistre explicitement toutes les dépendances nécessaires (directes dans un premier bloc `require`, indirectes dans un second bloc `require` annoté `// indirect`) afin que la résolution reste instantanée.

### 2.3. Intégrité cryptographique : `go.sum` et `GOSUMDB`

`go.sum` ne choisit pas les versions : il garantit l'**intégrité cryptographique** des sources téléchargées.

```text
golang.org/x/text v0.21.0 h1:zyQAAkrwaneQ066sspRyJaG9VNi/YJ1NfzcGB3hZ/qo=
golang.org/x/text v0.21.0/go.mod h1:4IBbMaMmOPCJ8SecivzSH54+73PCFmPWxNTLm+vZkEQ=
```

- Ligne 1 : hash SHA-256 (`h1:...`, format *dirhash*) de l'archive zip du module.
- Ligne 2 : hash SHA-256 du fichier `go.mod` seul.

Lors du premier téléchargement d'une version inconnue de `go.sum` :
1. La commande `go` télécharge le module (via `GOPROXY`).
2. Elle calcule les hashes locaux et les compare à la **base de sommes publique** définie par `GOSUMDB` (par défaut `sum.golang.org`, un journal de transparence cryptographique basé sur un arbre de Merkle vérifiable).
3. En cas de divergence (ex. un auteur a supprimé puis recréé un tag Git avec un contenu différent), Go **refuse la compilation** et signale une erreur `SECURITY ERROR: checksum mismatch`.

### 2.4. Proxy de modules (`GOPROXY`) et modules privés (`GOPRIVATE`)

Par défaut, `go env GOPROXY` vaut :

```text
https://proxy.golang.org,direct
```

Fonctionnement :
1. Go interroge d'abord `https://proxy.golang.org` qui sert des archives zip immuables mises en cache. Même si un dépôt GitHub disparaît ou est temporairement indisponible, le build continue de fonctionner.
2. Si le proxy répond `404` ou `410`, Go bascule sur `direct` (accès direct au VCS via `git`).
3. Pour bloquer tout accès direct aux dépôts (environnement contrôlé), on configure `GOPROXY=https://proxy.interne.corp` (sans `,direct`) ou `GOPROXY=off` (cache local uniquement).

Pour les **dépôts privés** d'entreprise (GitHub/GitLab privés) :
- Il ne faut **jamais** envoyer leurs chemins de modules au proxy public ni à `sum.golang.org`.
- Configurez `GOPRIVATE` (qui alimente automatiquement `GONOPROXY` et `GONOSUMDB`) :

```bash
go env -w GOPRIVATE=github.com/mon-entreprise/*,gitlab.interne.local/*
```

---

## 3. Pratique / Code

Commandes concrètes pour inspecter la résolution MVS, les hashes et la configuration proxy sur un module existant :

```bash
# 1. Afficher la configuration active du proxy, de la base de sommes et des modules privés
go env GOPROXY GOSUMDB GOPRIVATE GOMODCACHE

# 2. Lister la build list exacte calculée par MVS (toutes les versions retenues)
go list -m all

# 3. Afficher le graphe brut des exigences de versions entre modules
go mod graph

# 4. Expliquer pourquoi un module spécifique est présent dans le graphe
go mod why -m golang.org/x/sync

# 5. Vérifier l'intégrité des archives en cache local face à go.sum
go mod verify
```

Exemple d'architecture `go.mod` avec dépendances directes et indirectes séparées (format Go 1.17+) :

```gomod
module example.com/orders

go 1.25.0

require (
	github.com/acme/parser/v2 v2.3.1
	golang.org/x/sync v0.10.0
)

require (
	golang.org/x/sys v0.28.0 // indirect
)
```

---

## 4. Pièges courants et compromis

1. **Modifier ou réécrire un tag Git déjà publié (`git tag -f`)** : une fois une version mise en cache par `proxy.golang.org` et enregistrée dans `sum.golang.org`, son hash est immuable. Réécrire un tag casse le build de tous les utilisateurs avec une erreur `checksum mismatch`. En cas d'erreur sur une release, publiez une nouvelle version patch (`v1.2.4`) et utilisez éventuellement la directive `retract v1.2.3` dans `go.mod`.
2. **Oublier le suffixe `/v2` lors d'un passage en version majeure 2** : si vous créez un tag `v2.0.0` alors que `go.mod` déclare toujours `module github.com/org/lib` (sans `/v2`), `go get github.com/org/lib@v2.0.0` échoue avec une erreur explicite de chemin invalide.
3. **Ne pas commiter `go.sum` dans Git** : `go.sum` doit toujours être versionné dans Git (pour les applications comme pour les bibliothèques). Sans lui, la vérification locale de non-altération entre builds disparaît.
4. **Ne pas confondre `go.sum` avec la build list** : `go.sum` peut contenir des entrées pour des versions historiques ou des modules qui ne sont pas compilés dans le binaire final (par exemple des `go.mod` consultés pendant la résolution MVS). Pour connaître les versions réellement utilisées, exécutez `go list -m all`.

---

## 5. Vérification

1. **Question 1** : Votre module `M` requiert `A v1.0` (qui requiert `C v1.1`) et `B v1.0` (qui requiert `C v1.3`). La version `C v1.5` vient d'être publiée sur GitHub. Quelle version de `C` l'algorithme MVS sélectionne-t-il, et pourquoi ?
2. **Question 2** : Pourquoi Go impose-t-il que le chemin d'un module en version `v2.0.0` se termine par `/v2` ? Quel problème classique de gestion de dépendances cela supprime-t-il ?
3. **Question 3** : Votre entreprise héberge un module interne sur `git.corp.local/team/auth`. Quelles variables `go env` devez-vous configurer pour éviter toute fuite du nom de ce dépôt vers `proxy.golang.org` et `sum.golang.org` ?

---

## 6. À retenir

- Les modules Go suivent **SemVer** et le **Semantic Import Versioning** : à partir de `v2`, le numéro majeur fait partie du chemin d'importation (`/v2`), permettant la coexistence de plusieurs versions majeures.
- **MVS** sélectionne la plus haute des versions minimales requises : les builds sont reproductibles à partir du seul `go.mod`, sans mise à jour implicite.
- **`go.sum`** est une base de sommes cryptographiques (pas un lockfile), vérifiée contre **`GOSUMDB`** (`sum.golang.org`).
- **`GOPROXY`** fournit un cache immuable des archives de modules ; **`GOPRIVATE`** exclut les modules internes du proxy public et de la base de sommes publique.

### Références fiables

- *Go Modules Reference* — [go.dev/ref/mod](https://go.dev/ref/mod) (sections *Versions*, *Minimal version selection*, *Module proxies*, *Authenticating modules*)
- *The Go Blog* — [Using Go Modules](https://go.dev/blog/using-go-modules) et [Publishing Go Modules](https://go.dev/blog/publishing-go-modules)
- Russ Cox — [Minimal Version Selection (vgo design)](https://research.swtch.com/vgo-mvs)
