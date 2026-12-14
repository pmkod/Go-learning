# 1.2. Compilation native, typage statique et garbage collector : le modèle d'exécution de Go

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 1 — Introduction au langage Go
- **Point du sommaire** : `1.2` (`sources/table_of_contents.md`)

---

## 1. Intuition

Pour comprendre les performances, la fiabilité et le déploiement d'un programme Go, il faut savoir **comment le code source devient un programme en cours d'exécution** et **ce qui s'exécute réellement en mémoire**.

Trois caractéristiques structurent le modèle d'exécution de Go :
1. **Compilation native directe** : le compilateur traduit le code Go directement en instructions machine (x86-64, ARM64, etc.), sans machine virtuelle externe ni interpréteur à installer sur le serveur cible.
2. **Typage statique fort** : les types de toutes les variables et expressions sont vérifiés à la compilation, avant toute exécution.
3. **Runtime embarqué avec Garbage Collector (GC) et ordonnanceur** : bien que compilé en code natif, chaque binaire Go embarque un runtime léger chargé de gérer la mémoire dynamique (GC) et d'exécuter les goroutines sur les threads du système d'exploitation.

---

## 2. Explication structurée

### 2.1. Compilation native en binaire autonome

Contrairement à Python (interprété / bytecode exécuté par CPython) ou Java (bytecode compilé vers `.class`/`.jar` exécuté par une JVM qui compile ensuite à la volée via un JIT), Go utilise une **compilation AOT (*Ahead-Of-Time*)** :

```text
Code source (.go) + dépendances
        │
        ▼  [Compilateur Go : gc]
Fichier binaire natif autonome (code machine + runtime Go)
        │
        ▼  [Exécution directe par le système d'exploitation]
Processus natif (démarrage en quelques millisecondes)
```

Conséquences concrètes en ingénierie :
- **Déploiement simplifié** : un seul fichier exécutable à copier sur la machine cible ou dans un conteneur minimal (`scratch` ou `distroless`). Par défaut en Go pur (`CGO_ENABLED=0`), aucune bibliothèque dynamique externe (comme `glibc`) n'est requise.
- **Démarrage quasi instantané** : pas de phase de démarrage de machine virtuelle ni de préchauffage JIT (*warm-up*). C'est un avantage direct pour les outils CLI, les fonctions *serverless* et le redimensionnement rapide de services conteneurisés.
- **Compilation croisée native** : depuis macOS ou Windows, on peut compiler un binaire Linux ARM64 simplement en fixant `GOOS=linux GOARCH=arm64`.
- **Taille du binaire** : un simple « Hello World » pèse environ **1,5 à 2,5 Mo**, car il embarque le runtime Go (ordonnanceur, GC, gestion de la pile, métadonnées de réflexion et de débogage). Ce coût est fixe et reste modeste pour une application réelle.

### 2.2. Typage statique fort et inférence locale

En Go :
- **Statique** : le type de chaque variable, paramètre et valeur de retour est déterminé et vérifié au moment de la compilation. Une erreur de type empêche la production du binaire.
- **Fort (sans conversions implicites entre types numériques)** : Go ne convertit pas implicitement un `int32` en `int64` ni un `int` en `float64`. Toute conversion numérique doit être écrite explicitement (`float64(x)`). Cela élimine une catégorie fréquente de bugs silencieux de troncature ou de débordement.
- **Inférence locale** : à l'intérieur d'une fonction, l'opérateur `:=` permet au compilateur de déduire le type d'une variable à partir de sa valeur d'initialisation, ce qui évite la verbosité sans renoncer au typage statique.

```go
var count int = 10   // Type déclaré explicitement
limit := 20          // Type déduit par le compilateur : int
// total := count + 3.5 // Erreur de compilation : mismatched types int and untyped float
```

### 2.3. Le runtime Go embarqué

Un binaire Go n'exécute pas uniquement les instructions issues de votre code ; il contient le **runtime Go**, qui assure quatre fonctions majeures :

1. **Allocation mémoire et Garbage Collector (GC)**
   - En Go, le développeur ne fait ni `malloc` ni `free`.
   - Le compilateur effectue une **analyse d'échappement (*escape analysis*)** pour décider si une variable peut être allouée sur la **pile (*stack*)** (très rapide, libérée automatiquement au retour de fonction) ou doit être allouée sur le **tas (*heap*)** (gérée par le GC).
   - Le GC de Go est un ramasse-miettes **concurrent, tri-colore, *mark-and-sweep*, non-générationnel et non-compactant**. Il est conçu pour des **pauses *Stop-The-World* (STW) très courtes** (souvent inférieures à la milliseconde, de l'ordre de quelques dizaines à quelques centaines de microsecondes sur des charges classiques), afin de préserver la latence des services réseau.
   - Son comportement est réglable via deux paramètres officiels : `GOGC` (pourcentage de croissance du tas déclenchant un cycle GC, par défaut `100`) et `GOMEMLIMIT` (limite mémoire souple introduite en Go 1.19).

2. **Ordonnanceur de goroutines (modèle M:N / G-M-P)**
   - Le runtime multiplexe des milliers (voire des centaines de milliers) de **goroutines** sur un nombre restreint de threads du système d'exploitation (par défaut calibré sur `GOMAXPROCS`, égal au nombre de cœurs logiques disponibles).
   - Chaque goroutine démarre avec une pile réduite (2 Ko) qui grandit et rétrécit dynamiquement.

3. **Poller réseau intégré (*netpoller*)**
   - Les opérations réseau (TCP, HTTP, timers) utilisent les mécanismes asynchrones de l'OS (`epoll` sur Linux, `kqueue` sur macOS/BSD, IOCP sur Windows) de façon transparente.
   - Lorsqu'une goroutine attend des données réseau, le runtime la met en pause sans bloquer le thread OS, qui peut exécuter d'autres goroutines.

4. **Sécurité mémoire de base**
   - Vérification des bornes d'indexation sur les tableaux et slices (*bounds checking*).
   - Initialisation systématique de toute variable à sa **valeur zéro** (`0`, `false`, `""`, `nil`) : il n'existe pas de mémoire non initialisée contenant des octets résiduels.

---

## 3. Pratique / Code

Un exemple exécutable est disponible dans [`exercises/main.go`](./exercises/main.go) (avec son module [`exercises/go.mod`](./exercises/go.mod)).

```go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	// 1. Typage statique avec inférence locale (:=)
	items := 100_000
	data := make([]int, items) // Allocation sur le tas (slice de 100 000 entiers)
	for i := range data {
		data[i] = i
	}

	// 2. Inspection du runtime et du Garbage Collector
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	// On libère la référence puis on déclenche un cycle GC manuellement (à des fins d'observation uniquement).
	data = nil
	runtime.GC()

	runtime.ReadMemStats(&after)

	fmt.Printf("Cœurs logiques (NumCPU) : %d\n", runtime.NumCPU())
	fmt.Printf("Goroutines actives      : %d\n", runtime.NumGoroutine())
	fmt.Printf("Tas alloué avant GC     : %d Ko\n", before.HeapAlloc/1024)
	fmt.Printf("Tas alloué après GC     : %d Ko\n", after.HeapAlloc/1024)
	fmt.Printf("Cycles GC exécutés      : %d\n", after.NumGC)
}
```

Pour compiler et observer la taille du binaire produit :

```bash
cd courses/part_01_fundamentals_and_go_environment/ch01_introduction_to_go/02_execution_model/exercises
go build -o app .
ls -lh app
./app
rm app
```

---

## 4. Pièges courants et compromis

- **Appeler `runtime.GC()` en production** : dans l'exemple ci-dessus, `runtime.GC()` sert uniquement à observer l'effet du ramasse-miettes. En production, forcer manuellement des cycles GC dégrade généralement les performances ; le runtime gère lui-même le déclenchement via `GOGC` et `GOMEMLIMIT`.
- **Croire que « compilé nativement » implique « zéro coût mémoire »** : allouer massivement des objets temporaires sur le tas augmente la fréquence des cycles GC et la consommation CPU du collecteur. En Go, la performance passe par la maîtrise des allocations (sujet approfondi en Partie 9).
- **Confondre typage statique et sécurité totale contre les `nil`** : le compilateur vérifie les types, mais un pointeur, une interface, une slice ou une map peut valoir `nil` à l'exécution ; déréférencer un pointeur `nil` provoque un `panic`.
- **Compromis GC vs gestion manuelle** : le GC réduit drastiquement les bugs mémoire et accélère le développement, au prix d'une consommation mémoire supérieure (par défaut le tas peut doubler avant un cycle GC avec `GOGC=100`) et d'une charge CPU dédiée au marquage concurrent.

---

## 5. Vérification

1. Quelle est la différence concrète entre la compilation AOT de Go et le modèle d'exécution basé sur bytecode + JVM de Java ?
2. Pourquoi un binaire Go compilé pour afficher une seule ligne pèse-t-il environ 2 Mo ?
3. Quel est le rôle de l'*escape analysis* par rapport à la pile (*stack*) et au tas (*heap*) ?
4. **Mini-exercice** : compilez [`exercises/main.go`](./exercises/main.go) avec `go build`, mesurez la taille du binaire, puis recompilez avec `go build -ldflags="-s -w"` (suppression des tables de symboles et de débogage DWARF) et comparez les deux tailles.

---

## 6. À retenir

- Go compile **directement en binaire natif autonome** (compilation AOT), ce qui offre un démarrage rapide, une compilation croisée simple et un déploiement léger.
- Son **typage statique fort** détecte les erreurs de type à la compilation et interdit les conversions numériques implicites.
- Chaque binaire Go embarque un **runtime** comprenant un **Garbage Collector concurrent à faible latence**, un **ordonnanceur de goroutines (M:N)** et un **poller réseau asynchrone**.
- L'initialisation systématique aux valeurs zéro et la vérification des bornes renforcent la sûreté mémoire sans imposer de gestion manuelle `malloc`/`free`.

---

### Références fiables

- *A Guide to the Go Garbage Collector* — `go.dev/doc/gc-guide`
- *The Go Programming Language Specification* — `go.dev/ref/spec`
- Documentation du package `runtime` — `pkg.go.dev/runtime`
- *Learning Go* — Jon Bodner (Chapitres 1 et 2)
