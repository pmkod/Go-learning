# 1.5. Le métier d'ingénieur Go

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 1 — Introduction au langage Go
- **Point du sommaire** : `1.5` (`sources/table_of_contents.md`)

---

## 1. Intuition

Maîtriser la syntaxe de Go ne prend que quelques semaines. Devenir un **bon ingénieur Go** demande davantage : il s'agit de savoir concevoir, tester, observer et exploiter des logiciels fiables en production, en tirant parti des forces du langage et en évitant ses pièges réels (fuites de goroutines, *data races*, gestion d'erreurs incomplète, pression excessive sur le garbage collector, timeouts absents).

Connaître les attentes concrètes du métier dès le début du parcours permet d'orienter l'apprentissage vers des compétences réellement utilisées en entreprise.

---

## 2. Explication structurée

### 2.1. Les principaux profils d'ingénieurs Go

Dans l'industrie, un ingénieur Go évolue généralement dans l'un des quatre rôles suivants (souvent hybrides) :

| Profil | Missions typiques | Compétences clés associées à Go |
| :--- | :--- | :--- |
| **Backend Engineer** | Conception d'API REST/gRPC, logique métier, accès bases de données, traitements asynchrones | `net/http`, gRPC/Protobuf, PostgreSQL (`pgx`/`database/sql`), Redis, Kafka/NATS, tests d'intégration |
| **Cloud / Platform Engineer** | Construction de plateformes internes, opérateurs Kubernetes, outils CLI d'entreprise, automatisation d'infrastructure | API Kubernetes (`client-go`), contrôleurs, Docker, Terraform providers, CLI (`flag`/`cobra`), sécurité |
| **Systems / Distributed Systems Engineer** | Proxys, moteurs de stockage, files distribuées, systèmes à forte charge et faible latence | Concurrence avancée, réseau TCP/TLS, profilage (`pprof`, `trace`), optimisation mémoire/GC, tolérance aux pannes |
| **SRE / DevOps Engineer** | Fiabilité, observabilité, outillage d'exploitation, réponse aux incidents, automatisation | Métriques Prometheus, OpenTelemetry, `log/slog`, sondes de santé, diagnostic CPU/mémoire/goroutines en production |

### 2.2. Les attentes techniques réelles au quotidien

Au-delà d'écrire du code qui compile, un ingénieur Go professionnel est attendu sur cinq axes concrets :

1. **Écrire du Go idiomatique et maintenable**
   - Code simple, lisible et conforme à `gofmt` et aux conventions de *Effective Go* et *Go Code Review Comments*.
   - Interfaces petites et définies côté consommateur, injection de dépendances explicite, gestion d'erreurs rigoureuse avec contexte (`fmt.Errorf("...: %w", err)`).

2. **Maîtriser la concurrence sans bugs cachés**
   - Savoir choisir entre un `sync.Mutex` et un channel.
   - Propager `context.Context` pour les annulations et deadlines.
   - Garantir qu'aucune goroutine lancée ne reste bloquée indéfiniment (prévention des fuites de goroutines) et valider systématiquement avec `go test -race`.

3. **Concevoir pour la production (robustesse et sécurité)**
   - Toujours configurer des timeouts explicites sur les serveurs et clients réseau (`http.Server`, `http.Client`, requêtes SQL).
   - Implémenter l'arrêt gracieux (*graceful shutdown*) lors de la réception de signaux système (`SIGINT`, `SIGTERM`).
   - Fermer systématiquement les ressources (`resp.Body.Close()`, fichiers, transactions SQL, connexions).

4. **Tester, mesurer et diagnostiquer**
   - Écrire des tests unitaires (*table-driven tests*), des tests d'intégration et des benchmarks reproductibles.
   - Savoir utiliser `pprof` et `go tool trace` pour diagnostiquer un pic CPU, une fuite mémoire ou une contention de verrou, plutôt que d'optimiser à l'aveugle.

5. **Communiquer des compromis techniques**
   - Savoir expliquer en revue de code ou dans un document d'architecture (ADR/RFC) pourquoi une solution simple sans dépendance externe est préférable à une abstraction complexe, ou quand une dépendance externe est justifiée.

### 2.3. Progression d'apprentissage dans ce parcours

Le sommaire (`sources/table_of_contents.md`) suit directement cette montée en compétence :
- **Parties 1 et 2** : environnement, syntaxe complète et idiomes du langage ;
- **Parties 3 et 4** : structures de données, algorithmique et concurrence sûre ;
- **Parties 5 et 6** : bibliothèque standard, tests, benchmarks et qualité logicielle ;
- **Parties 7 et 8** : réseau, API REST/gRPC, bases de données et messagerie ;
- **Parties 9 et 10** : internals du runtime, performance, observabilité, CLI, Docker/Cloud et sécurité ;
- **Parties 11 et 12** : projets complets et préparation professionnelle.

---

## 3. Pratique / Code

En pratique, voici la différence concrète entre un code « qui fonctionne sur le poste du développeur » et un code pensé pour la production lors d'un appel HTTP sortant :

```go
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// fetchStatus illustre des réflexes d'ingénieur Go :
// - contexte avec timeout explicite ;
// - client HTTP dédié (ne pas utiliser http.DefaultClient sans timeout) ;
// - fermeture garantie du corps de réponse (defer resp.Body.Close()).
func fetchStatus(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("création requête %s: %w", url, err)
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("exécution requête %s: %w", url, err)
	}
	defer resp.Body.Close()

	// Vider le corps (jusqu'à une limite raisonnable) permet la réutilisation de la connexion TCP.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	return resp.StatusCode, nil
}
```

Cet exemple mobilise des notions que nous détaillerons progressivement dans les Parties 2, 4, 5 et 7, mais il montre dès maintenant le niveau de rigueur visé par le métier : aucune ressource n'est abandonnée ouverte, aucun appel réseau ne peut bloquer indéfiniment, et chaque erreur est enrichie avec son contexte.

---

## 4. Pièges courants et compromis

- **Confondre « connaître la syntaxe » et « maîtriser l'ingénierie Go »** : la syntaxe s'apprend vite, ce qui crée parfois un faux sentiment de maîtrise. Les difficultés réelles surviennent sur la concurrence, le cycle de vie des ressources, le modèle mémoire et l'architecture de packages.
- **Sur-architecturer prématurément** : multiplier les couches d'abstraction, interfaces inutiles et frameworks lourds va à l'encontre de l'efficacité de Go. En Go, on commence simple et on introduit une abstraction uniquement lorsqu'un besoin concret (testabilité, deuxième implémentation réelle, découplage d'une frontière I/O) le justifie.
- **Négliger l'environnement système et réseau** : comme Go est massivement utilisé côté serveur et infrastructure, une faible compréhension de Linux, HTTP, TCP, SQL et Docker limite rapidement l'autonomie d'un ingénieur Go.

---

## 5. Vérification

1. Quelles sont les quatre grandes familles de postes dans lesquelles Go est le plus demandé, et quelles compétences complémentaires à Go reviennent dans chacune ?
2. Citez trois réflexes de production qui distinguent un code Go professionnel d'un simple prototype.
3. Pourquoi le principe « mesurer avant d'optimiser » est-il particulièrement important dans le métier d'ingénieur Go ?

---

## 6. À retenir

- Le métier d'ingénieur Go couvre principalement le **backend**, le **cloud/plateforme**, les **systèmes distribués** et le **SRE/DevOps**.
- L'exigence porte moins sur des astuces syntaxiques que sur la **clarté du code**, la **concurrence sûre**, la **gestion explicite des erreurs et des timeouts**, les **tests** et la **capacité à diagnostiquer en production**.
- Devenir ingénieur Go implique de combiner maîtrise du langage Go et fondamentaux solides en systèmes (Linux, réseau, bases de données, conteneurs).

---

### Références fiables

- *Effective Go* — `go.dev/doc/effective_go`
- *Go Code Review Comments* — `go.dev/wiki/CodeReviewComments`
- *100 Go Mistakes and How to Avoid Them* — Teiva Harsanyi
- *Go Developer Survey* — `go.dev/blog/survey`
