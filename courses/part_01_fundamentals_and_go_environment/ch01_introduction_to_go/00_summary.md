# Synthèse — Chapitre 1 : Introduction au langage Go

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 1 — Introduction au langage Go (`1.1` à `1.6`)

---

## Points essentiels du chapitre

| Point | Notions clés à maîtriser |
| :--- | :--- |
| **[1.1 — Qu'est-ce que Go ?](./01_what_is_go/course.md)** | Créé chez Google en 2007 (Griesemer, Pike, Thompson), open source en 2009, Go 1.0 en 2012. Philosophie : simplicité (25 mots-clés), lisibilité, compilation rapide, composition sans héritage, gestion explicite des erreurs, promesse de compatibilité Go 1. |
| **[1.2 — Modèle d'exécution](./02_execution_model/course.md)** | Compilation native AOT en binaire autonome, typage statique fort (pas de conversions numériques implicites), runtime embarqué (Garbage Collector concurrent à faible latence, ordonnanceur M:N de goroutines, *netpoller* asynchrone, valeurs zéro et vérification des bornes). |
| **[1.3 — Domaines d'application](./03_application_domains/course.md)** | Points forts : infrastructure Cloud/DevOps (Kubernetes, Docker, Terraform), services backend & API, réseau/proxies (Caddy, Traefik), systèmes distribués (etcd, Prometheus, CockroachDB), outils CLI. Moins adapté au ML/Data Science pur, aux GUI riches et au temps réel dur sans GC. |
| **[1.4 — Go face aux autres langages](./04_go_vs_other_languages/course.md)** | Compromis pragmatique entre productivité et performances : plus simple/rapide à compiler que Rust/C++, plus performant et simple à déployer que Python/Node.js, plus léger au démarrage que Java/JVM. |
| **[1.5 — Le métier d'ingénieur Go](./05_go_engineer_role/course.md)** | Profils Backend, Cloud/Platform, Systèmes distribués et SRE. Attentes clés : code idiomatique, concurrence sans *data races* ni fuites, timeouts et arrêt gracieux, tests systématiques, diagnostic mesuré (`pprof`, `trace`). |
| **[1.6 — Écosystème Go](./06_go_ecosystem/course.md)** | Bibliothèque standard très riche (`net/http`, `encoding/json`, `crypto/*`, `log/slog`, `testing`), extensions officielles `golang.org/x/...`, modules vérifiés par `GOPROXY` + `GOSUMDB` (`go.sum`), cycle de release semestriel. |

---

## Checklist de validation avant de passer au Chapitre 2

- [ ] Je peux expliquer pourquoi Go compile en binaire natif tout en embarquant un runtime et un Garbage Collector.
- [ ] Je peux justifier techniquement le choix de Go (ou d'un autre langage) selon le domaine d'un projet.
- [ ] Je connais le rôle de la bibliothèque standard, de `golang.org/x/...`, de `pkg.go.dev`, de `GOPROXY` et de `GOSUMDB`.
- [ ] J'ai compilé et exécuté l'exemple du point [`1.2`](./02_execution_model/exercises/main.go).
