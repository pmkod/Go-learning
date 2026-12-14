# SOMMAIRE COMPLET — FORMATION INGÉNIEUR GO

## PARTIE 1 — FONDAMENTAUX DE L'INFORMATIQUE ET ENVIRONNEMENT GO

### Chapitre 1 : Introduction au langage Go

1.1. Qu'est-ce que Go ? Histoire, auteurs et philosophie de conception

1.2. Compilation native, typage statique et garbage collector : le modèle d'exécution de Go

1.3. Domaines d'application de Go (backend, cloud/DevOps, CLI, réseau, systèmes distribués)

1.4. Go face aux autres langages (C, Python, Java, Rust, TypeScript) : forces et compromis

1.5. Le métier d'ingénieur Go

1.6. L'écosystème Go : bibliothèque standard, modules et communauté

### Chapitre 2 : Environnement de développement et chaîne d'outils Go

2.1. Fonctionnement d'un ordinateur et bases des systèmes d'exploitation

2.2. Linux et commandes essentielles du terminal

2.3. Installation de Go et configuration (`GOROOT`, `GOPATH`, `GOMODCACHE`, `go env`)

2.4. Premier module Go (`go mod init`) et structure de `go.mod` / `go.sum`

2.5. La chaîne d'outils Go (`go run`, `go build`, `go fmt`, `go vet`, `go doc`, `go test`)

2.6. Visual Studio Code, `gopls` et débogage avec Delve (`dlv`)

2.7. Git et GitHub pour un projet Go

## PARTIE 2 — MAÎTRISE DU LANGAGE GO (DE ZÉRO À L'IDIOMATIQUE)

### Chapitre 3 : Syntaxe, types fondamentaux et contrôle de flux

#### 3A — Premiers pas en Go

3.1. Structure d'un programme Go (`package main`, `import`, `func main`)

3.2. Variables (`var`, déclaration courte `:=`), portée et valeurs zéro (*zero values*)

3.3. Constantes, constantes non typées et `iota`

3.4. Types fondamentaux (`int`/`uint`, `float`, `bool`, `byte`, `rune`) et conversions explicites

3.5. Chaînes de caractères (`string`), UTF-8, octets (`byte`) et points de code (`rune`)

3.6. Opérateurs arithmétiques, bit à bit, de comparaison et logiques

3.7. Entrées/sorties de base avec `fmt` (`Print`, `Println`, `Printf`, verbes de formatage)

3.8. Lire et comprendre les erreurs de compilation et d'exécution en Go

#### 3B — Contrôler le déroulement d'un programme

3.9. Structures conditionnelles (`if`, `else if`, `else`) et instruction courte dans `if`

3.10. Instruction `switch` (expression, sans expression, cas multiples, absence de `fallthrough` implicite)

3.11. Boucle `for` : forme classique, forme `while`, boucle infinie

3.12. Boucle `for range` sur séquences, chaînes, maps et entiers (Go 1.22+)

3.13. Contrôle de boucles (`break`, `continue`, étiquettes/labels)

### Chapitre 4 : Fonctions, pointeurs et gestion mémoire de base

4.1. Déclaration et appel de fonctions, paramètres et retours multiples

4.2. Valeurs de retour nommées : utilité et pièges

4.3. Fonctions variadiques (`...T`)

4.4. Fonctions comme valeurs de première classe, fonctions anonymes et closures

4.5. Instruction `defer` : ordre d'exécution LIFO, évaluation des arguments et cas d'usage

4.6. Pointeurs (`&`, `*`, `new`) et valeur `nil`

4.7. Passage par valeur vs passage par pointeur : sémantique et coût

4.8. Pile (*stack*) vs tas (*heap*) : introduction au modèle mémoire de Go

### Chapitre 5 : Structures de données intégrées

5.1. Tableaux (*arrays*) : taille fixe, valeur et cas d'usage

5.2. Slices : anatomie interne (pointeur, `len`, `cap`) et *backing array*

5.3. Manipulation de slices (`make`, `append`, `copy`, slicing, expression à 3 indices)

5.4. Pièges des slices : partage de mémoire, réallocation, fuites mémoire et `nil` vs slice vide

5.5. Le package standard `slices`

5.6. Maps : création, accès, idiome *comma ok*, suppression et ordre d'itération aléatoire

5.7. Pièges des maps : map `nil`, clés comparables, accès concurrent non sécurisé et package `maps`

5.8. Structs : définition, littéraux, champs anonymes, comparabilité et *struct tags*

5.9. Composition par imbrication (*struct embedding*) et promotion de champs/méthodes

5.10. Choisir la bonne structure de données selon le problème

### Chapitre 6 : Méthodes, interfaces et système de types

6.1. Méthodes et récepteurs (*receivers*)

6.2. *Value receiver* vs *pointer receiver* : règles de choix et ensembles de méthodes (*method sets*)

6.3. Types nommés, définitions de types (`type T U`) et alias de types (`type T = U`)

6.4. Interfaces en Go : satisfaction implicite et conception orientée comportement

6.5. Interfaces essentielles de la bibliothèque standard (`fmt.Stringer`, `error`, `io.Reader`, `io.Writer`, `sort.Interface`)

6.6. Petites interfaces, composition d'interfaces et règle « accepter des interfaces, retourner des structs »

6.7. Interface vide (`any` / `interface{}`), *type assertions* et *type switches*

6.8. Représentation interne d'une interface et piège de l'interface non-`nil` contenant un pointeur `nil`

6.9. Composition vs héritage : concevoir sans classes en Go

### Chapitre 7 : Gestion des erreurs et panics

7.1. Philosophie de la gestion d'erreurs en Go : les erreurs sont des valeurs

7.2. L'interface `error`, `errors.New` et `fmt.Errorf`

7.3. Enrichir et chaîner les erreurs (*error wrapping* avec `%w` et `errors.Join`)

7.4. Inspecter les erreurs avec `errors.Is` et `errors.As`

7.5. Erreurs sentinelles vs types d'erreurs personnalisés vs erreurs opaques

7.6. `panic` et `recover` : fonctionnement, cas légitimes et erreurs à éviter

7.7. Stratégies de gestion d'erreurs dans une application complète (frontières, logs, retries)

### Chapitre 8 : Génériques et itérateurs modernes

8.1. Pourquoi les génériques en Go : problèmes résolus et limites

8.2. Fonctions génériques et paramètres de type (`[T any]`)

8.3. Contraintes de type, `comparable`, opérateur d'approximation `~T` et unions de types

8.4. Types génériques (structures de données paramétrées) et inférence de type

8.5. Itérateurs fonctionnels (`iter.Seq`, `iter.Seq2`) et `range` sur fonction (Go 1.23+)

8.6. Quand utiliser les génériques vs les interfaces

### Chapitre 9 : Packages, modules et architecture de projet

9.1. Packages, visibilité (identifiants exportés vs non exportés) et cycles d'importation

9.2. Fonction `init()` : ordre d'exécution et risques de couplage caché

9.3. Modules Go en profondeur : versionnement sémantique, Minimal Version Selection (MVS), `go.sum` et proxy

9.4. Commandes de gestion de dépendances (`go get`, `go mod tidy`, `go mod vendor`, `replace`)

9.5. Workspaces multi-modules avec `go.work`

9.6. Le répertoire `internal/` et le contrôle d'accès entre packages

9.7. Structuration idiomatique d'un projet Go (`cmd/`, `internal/`, `pkg/`, organisation par domaine)

## PARTIE 3 — ALGORITHMIQUE ET STRUCTURES DE DONNÉES EN GO

### Chapitre 10 : Algorithmique et structures de données en Go

10.1. Complexité temporelle et spatiale (notation Big O)

10.2. Implémentation de listes chaînées, piles (*stacks*) et files (*queues*) en Go

10.3. Tas (*heaps*) et files de priorité avec `container/heap`

10.4. Tables de hachage et fonctionnement interne des `map` en Go

10.5. Arbres (arbres binaires, BST, tries) et parcours (DFS, BFS)

10.6. Graphes : représentations et algorithmes classiques (BFS, DFS, Dijkstra, tri topologique)

10.7. Algorithmes de recherche (recherche binaire avec `slices.BinarySearch`) et de tri (`slices.SortFunc`)

10.8. Récursivité, backtracking et programmation dynamique en Go

10.9. Résolution de problèmes algorithmiques en Go idiomatique

## PARTIE 4 — CONCURRENCE ET PARALLÉLISME EN GO

### Chapitre 11 : Fondamentaux de la concurrence en Go

11.1. Concurrence vs parallélisme

11.2. Goroutines : création, coût mémoire, pile dynamique et cycle de vie

11.3. Synchronisation de base avec `sync.WaitGroup`

11.4. *Data races*, modèle mémoire de Go (*The Go Memory Model*) et détecteur `-race`

11.5. Introduction à l'ordonnanceur Go (modèle G-M-P et `GOMAXPROCS`)

### Chapitre 12 : Channels et multiplexage

12.1. Philosophie CSP (« partager la mémoire en communiquant »)

12.2. Channels non tamponnés (*unbuffered*) : synchronisation directe

12.3. Channels tamponnés (*buffered*) : capacité, blocage et dimensionnement

12.4. Fermeture d'un channel (`close`), lecture *comma ok* et parcours avec `for range`

12.5. Channels directionnels (`chan<- T`, `<-chan T`) dans les signatures de fonctions

12.6. Instruction `select` : multiplexage, `default`, timeouts et annulation

12.7. Pièges des channels : channel `nil`, channel fermé, deadlocks et fuites de goroutines

### Chapitre 13 : Primitives de synchronisation et `context`

13.1. `sync.Mutex` et `sync.RWMutex` : quand préférer un mutex à un channel

13.2. `sync.Once`, `sync.OnceValue` et initialisation paresseuse sûre

13.3. `sync.Pool` pour réduire la pression sur le garbage collector

13.4. `sync.Map`, `sync.Cond` et opérations atomiques (`sync/atomic`)

13.5. `context.Context` : annulation (`WithCancel`), deadlines (`WithDeadline`), timeouts (`WithTimeout`)

13.6. Propagation de valeurs dans `context.WithValue` : règles et abus à éviter

13.7. Coordination de goroutines avec retour d'erreurs via `golang.org/x/sync/errgroup`

### Chapitre 14 : Patterns de concurrence en production

14.1. Worker Pools (pool de travailleurs borné)

14.2. Fan-out et Fan-in

14.3. Pipelines concurrents avec annulation propre

14.4. Limitation de concurrence (sémaphores) et *rate limiting* (`golang.org/x/time/rate`)

14.5. Arrêt gracieux (*graceful shutdown*) avec `os/signal` et `context`

14.6. Détecter et corriger les fuites de goroutines (tests avec `goleak` et profils `pprof`)

## PARTIE 5 — BIBLIOTHÈQUE STANDARD ESSENTIELLE

### Chapitre 15 : Entrées/sorties, fichiers et formats de données

15.1. Architecture I/O en Go : `io.Reader`, `io.Writer`, `io.Closer`, `io.Copy` et composition de flux

15.2. Lecture et écriture tamponnées avec `bufio` (`Scanner`, `Reader`, `Writer`)

15.3. Système de fichiers avec `os`, `path/filepath` et permissions

15.4. Systèmes de fichiers abstraits (`io/fs`) et embarquement de ressources (`embed`)

15.5. Sérialisation JSON avec `encoding/json` : `Marshal`/`Unmarshal`, streaming (`Encoder`/`Decoder`), tags et types personnalisés

15.6. Manipulation des formats CSV (`encoding/csv`) et XML (`encoding/xml`)

15.7. Génération de texte et HTML sécurisé (`text/template` et `html/template`)

### Chapitre 16 : Temps, texte, logs et interaction système

16.1. Gestion du temps avec `time` (`Time`, `Duration`, fuseaux horaires, format de référence `2006-01-02`, `Timer` et `Ticker`)

16.2. Manipulation avancée de chaînes et d'octets (`strings`, `strings.Builder`, `bytes`, `strconv`, `unicode/utf8`)

16.3. Expressions régulières avec `regexp` (moteur RE2 et performances)

16.4. Logging structuré avec `log/slog` (niveaux, attributs, handlers JSON/Text, corrélation avec `context`)

16.5. Parsing d'arguments CLI (`flag`), variables d'environnement (`os.Getenv`/`LookupEnv`)

16.6. Exécution de processus externes (`os/exec`) et gestion des signaux système (`os/signal`)

## PARTIE 6 — TESTS, QUALITÉ DE CODE ET GÉNIE LOGICIEL EN GO

### Chapitre 17 : Tests, benchmarks et fuzzing en Go

17.1. Fondamentaux du package `testing` (`*_test.go`, `t.Error`, `t.Fatal`, `go test`)

17.2. *Table-driven tests* et sous-tests (`t.Run`, `t.Parallel`)

17.3. Helpers de test (`t.Helper`), nettoyage (`t.Cleanup`), répertoires temporaires (`t.TempDir`) et `testdata/`

17.4. Doublures de test (*stubs*, *fakes*, *mocks*) avec les interfaces Go

17.5. Tester du code HTTP avec `net/http/httptest`

17.6. Tests de concurrence avec `-race`, détection de tests instables (*flaky*)

17.7. Benchmarks avec `testing.B` (`b.Loop`, `b.ReportAllocs`, éviter les optimisations parasites du compilateur)

17.8. Fuzzing natif avec `testing.F` (`go test -fuzz`)

17.9. Couverture de code (`go test -cover`), tests d'intégration et *build tags* (`//go:build`)

### Chapitre 18 : Génie logiciel et idiomes Go

18.1. Clarté, simplicité et idiomes Go (*Effective Go* et *Go Code Review Comments*)

18.2. Conception d'API de packages : valeurs zéro utiles et *functional options pattern*

18.3. Injection de dépendances explicite en Go (constructeurs, interfaces, absence de magie)

18.4. Principes SOLID et architecture en couches / hexagonale adaptés à Go

18.5. Gestion de la configuration d'une application (env, flags, fichiers, validation au démarrage)

18.6. Analyse statique et qualité : `go vet`, `staticcheck`, `golangci-lint`

18.7. Documentation idiomatique (`go doc`, commentaires de package, fonctions `Example*` testables)

18.8. Revue de code (*Code Review*) en Go

## PARTIE 7 — RÉSEAU, API WEB ET MICROSERVICES

### Chapitre 19 : Programmation réseau et HTTP avec la bibliothèque standard

19.1. Programmation réseau bas niveau TCP/UDP avec le package `net`

19.2. Rappels HTTP/1.1, HTTP/2, TLS et cycle requête/réponse

19.3. Serveur HTTP avec `net/http` : `http.Handler`, `http.HandlerFunc` et `http.ServeMux` moderne (Go 1.22+)

19.4. Conception et chaînage de middlewares HTTP (logging, récupération de panic, métriques, auth)

19.5. Configuration robuste d'un `http.Server` : timeouts (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`) et arrêt gracieux

19.6. Client HTTP robuste (`http.Client`) : timeouts, réutilisation des connexions (`http.Transport`), fermeture de `resp.Body`

19.7. Gestion des requêtes multipart, téléversement/téléchargement en streaming et contexte HTTP

### Chapitre 20 : Construction d'API REST en production

20.1. Conception d'une API REST propre et cohérente (ressources, statuts HTTP, idempotence)

20.2. Décodage JSON strict, limites de taille (`http.MaxBytesReader`) et validation des entrées

20.3. Gestion centralisée des erreurs HTTP (RFC 9457 / Problem Details)

20.4. Pagination, filtrage, tri et versionnement d'API

20.5. Authentification (sessions, JWT, OAuth2/OIDC) et autorisation (RBAC/ABAC)

20.6. Sécurité des API : CORS, rate limiting, protection contre les attaques courantes (OWASP)

20.7. Documentation OpenAPI / Swagger et génération de code

20.8. Bibliothèque standard vs routeurs/frameworks (`chi`, `echo`, `gin`) : critères de choix

### Chapitre 21 : gRPC, Protocol Buffers et communication temps réel

21.1. Introduction aux RPC, HTTP/2 et Protocol Buffers (`.proto`)

21.2. Génération de code Go avec `protoc` / `buf` et évolution rétrocompatible des schémas

21.3. Services gRPC en Go : appels unaires (*unary*) et *streaming* (client, serveur, bidirectionnel)

21.4. Intercepteurs gRPC, métadonnées, deadlines, statuts d'erreur et health checking

21.5. Communication temps réel : WebSockets et Server-Sent Events (SSE) en Go

21.6. Choisir entre REST, gRPC, WebSockets et GraphQL

## PARTIE 8 — BASES DE DONNÉES, STOCKAGE ET MESSAGING

### Chapitre 22 : Bases de données relationnelles et SQL en Go

22.1. Architecture de `database/sql` et gestion du pool de connexions (`SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`)

22.2. Travailler avec PostgreSQL en Go (`pgx` et `pgxpool`)

22.3. Requêtes paramétrées, `Query`/`QueryRow`/`Exec`, `sql.Null*` et prévention des injections SQL

22.4. Transactions SQL, gestion des rollbacks et niveaux d'isolation

22.5. Migrations de schéma (`golang-migrate` ou `goose`)

22.6. Approches d'accès aux données : SQL pur vs `sqlx` vs `sqlc` vs GORM (compromis)

22.7. Tests d'intégration de la couche base de données (transactions de test, `testcontainers-go`)

### Chapitre 23 : Cache, stockage embarqué, NoSQL et messagerie

23.1. Redis en Go (`go-redis`) : cache-aside, TTL, invalidation, pipelines et verrous distribués

23.2. Bases embarquées (SQLite en Go, BoltDB / Pebble) et cas d'usage

23.3. Introduction aux bases NoSQL (MongoDB) en Go

23.4. Communication asynchrone et brokers de messages (Kafka, NATS, RabbitMQ)

23.5. Fiabilité des échanges : idempotence, *at-least-once delivery*, retries avec backoff exponentiel et *dead-letter queues*

23.6. Pattern Transactional Outbox

## PARTIE 9 — INTERNALS, PERFORMANCE ET OBSERVABILITÉ

### Chapitre 24 : Runtime Go et gestion mémoire avancée

24.1. Fonctionnement du Garbage Collector de Go (tri-color mark-and-sweep, write barriers, `GOGC`, `GOMEMLIMIT`)

24.2. *Escape analysis* (`go build -gcflags="-m"`) : comprendre ce qui alloue sur le tas

24.3. Alignement mémoire et padding des `struct`

24.4. Coût des allocations : slices pré-allouées, `strings.Builder`, conversions `string`/`[]byte`

24.5. Ordonnanceur Go (G-M-P) en profondeur : *work stealing*, appels système bloquants, préemption

24.6. Réflexion (`reflect`) et `unsafe` : fonctionnement, risques et quand les éviter

### Chapitre 25 : Profilage et optimisation des performances

25.1. Méthodologie d'optimisation : mesurer avant d'optimiser

25.2. Benchmarking rigoureux et comparaison statistique avec `benchstat`

25.3. Profilage CPU, mémoire (`heap`/`allocs`), goroutines, blocs et mutex avec `runtime/pprof` et `net/http/pprof`

25.4. Analyse des profils avec `go tool pprof` (top, list, flame graphs)

25.5. Analyse fine de la concurrence et de la latence avec `go tool trace`

25.6. Techniques concrètes de réduction d'allocations et d'optimisation de latence

### Chapitre 26 : Observabilité en production

26.1. Les trois piliers de l'observabilité : logs, métriques, traces

26.2. Logs structurés en production avec `log/slog` (échantillonnage, champs de corrélation, données sensibles)

26.3. Exposition de métriques Prometheus en Go (Counter, Gauge, Histogram, Summary, métriques runtime)

26.4. Tracing distribué avec OpenTelemetry (`otel`, propagation de contexte HTTP/gRPC)

26.5. Sondes de santé (`/healthz`, `/readyz`), tableaux de bord Grafana et diagnostic d'incidents

## PARTIE 10 — OUTILS CLI, SYSTÈMES, CONTENEURISATION ET CLOUD

### Chapitre 27 : Développement d'outils CLI et programmation système

27.1. Concevoir un outil CLI ergonomique (flags, sous-commandes, codes de sortie, `stdin`/`stdout`/`stderr`)

27.2. `flag` standard vs `cobra` / `urfave/cli`

27.3. Composition dans l'écosystème Unix (pipes, signaux, fichiers de configuration)

27.4. Compilation croisée (`GOOS`, `GOARCH`), binaires statiques (`CGO_ENABLED=0`) et réduction de taille (`-ldflags="-s -w"`)

27.5. Packaging et distribution de binaires (GoReleaser, checksums, Homebrew)

27.6. Interopérabilité C avec `cgo` : fonctionnement, coût de performance et alternatives

### Chapitre 28 : Conteneurisation, CI/CD et déploiement Cloud

28.1. Dockerfiles multi-étapes (*multi-stage builds*) pour Go : images `alpine`, `distroless` et `scratch`

28.2. Environnement de développement local avec Docker Compose (API Go + PostgreSQL + Redis)

28.3. Intégration continue (GitHub Actions) : formatage, linting, tests, `-race`, vulnérabilités et build

28.4. Déploiement de services Go sur Kubernetes (Deployments, Services, Probes, Requests/Limits, `GOMAXPROCS` en conteneur, arrêt gracieux)

28.5. Stratégies de déploiement (Rolling Update, Blue-Green, Canary) et Infrastructure as Code

### Chapitre 29 : Sécurité et fiabilité des applications Go

29.1. Gestion de la supply chain et détection de vulnérabilités avec `govulncheck`

29.2. Cryptographie avec la bibliothèque standard (`crypto/rand`, `crypto/sha256`, `crypto/aes`, `crypto/tls`) et hachage de mots de passe (`argon2`, `bcrypt`)

29.3. Sécurisation des communications réseau (TLS, mTLS, gestion des certificats)

29.4. Gestion des secrets et configuration sécurisée

29.5. Patterns de résilience en systèmes distribués : timeouts, retries avec jitter, circuit breakers, bulkheads

## PARTIE 11 — PROJETS PRATIQUES ET PORTFOLIO

### Chapitre 30 : Projets fondamentaux et outils CLI

30.1. Outil CLI d'analyse et de filtrage de fichiers logs

30.2. Outil de recherche concurrente dans des fichiers (type `grep` simplifié)

30.3. Vérificateur de liens / crawler HTTP concurrent avec worker pool, rate limiting et `context`

30.4. Outil CLI de sauvegarde ou synchronisation de fichiers avec checksums

### Chapitre 31 : Projets Backend et API

31.1. API REST complète de gestion de tâches/ressources avec PostgreSQL, migrations, authentification JWT et tests

31.2. Service de raccourcisseur d'URL avec cache Redis, rate limiting et métriques Prometheus

31.3. Serveur de chat temps réel concurrent via WebSockets

31.4. Microservice gRPC avec streaming, intercepteurs et tracing OpenTelemetry

### Chapitre 32 : Projets Systèmes et Infrastructure

32.1. Reverse proxy et load balancer HTTP avec health checks actifs

32.2. File de tâches (*job queue*) concurrente avec retries, timeouts et arrêt gracieux

32.3. Moteur de stockage clé-valeur persistant simplifié (journal WAL et compaction)

### Chapitre 33 : Projet final — Service Backend Go de bout en bout

33.1. Définition du besoin métier et des contraintes non fonctionnelles (SLA, débit, latence)

33.2. Conception de l'architecture et des contrats (REST / gRPC / événements)

33.3. Modélisation de la base de données et migrations versionnées

33.4. Implémentation du domaine, de la couche persistance et des handlers HTTP/gRPC

33.5. Traitement asynchrone par workers concurrents et gestion des erreurs

33.6. Suite de tests complète (unitaires, intégration avec conteneurs, `-race`, benchmarks)

33.7. Observabilité complète (`slog`, métriques Prometheus, traces OpenTelemetry)

33.8. Conteneurisation multi-stage Docker et pipeline CI/CD GitHub Actions

33.9. Profilage sous charge (`pprof`), optimisation mémoire/CPU et durcissement sécurité

33.10. Documentation technique (architecture, exploitation, API) et présentation du projet

## PARTIE 12 — PROFESSIONNALISATION ET CARRIÈRE D'INGÉNIEUR GO

### Chapitre 34 : Portfolio, Open Source et pratiques d'équipe

34.1. Construire un profil GitHub professionnel d'ingénieur Go

34.2. Rédiger des README techniques, des benchmarks reproductibles et des documents d'architecture (RFC / ADR)

34.3. Contribuer à des projets Open Source en Go

34.4. Travailler efficacement en équipe (revues de code, pair programming, gestion d'incidents / post-mortems)

### Chapitre 35 : Préparation aux entretiens techniques Go

35.1. Questions fondamentales sur le langage Go et ses pièges classiques (slices, interfaces `nil`, `defer`, erreurs)

35.2. Questions avancées sur la concurrence, les channels, `context` et le runtime (GC, scheduler)

35.3. Exercices de *live coding* et d'algorithmique en Go

35.4. Conception de systèmes (*System Design*) backend et distribués

35.5. Études de cas : débogage d'un service lent ou d'une fuite mémoire en production

35.6. Entretiens comportementaux et présentation de projets techniques

35.7. Spécialisations et évolution de carrière (Backend Engineer, Cloud/Platform Engineer, Systems/Distributed Systems Engineer, DevOps/SRE)
