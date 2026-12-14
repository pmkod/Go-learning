# 1.3. Domaines d'application de Go (backend, cloud/DevOps, CLI, réseau, systèmes distribués)

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 1 — Introduction au langage Go
- **Point du sommaire** : `1.3` (`sources/table_of_contents.md`)

---

## 1. Intuition

Un langage de programmation ne brille pas de façon uniforme dans tous les domaines : ses caractéristiques techniques (modèle d'exécution, gestion mémoire, bibliothèque standard, distribution) déterminent naturellement les problèmes pour lesquels il est le plus pertinent.

Les propriétés de Go — binaire natif autonome, démarrage rapide, concurrence peu coûteuse, bibliothèque standard réseau complète et maintenance aisée — expliquent pourquoi il s'est imposé comme langage dominant dans le **backend**, l'**infrastructure cloud**, les **outils CLI** et les **systèmes distribués**, tout en restant marginal dans d'autres secteurs.

---

## 2. Explication structurée

### 2.1. Domaines de prédilection de Go

| Domaine | Pourquoi Go est particulièrement adapté | Projets de référence écrits en Go |
| :--- | :--- | :--- |
| **Infrastructure Cloud & DevOps** | Binaire statique unique sans dépendances d'exécution, faible empreinte mémoire, excellent support Linux/réseau, concurrence pour orchestrer de nombreux états | **Docker / Moby**, **Kubernetes**, **Terraform / OpenTofu**, **Helm**, **Consul**, **Vault**, **Argo CD** |
| **Services Backend, API REST et microservices** | Package `net/http` prêt pour la production, support gRPC/Protobuf natif, faible latence prévisible, montée en charge horizontale et verticale efficace | Services backend chez Google, Uber, Cloudflare, Twitch, Monzo, Mercado Libre, Datadog |
| **Programmation réseau et proxies** | Modèle goroutine-par-connexion adossé au *netpoller* asynchrone, pile TLS (`crypto/tls`) complète dans la bibliothèque standard | **Caddy**, **Traefik**, **CoreDNS**, **Tailscale**, **ngrok** |
| **Systèmes distribués, bases de données et observabilité** | Gestion fine des entrées/sorties disque et réseau, primitifs de synchronisation clairs, outils de profilage (`pprof`, `trace`) intégrés | **etcd**, **Prometheus**, **Grafana Loki**, **CockroachDB**, **InfluxDB**, **NATS**, **MinIO** |
| **Outils CLI et automatisation** | Compilation croisée triviale (Linux, macOS, Windows), exécution instantanée, distribution sous forme d'un seul exécutable sans exiger de runtime chez l'utilisateur | **GitHub CLI (`gh`)**, **Hugo**, **fzf**, **kubectl**, **jq**-like / outils internes d'entreprise |

### 2.2. Pourquoi ces propriétés convergent dans le cloud et le backend

Prenons un service HTTP recevant 10 000 connexions simultanées :
- Avec un modèle « un thread OS par connexion », la mémoire réservée aux piles de threads (souvent plusieurs Mo par thread) et le coût des changements de contexte noyau deviennent rapidement limitants.
- Avec Go, le serveur `net/http` attribue **une goroutine par connexion** (pile initiale de 2 Ko). Lorsque la goroutine attend une lecture réseau ou une requête SQL, l'ordonnanceur Go la suspend sans bloquer le thread OS et exécute une autre goroutine prête. Le code reste séquentiel et lisible (pas de chaînes de *callbacks* ni de distinction synchrone/asynchrone `async`/`await` qui divise l'écosystème).

Prenons un outil CLI distribué à des développeurs sous Linux, macOS (Intel et Apple Silicon) et Windows :
- En Python ou Node.js, l'utilisateur doit disposer de la bonne version de l'interpréteur et des dépendances.
- En Go, on compile un exécutable par couple `GOOS`/`GOARCH` et l'utilisateur télécharge un fichier unique immédiatement exécutable.

### 2.3. Domaines où Go n'est généralement pas le premier choix

Connaître les limites d'un langage est aussi important que connaître ses forces :

- **Calcul scientifique, Deep Learning et Data Science** : l'écosystème dominant repose sur Python (NumPy, PyTorch, JAX, scikit-learn) adossé à C++/CUDA. Go intervient plutôt autour des modèles (serving, pipelines d'ingestion, orchestration, API d'inférence).
- **Systèmes temps réel dur, noyaux d'OS et microcontrôleurs très contraints** : la présence d'un garbage collector et la taille minimale du runtime rendent C, C++ ou Rust mieux adaptés (bien que le projet communautaire *TinyGo* cible certains microcontrôleurs et WebAssembly avec un sous-ensemble du runtime).
- **Applications mobiles natives et interfaces graphiques (GUI) riches** : Swift/Kotlin (ou Flutter/React Native) dominent le mobile ; TypeScript/HTML/CSS dominent le frontend web. Go est rarement utilisé pour l'interface utilisateur, mais fréquemment pour le backend qui l'alimente.
- **Moteurs de jeux AAA** : C++ (et C# pour le scripting dans certains moteurs) reste la référence pour le contrôle bas niveau de la mémoire, du SIMD et des API graphiques.

---

## 3. Pratique / Code

Pour illustrer concrètement la capacité de Go dans le domaine réseau/backend **sans aucune dépendance externe**, voici un serveur HTTP minimal utilisant uniquement la bibliothèque standard (`net/http`) :

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})

	addr := ":8080"
	log.Printf("Serveur HTTP en écoute sur %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
```

Points notables dès cet exemple minimal :
- `net/http` inclut nativement un serveur HTTP/1.1 et HTTP/2 concurrent (chaque requête est traitée dans sa propre goroutine).
- Depuis Go 1.22, `http.ServeMux` supporte directement les méthodes HTTP et les paramètres de chemin dans les routes (ici `"GET /healthz"`).
- En production, on configurera explicitement un `http.Server` avec des timeouts et un arrêt gracieux (voir Partie 7, Chapitre 19).

---

## 4. Pièges courants et compromis

- **Choisir Go par effet de mode sur un domaine inadapté** : écrire un pipeline d'entraînement de modèles ML ou une application desktop graphique complexe en Go impose de recréer ou d'intégrer péniblement des bibliothèques existantes ailleurs.
- **Surestimer le besoin d'un framework web massif** : venant d'autres écosystèmes (Django, Spring Boot, NestJS), certains développeurs installent immédiatement un framework lourd alors que la bibliothèque standard (`net/http`, `encoding/json`, `database/sql`, `log/slog`) couvre déjà une grande partie des besoins d'un service backend.
- **Compromis de l'écosystème** : Go est extrêmement riche pour le réseau, la concurrence, les protocoles cloud et l'infrastructure, mais plus restreint sur le traitement multimédia, les GUI natives ou les bibliothèques statistiques spécialisées.

---

## 5. Vérification

1. Citez trois propriétés techniques de Go qui expliquent son adoption massive dans les outils Cloud/DevOps (Kubernetes, Docker, Terraform, Prometheus).
2. Pourquoi la distribution d'un outil CLI écrit en Go est-elle plus simple que celle d'un outil CLI écrit en Python ?
3. Pour chacun des projets suivants, indiquez si Go est un choix pertinent ou non, et justifiez en une phrase :
   - a) Un reverse proxy HTTP/gRPC à forte concurrence ;
   - b) Un firmware embarqué sur un microcontrôleur doté de 32 Ko de RAM ;
   - c) Une API REST métier avec authentification et base PostgreSQL.

---

## 6. À retenir

- Go excelle dans cinq grands domaines : **infrastructure Cloud/DevOps**, **backend et API/microservices**, **programmation réseau/proxies**, **systèmes distribués et observabilité**, et **outils CLI**.
- Cette spécialisation découle directement de son architecture : binaire natif autonome, compilation croisée, faible latence, concurrence par goroutines et bibliothèque standard orientée réseau.
- Go est généralement moins adapté au calcul scientifique/ML pur, aux systèmes embarqués temps réel dur et aux interfaces graphiques natives.

---

### Références fiables

- *Use Cases — The Go Programming Language* — `go.dev/solutions/use-cases`
- *Case Studies* — `go.dev/solutions/case-studies`
- Documentation du package `net/http` — `pkg.go.dev/net/http`
