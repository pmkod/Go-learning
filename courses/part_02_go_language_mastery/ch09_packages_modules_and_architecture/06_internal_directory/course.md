# 9.6. Le répertoire `internal/` et le contrôle d'accès entre packages

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 9 — Packages, modules et architecture de projet
- **Point du sommaire** : `9.6` (`sources/table_of_contents.md`)

---

## 1. Intuition

La visibilité par casse (majuscule vs minuscule, fiche `9.1`) ne possède que deux niveaux : privé au package ou public pour le monde entier. Or, dans un projet multi-packages, un package `A` doit souvent appeler des fonctions d'un package `B` du **même projet** (qui doivent donc être exportées avec une majuscule) tout en **interdisant** aux modules externes — ou même à d'autres sous-arborescences du même module — d'importer `B`.

Go résout ce problème au niveau du **compilateur** grâce à un nom de répertoire spécial : **`internal/`**.

---

## 2. Explication structurée

### 2.1. La règle exacte appliquée par le compilateur

Introduite en Go 1.4, la règle `internal/` est vérifiée automatiquement par la chaîne d'outils `go` à la compilation :

> Un chemin d'importation contenant un segment nommé `internal` ne peut être importé que par du code situé dans l'arborescence enracinée dans le **répertoire parent immédiat** de ce répertoire `internal`.

En termes concrets, pour un package situé à `<racine>/internal/<x>` :
- **Autorisé** : tout package dont le chemin commence par `<racine>/` (y compris `<racine>` lui-même et ses sous-répertoires).
- **Interdit** : tout package en dehors de `<racine>/` (autre module, ou répertoire frère de `<racine>`).

En cas de violation, la compilation échoue avec une erreur explicite :

```text
use of internal package example.com/app/auth/internal/hash not allowed
```

### 2.2. Portée à plusieurs niveaux (racine vs sous-package)

Le répertoire `internal/` ne doit pas nécessairement se trouver uniquement à la racine du module. Vous pouvez placer un répertoire `internal/` à **n'importe quel niveau** de l'arborescence pour restreindre l'accès à un sous-domaine précis.

```text
example.com/ch09-internal/
├── go.mod
├── cmd/
│   └── app/
│       └── main.go              # Peut importer internal/config et auth
│                                # NE PEUT PAS importer auth/internal/hash
├── internal/
│   └── config/
│       └── config.go            # Accessible partout dans le module example.com/ch09-internal
│                                # Inaccessible aux modules externes
└── auth/
    ├── auth.go                  # Peut importer internal/config ET auth/internal/hash
    └── internal/
        └── hash/
            └── hash.go          # Accessible UNIQUEMENT depuis auth/ et ses sous-packages
```

Matrice des droits d'importation pour cette arborescence :

| Package importateur | `internal/config` | `auth` | `auth/internal/hash` |
| :--- | :---: | :---: | :---: |
| `cmd/app` | Autorisé | Autorisé | **Refusé par le compilateur** |
| `auth` | Autorisé | — | Autorisé |
| `auth/oauth` *(sous-package de `auth`)* | Autorisé | Autorisé | Autorisé |
| Module externe `github.com/other/svc` | **Refusé** | Autorisé | **Refusé** |

### 2.3. Impact sur la conception d'API et la compatibilité SemVer

Pour une **bibliothèque** ou un **service** en Go, `internal/` est l'outil principal pour réduire la surface publique :
- **Tout ce qui est hors de `internal/`** (et exporté avec une majuscule) fait partie de l'API publique : modifier sa signature casse les consommateurs et impose une version majeure `/v2` selon SemVer.
- **Tout ce qui est dans `internal/`** peut être refactoré, renommé ou supprimé librement sans jamais casser aucun module externe, car le compilateur garantit qu'aucun module externe ne peut l'importer.
- Dans un **service applicatif** (binaire déployé, pas bibliothèque réutilisée), placer la quasi-totalité des packages métier sous `internal/` signale explicitement qu'aucune API Go n'est destinée à être importée par d'autres dépôts.

---

## 3. Pratique / Code

Un module compilable et testé démontrant `internal/` à deux niveaux (racine du module et sous-package `auth/internal/hash`) est disponible dans [`exercises/`](./exercises/) :

```text
exercises/
├── go.mod
├── cmd/
│   └── app/
│       └── main.go
├── auth/
│   ├── auth.go
│   ├── auth_test.go
│   └── internal/
│       └── hash/
│           └── hash.go
└── internal/
    └── config/
        └── config.go
```

Points clés implémentés dans [`exercises/`](./exercises/) :
- [`exercises/internal/config/config.go`](./exercises/internal/config/config.go) : configuration interne partagée entre `cmd/app` et les packages du module, inaccessible aux modules externes.
- [`exercises/auth/internal/hash/hash.go`](./exercises/auth/internal/hash/hash.go) : calcul de condensat SHA-256 avec sel, strictement confiné au sous-arbre `auth/`.
- [`exercises/auth/auth.go`](./exercises/auth/auth.go) : façade publique `Authenticator` qui appelle `auth/internal/hash` sans exposer les primitives cryptographiques internes.
- [`exercises/cmd/app/main.go`](./exercises/cmd/app/main.go) : point d'entrée qui importe `internal/config` et `auth`, sans pouvoir contourner `auth` pour accéder directement à `auth/internal/hash`.

Exécution et tests depuis `06_internal_directory/exercises/` :

```bash
go run ./cmd/app
go vet ./...
go test -v -race ./...
```

---

## 4. Pièges courants et compromis

1. **Penser que `internal/` ne fonctionne qu'à la racine du module** : placer un `internal/` dans un sous-package (`auth/internal/...`) est très efficace pour isoler les détails d'implémentation d'un composant vis-à-vis du reste du même module.
2. **Exporter une API publique trop tôt** : une fois qu'un package est placé hors de `internal/` et publié, d'autres équipes peuvent en dépendre. Commencez par défaut dans `internal/` ; promouvez un package hors de `internal/` uniquement lorsqu'un besoin concret de réutilisation externe est établi et que l'API est stabilisée.
3. **Contournement impossible par ré-export involontaire** : si `auth` retourne un type défini dans `auth/internal/hash` dans une fonction exportée de `auth`, les appelants externes ne pourront pas nommer ce type ni l'importer. Gardez les types de `internal/` confinés à l'implémentation interne.

---

## 5. Vérification

1. **Question 1** : Dans le module `example.com/shop`, un package est situé à `example.com/shop/billing/internal/ledger`. Le package `example.com/shop/billing/report` peut-il l'importer ? Et le package `example.com/shop/orders` ? Justifiez avec la règle du répertoire parent immédiat.
2. **Question 2** : Quelle différence y a-t-il entre un identifiant non exporté (minuscule) et un identifiant exporté (majuscule) placé dans un répertoire `internal/` ?
3. **Mini-exercice** : Dans [`exercises/cmd/app/main.go`](./exercises/cmd/app/main.go), tentez temporairement d'importer `"example.com/ch09-internal/auth/internal/hash"` et lancez `go build ./...`. Observez le message exact du compilateur, puis retirez l'import.

---

## 6. À retenir

- `internal/` est une règle **appliquée par le compilateur Go**, pas une simple convention documentaire.
- Un package sous `<parent>/internal/...` n'est importable que par des packages situés dans l'arborescence de `<parent>/`.
- On peut utiliser `internal/` aussi bien à la racine du module (protection vis-à-vis des modules externes) que dans un sous-package (encapsulation entre composants d'un même module).
- Placez par défaut le code applicatif dans `internal/` pour garder la liberté de refactorer sans casser de consommateurs externes.

### Références fiables

- *Go 1.4 Release Notes* — [Internal packages](https://go.dev/doc/go1.4#internalpackages)
- Russ Cox — [Go 1.4 "Internal" Packages Design Document](https://docs.google.com/document/d/1e8kOo3r51b2BWtTs_1uADIA5djfXhPT36s6eHVRIvaU)
- *Organizing a Go module* — [go.dev/doc/modules/layout](https://go.dev/doc/modules/layout)
