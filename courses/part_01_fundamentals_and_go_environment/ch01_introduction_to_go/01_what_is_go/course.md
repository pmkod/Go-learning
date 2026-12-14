# 1.1. Qu'est-ce que Go ? Histoire, auteurs et philosophie de conception

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 1 — Introduction au langage Go
- **Point du sommaire** : `1.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

Au milieu des années 2000, les systèmes logiciels construits à grande échelle (serveurs réseau, moteurs d'indexation, services distribués) se heurtaient à une tension récurrente entre trois exigences :
- **compilation rapide** sur des bases de code contenant des millions de lignes ;
- **exécution efficace** sur des processeurs multi-cœurs, sans surcharge mémoire excessive ;
- **lisibilité et maintenabilité** lorsque des dizaines ou des centaines d'ingénieurs travaillent sur le même dépôt.

Les langages disponibles obligeaient généralement à sacrifier l'une de ces propriétés :
- **C++** offrait des performances élevées, mais des temps de compilation longs, une complexité syntaxique importante et une gestion manuelle de la mémoire propice aux erreurs (fuites, corruptions mémoire, comportements indéfinis).
- **Java** apportait un garbage collector et une portabilité via la JVM, mais introduisait une hiérarchie de classes verbeuse, une empreinte mémoire initiale plus importante et un outillage lourd.
- **Python** ou **Ruby** permettaient d'écrire rapidement du code, mais l'absence de typage statique compilé, les performances d'exécution moindres et les limites de parallélisme (comme le GIL en CPython) posaient problème pour des services intensifs.

**Go** (souvent appelé *Golang* pour faciliter les recherches web) a été conçu pour combiner exécution native rapide, compilation très rapide, gestion automatique de la mémoire, concurrence intégrée au langage et syntaxe volontairement sobre.

---

## 2. Explication structurée

### 2.1. Histoire et repères chronologiques

Go a été initié chez Google en **septembre 2007** par trois ingénieurs systèmes :
- **Robert Griesemer** (conception de langages, machines virtuelles, compilateurs, notamment V8 et HotSpot) ;
- **Rob Pike** (co-créateur d'UTF-8, Unix, Plan 9, Limbo) ;
- **Ken Thompson** (co-créateur d'Unix, du langage B — précurseur de C — et d'UTF-8).

Rejoints ensuite par d'autres contributeurs clés (notamment Russ Cox et Ian Lance Taylor), ils ont publié le projet en **open source en novembre 2009** (licence BSD).

| Date | Jalon majeur | Impact technique |
| :--- | :--- | :--- |
| **2007** | Début de la conception chez Google | Spécification initiale centrée sur la compilation rapide et la concurrence |
| **Novembre 2009** | Annonce publique et ouverture du code source | Naissance de la communauté open source Go |
| **Mars 2012** | **Go 1.0** et promesse de compatibilité (*Go 1 Compatibility Promise*) | Garantie que le code écrit pour Go 1.x continue de compiler et fonctionner avec les versions Go 1.y ultérieures (sauf failles de sécurité ou bugs de spécification) |
| **2015 (Go 1.5)** | Compilateur et runtime réécrits intégralement en Go | Fin de la dépendance au compilateur C pour bâtir Go (*self-hosting*) |
| **2018–2019 (Go 1.11–1.13)** | Introduction et stabilisation des **Go Modules** (`go.mod`) | Gestion reproductible des dépendances hors de `GOPATH` |
| **2022 (Go 1.18)** | Introduction des **génériques** et du **fuzzing natif** | Paramétrage par type sans sacrifier la compilation statique ; tests par fuzzing intégrés à `go test` |
| **2023–2024 (Go 1.21–1.23)** | `log/slog`, packages `slices`/`maps`, `GOTOOLCHAIN`, amélioration de `http.ServeMux`, itérateurs `iter` | Modernisation continue de la bibliothèque standard tout en préservant la compatibilité Go 1 |

> **Fait établi (documentation officielle `go.dev/doc/go1compat`)** : la promesse de compatibilité de Go 1 est l'un des piliers de son adoption en entreprise. Une base de code écrite il y a plusieurs années continue généralement de compiler avec un compilateur Go récent sans réécriture majeure.

### 2.2. Philosophie de conception

La conception de Go repose sur quelques choix techniques délibérés, documentés notamment dans l'article *Go at Google: Language Design in the Service of Software Engineering* (Rob Pike, 2012) et dans *Effective Go* :

1. **Simplicité et orthogonalité de la syntaxe**
   - Go ne compte que **25 mots-clés** (`break`, `case`, `chan`, `const`, `continue`, `default`, `defer`, `else`, `fallthrough`, `for`, `func`, `go`, `goto`, `if`, `import`, `interface`, `map`, `package`, `range`, `return`, `select`, `struct`, `switch`, `type`, `var`).
   - Une seule structure de boucle (`for`), pas d'héritage de classes, pas de surcharge d'opérateurs, pas d'exceptions implicites (`try`/`catch`).
   - L'objectif est qu'un ingénieur puisse lire et comprendre rapidement du code écrit par un autre membre de l'équipe, sans avoir à deviner des comportements cachés.

2. **Lisibilité prioritaire sur la concision extrême**
   - Le code est lu beaucoup plus souvent qu'il n'est écrit.
   - Go privilégie un flux de contrôle explicite (gestion d'erreur visible ligne par ligne, conversions de types explicites) plutôt que des raccourcis syntaxiques implicites.

3. **Composition plutôt qu'héritage**
   - Go ne possède pas de classes ni d'hiérarchies d'héritage.
   - La réutilisation de code et le polymorphisme reposent sur la **composition de structures (`struct`)** et des **interfaces satisfaites implicitement**.

4. **Concurrence intégrée comme primitive du langage**
   - Go intègre directement les **goroutines** (mot-clé `go`) et les **channels** (`chan`, `select`), inspirés du modèle **CSP** (*Communicating Sequential Processes*, Tony Hoare, 1978).
   - Ce choix permet d'écrire des programmes réseau et des services concurrents sans manipuler directement les threads du système d'exploitation.

5. **Outillage standardisé et formatage unique**
   - Le formatage du code est tranché par un outil officiel unique (`gofmt`). Cela supprime les débats stylistiques en revue de code et homogénéise l'ensemble de l'écosystème.
   - La chaîne d'outils (`go build`, `go test`, `go vet`, `go doc`, `go mod`) est livrée directement avec le langage.

6. **Ingénierie logicielle à grande échelle**
   - Les règles strictes du compilateur (imports inutilisés et variables locales inutilisées provoquent une erreur de compilation) servent autant la propreté du code que la rapidité de compilation en évitant de compiler des dépendances superflues.

---

## 3. Pratique / Code

Voici un programme Go minimal illustrant plusieurs principes de conception dès les premières lignes : déclaration de package explicite, importation explicite de la bibliothèque standard, point d'entrée clair et formatage standardisé.

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	// Affichage de la version de Go et de la cible matérielle/OS.
	fmt.Printf("Go version : %s\n", runtime.Version())
	fmt.Printf("OS / Arch  : %s/%s\n", runtime.GOOS, runtime.GOARCH)
}
```

Ce programme :
- déclare un point d'entrée exécutable (`package main` et `func main()`) ;
- n'importe que les deux packages de la bibliothèque standard strictement nécessaires (`fmt` et `runtime`) ;
- compile en quelques centaines de millisecondes en un binaire natif autonome.

---

## 4. Pièges courants et compromis

### Compromis assumés par Go

| Choix de conception | Avantage concret | Contrepartie / compromis |
| :--- | :--- | :--- |
| **Syntaxe minimaliste** | Prise en main rapide, faible coût cognitif à la lecture, code homogène entre équipes | Moins d'expressivité concise sur certaines transformations de données ; code parfois jugé répétitif (notamment `if err != nil`) |
| **Pas d'exceptions `try`/`catch`** | Tous les chemins d'erreur sont visibles localement dans le flux d'exécution | Oblige à traiter ou propager explicitement chaque erreur retournée |
| **Garbage Collector intégré** | Pas de gestion manuelle de la mémoire, élimination de la majorité des bugs de pointeurs invalides (*use-after-free*, *double free*) | Contrôle moins fin que C/C++/Rust sur la latence matérielle extrême (temps réel dur) |
| **Stabilité Go 1** | Maintenance à long terme peu coûteuse, mises à jour du compilateur très sûres | Évolution volontairement lente et conservatrice du langage |

### Erreurs de perception courantes

- **« Go est un langage orienté objet classique sans classes »** : Go supporte l'encapsulation (au niveau du package) et le polymorphisme (via les interfaces), mais appliquer des patterns issus de Java ou C++ (hiérarchies profondes, *factories* abstraites systématiques, getters/setters automatiques) produit du code non idiomatique et inutilement complexe.
- **« Go est simple donc limité aux petits scripts »** : la simplicité concerne la grammaire du langage, pas la portée des systèmes construits avec lui (Kubernetes, Docker, Prometheus, etcd, CockroachDB sont écrits en Go).

---

## 5. Vérification

1. Quels sont les trois problèmes d'ingénierie logicielle que les créateurs de Go ont cherché à résoudre simultanément ?
2. Pourquoi le compilateur Go rejette-t-il un `import` inutilisé par une erreur de compilation plutôt qu'un simple avertissement ?
3. Que garantit concrètement la *Go 1 Compatibility Promise*, et pourquoi est-elle déterminante pour des projets en production ?

---

## 6. À retenir

- Go a été conçu chez Google à partir de 2007 (Robert Griesemer, Rob Pike, Ken Thompson) et publié en open source en 2009.
- Sa philosophie privilégie la **simplicité**, la **lisibilité**, la **compilation rapide**, la **concurrence intégrée** et la **stabilité à long terme** (promesse de compatibilité Go 1).
- Go choisit la **composition** (structs + interfaces implicites) plutôt que l'héritage, et la **gestion explicite des erreurs** plutôt que les exceptions.
- Son outillage intégré (`gofmt`, `go build`, `go test`, `go vet`) fait partie intégrante de la philosophie du langage.

---

### Références fiables

- *Go at Google: Language Design in the Service of Software Engineering* — Rob Pike (`go.dev/talks/2012/splash.article`)
- *The Go Programming Language Specification* — `go.dev/ref/spec`
- *Go 1 and the Future of Go Programs* — `go.dev/doc/go1compat`
- *Effective Go* — `go.dev/doc/effective_go`
- *The Go Programming Language* — Alan A. A. Donovan & Brian W. Kernighan (Préface et Chapitre 1)
