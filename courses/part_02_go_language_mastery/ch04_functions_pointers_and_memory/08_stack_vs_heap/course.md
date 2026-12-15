# 4.8. Pile (*stack*) vs tas (*heap*) : introduction au modèle mémoire de Go

- **Partie** : Partie 2 — Maîtrise du langage Go (de zéro à l'idiomatique)
- **Chapitre** : Chapitre 4 — Fonctions, pointeurs et gestion mémoire de base
- **Point du sommaire** : `4.8` (`sources/table_of_contents.md`)

---

## 1. Intuition

Lorsqu'un programme Go crée une variable, le runtime doit placer ses octets dans l'une de deux zones mémoire distinctes : la **pile** (*stack*) de la goroutine courante, ou le **tas** (*heap*) partagé par l'ensemble du processus et géré par le garbage collector (GC).

Contrairement au C/C++ où le programmeur choisit manuellement (`malloc`/`free` pour le tas, variable locale pour la pile), **en Go c'est le compilateur qui décide automatiquement** où allouer chaque variable, grâce à une analyse statique appelée **analyse d'échappement** (*escape analysis*). Comprendre ce mécanisme est indispensable pour écrire du code Go performant sans micro-optimisation aveugle.

---

## 2. Explication structurée

### 2.1. Fonctionnement de la pile (*stack*) en Go

Chaque goroutine dispose de sa propre pile d'exécution contiguë :
- **Taille initiale réduite** : une goroutine démarre avec une petite pile (2 KiB dans l'implémentation actuelle du runtime Go) qui **grandit et rétrécit dynamiquement** par réallocation et copie lorsque les appels s'empilent.
- **Cadre de pile (*stack frame*)** : chaque appel de fonction réserve un cadre contenant ses paramètres, ses variables locales et son adresse de retour.
- **Coût d'allocation et de libération** : pratiquement nul. Allouer sur la pile consiste à déplacer le pointeur de pile (*stack pointer*, registre `SP`) ; au retour de la fonction, le cadre est libéré instantanément sans aucune intervention du garbage collector.
- **Localité mémoire** : les variables locales d'une fonction sont contiguës en mémoire, ce qui favorise la présence dans les caches CPU (L1/L2).

### 2.2. Fonctionnement du tas (*heap*) en Go

Le tas est une zone mémoire partagée par toutes les goroutines :
- **Durée de vie indépendante des appels de fonction** : une valeur allouée sur le tas reste valide tant qu'au moins un pointeur accessible la référence.
- **Libération par le garbage collector** : Go utilise un GC concurrent *tri-color mark-and-sweep*. Plus le programme alloue d'objets sur le tas, plus le GC doit scanner de pointeurs et consommer du temps CPU.
- **Coût** : allouer sur le tas sollicite l'allocateur runtime (`mcache`/`mcentral`/`mheap`), peut induire des indirections mémoire et accroît la pression sur le GC.

| Propriété | Pile (*stack*) | Tas (*heap*) |
| :--- | :--- | :--- |
| **Portée** | Privée à une goroutine | Partagée entre toutes les goroutines |
| **Durée de vie** | Liée au cadre d'appel de la fonction | Gérée par le GC (jusqu'à inaccessibilité) |
| **Coût d'allocation** | Quasi nul (déplacement de `SP`) | Coût allocateur + travail GC ultérieur |
| **Synchronisation** | Aucune (une seule goroutine y accède) | Synchronisation interne de l'allocateur/GC si besoin |

### 2.3. L'analyse d'échappement (*escape analysis*)

La spécification Go ne prescrit pas qu'une variable doit être sur la pile ou sur le tas : elle garantit uniquement qu'une variable reste valide tant qu'elle est référencée. À la compilation, le compilateur Go (`gc`) exécute une **analyse d'échappement** pour déterminer si la durée de vie d'une variable peut dépasser celle de son cadre de pile :
- Si le compilateur peut **prouver** qu'aucune référence à la variable ne survit au retour de la fonction (et que sa taille reste compatible avec la pile), il l'alloue sur la **pile**.
- Sinon, la variable **s'échappe sur le tas** (*escapes to heap* / *moved to heap*).

**Règle d'or** : **partager vers le bas** (passer `&x` à une fonction appelée qui ne conserve pas le pointeur) reste généralement sur la pile ; **partager vers le haut** (retourner `&x` à l'appelant, le stocker dans une variable globale ou l'envoyer sur un channel) provoque un échappement sur le tas.

### 2.4. Causes fréquentes d'échappement sur le tas

1. **Retourner un pointeur vers une variable locale** (`return &r`) : la variable doit survivre à la destruction du cadre de pile.
2. **Capture par une closure qui survit à la fonction** : la variable capturée est déplacée sur le tas (`moved to heap`).
3. **Stockage d'un pointeur dans une structure globale, un channel ou une slice/map qui survit**.
4. **Taille trop grande pour la pile** : un tableau ou une slice dépassant le seuil d'allocation sur pile du compilateur (ex. `make([]byte, 128*1024)`) s'échappe sur le tas même s'il ne quitte pas la fonction.
5. **Conversion vers une interface dont la méthode est appelée dynamiquement** : par exemple `fmt.Println(x)` accepte `...any`, ce qui oblige souvent le compilateur à allouer la valeur sur le tas faute de pouvoir prouver statiquement son usage exact dans toutes les branches.

> **Remarque importante (évolutions du compilateur)** : les règles exactes d'échappement évoluent d'une version de Go à l'autre. Par exemple, en Go 1.25, certains `make([]T, n)` de taille dynamique qui ne sortent pas de la fonction peuvent rester sur la pile pour les petites tailles au lieu de s'échapper systématiquement. **Ne devinez jamais : vérifiez toujours avec `-gcflags="-m"` et des benchmarks.**

### 2.5. Inspecter les décisions du compilateur

La commande officielle pour afficher les décisions d'inlining et d'échappement du compilateur est :

```bash
go build -gcflags="-m" .
```

Pour un diagnostic plus détaillé expliquant *pourquoi* une variable s'échappe :

```bash
go build -gcflags="-m -m" .
```

---

## 3. Pratique / Code

Un module d'exercices complet et testé est disponible dans [`exercises/`](./exercises/) :
- [`exercises/escape.go`](./exercises/escape.go) : compare `ComputeOnStack`, `ReturnPointerEscapes`, `DownwardPointerDoesNotEscape`, `LargeSliceEscapes`, `FixedSmallSliceOnStack` et `ClosureCapturesEscapes` ;
- [`exercises/escape_test.go`](./exercises/escape_test.go) : vérifie les valeurs retournées et mesure le nombre d'allocations sur le tas avec `testing.AllocsPerRun`.

Commande à exécuter dans [`exercises/`](./exercises/) :

```bash
cd exercises
go build -gcflags="-m" .
go test -v -race ./...
```

Sortie réelle observée avec Go 1.25.6 sur `exercises/escape.go` :

```text
# example.com/stackvsheap
./escape.go:20:2: moved to heap: r
./escape.go:34:16: r does not escape
./escape.go:41:13: make([]byte, 131072) escapes to heap
./escape.go:49:13: make([]int, 16) does not escape
./escape.go:59:2: moved to heap: count
./escape.go:60:9: func literal escapes to heap
```

Lecture ligne par ligne :
- `moved to heap: r` (`ReturnPointerEscapes`) : retourner `&r` force son allocation sur le tas.
- `r does not escape` (`bumpScore` appelé par `DownwardPointerDoesNotEscape`) : passer `&r` vers le bas sans le conserver laisse `r` sur la pile (0 allocation sur le tas).
- `make([]byte, 131072) escapes to heap` (`LargeSliceEscapes`) : 128 KiB dépassent le seuil d'allocation sur la pile.
- `make([]int, 16) does not escape` (`FixedSmallSliceOnStack`) : petite slice locale de taille connue, allouée sur la pile.
- `moved to heap: count` et `func literal escapes to heap` (`ClosureCapturesEscapes`) : la variable capturée et la closure survivent à l'appel.

---

## 4. Pièges courants et compromis

### Pièges courants

1. **Croire que `new(T)` ou `&T{}` alloue toujours sur le tas** : c'est faux en Go ! Si un pointeur créé via `new(T)` ou `&T{}` ne s'échappe pas de la fonction, le compilateur l'alloue sur la **pile**.
2. **Optimiser prématurément pour éviter tout échappement** : dans un service web standard, quelques allocations par requête HTTP sont négligeables face à un appel base de données ou réseau (millisecondes vs dizaines de nanosecondes). Réduisez les allocations **là où le profilage (`pprof`, `go test -bench -benchmem`) montre un coût réel**.
3. **Oublier l'impact des appels `fmt.Println` dans un benchmark ou un chemin critique** : passer une variable à `fmt.Println(x)` peut faire échapper `x` sur le tas à cause du paramètre `...any`, faussant parfois un diagnostic d'échappement si l'on ajoute un `fmt.Println` temporaire de débogage.
4. **Ne pas tenir compte de la directive `//go:noinline` lors des expériences** : si le compilateur *inline* une petite fonction dans son appelant, un pointeur retourné peut parfois ne plus s'échapper du tout après inlining !

### Compromis d'ingénierie

- **Lisibilité vs zéro allocation** : un code idiomatique qui retourne `*User` ou utilise des interfaces est souvent plus clair qu'un code contorsionné pour forcer 0 allocation. La démarche d'ingénieur Go est :
  1. Écrire un code clair et idiomatique.
  2. Mesurer les allocations sur les chemins chauds (`go test -bench -benchmem`, `pprof`).
  3. Inspecter les échappements ciblés avec `go build -gcflags="-m"` et optimiser uniquement les goulots prouvés.

---

## 5. Vérification

1. **Question 1** : En Go, `p := new(int)` alloue-t-il systématiquement sur le tas ? Justifiez votre réponse.
2. **Question 2** : Pourquoi `DownwardPointerDoesNotEscape` dans [`exercises/escape.go`](./exercises/escape.go) réalise-t-il 0 allocation sur le tas alors qu'il prend l'adresse `&r` et la passe à `bumpScore` ?
3. **Mini-exercice** : Dans [`exercises/escape.go`](./exercises/escape.go), ajoutez une fonction `StoreInGlobal(id int64)` qui assigne `&Record{ID: id}` à une variable globale `var globalRec *Record`. Lancez `go build -gcflags="-m" .` et observez la ligne d'analyse d'échappement produite.

---

## 6. À retenir

- Chaque goroutine possède une pile dynamique (allocation/libération quasi gratuite, hors GC) ; le tas est partagé et nettoyé par le garbage collector.
- Le compilateur Go choisit automatiquement pile ou tas via l'**analyse d'échappement** (*escape analysis*).
- Partager un pointeur vers le bas (sans le conserver) reste généralement sur la pile ; partager vers le haut (`return &x`, closure retournée, globale, channel) ou dépasser le seuil de taille provoque un échappement sur le tas.
- Vérifiez toujours les décisions réelles du compilateur avec `go build -gcflags="-m"` et `testing.AllocsPerRun` / `go test -bench -benchmem` plutôt que de supposer.

### Références fiables

- *Go FAQ* — [How do I know whether a variable is allocated on the heap or the stack?](https://go.dev/doc/faq#stack_or_heap)
- *A Guide to the Go Garbage Collector* — [go.dev/doc/gc-guide](https://go.dev/doc/gc-guide)
- Teiva Harsanyi, *100 Go Mistakes and How to Avoid Them*, Mistake #95 (*Not understanding stack vs. heap*)
