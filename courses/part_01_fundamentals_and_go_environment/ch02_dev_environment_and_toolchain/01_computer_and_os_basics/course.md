# 2.1. Fonctionnement d'un ordinateur et bases des systèmes d'exploitation

- **Partie** : Partie 1 — Fondamentaux de l'informatique et environnement Go
- **Chapitre** : Chapitre 2 — Environnement de développement et chaîne d'outils Go
- **Point du sommaire** : `2.1` (`sources/table_of_contents.md`)

---

## 1. Intuition

Un programme Go ne s'exécute pas dans le vide : il exécute des instructions sur un **processeur (CPU)**, lit et écrit des données en **mémoire vive (RAM)**, et passe par le **système d'exploitation (OS)** pour accéder au disque, au réseau ou au terminal.

Comprendre les bases du matériel et de l'OS dès le départ permet de donner un sens concret aux notions centrales de Go que vous rencontrerez ensuite : pile (*stack*) vs tas (*heap*), threads OS vs goroutines, descripteurs de fichiers, signaux système, variables d'environnement et codes de sortie.

---

## 2. Explication structurée

### 2.1. Architecture matérielle minimale d'une machine

Un ordinateur exécute des programmes en coordonnant quatre composants principaux :

1. **Processeur (CPU)**
   - Exécute des instructions machine (additions, comparaisons, sauts, chargements mémoire).
   - Contient plusieurs **cœurs physiques** (et souvent plusieurs cœurs logiques via le SMT/*Hyper-Threading*) capables d'exécuter plusieurs flux d'instructions en parallèle.
   - Dispose de **registres** (mémoire interne immédiate de quelques dizaines à centaines d'octets) et de **caches L1/L2/L3** (mémoire très rapide placée près des cœurs pour éviter d'attendre la RAM principale).

2. **Mémoire vive (RAM)**
   - Mémoire volatile adressable par octet, beaucoup plus rapide que le disque mais effacée à l'extinction.
   - C'est dans la RAM que le système d'exploitation charge le code machine d'un programme et ses données pendant l'exécution.

3. **Stockage persistant (SSD / NVMe / HDD)**
   - Conserve les fichiers et binaires de façon durable, mais les accès sont nettement plus lents que la RAM.

4. **Interfaces réseau et périphériques d'E/S (I/O)**
   - Cartes réseau, claviers, terminaux. Leurs opérations ont des latences très supérieures à celles du CPU (millisecondes sur un réseau contre nanosecondes pour un accès cache L1).

#### Ordres de grandeur de latence (repères utiles en ingénierie performance)

| Opération | Ordre de grandeur typique | Conséquence pour un programme Go |
| :--- | :--- | :--- |
| Accès cache CPU L1 | ~1 ns | Les données contiguës en mémoire (tableaux/slices) exploitent très bien le cache |
| Accès RAM principale | ~50–100 ns | Suivre beaucoup de pointeurs dispersés coûte plus cher que parcourir une slice contiguë |
| Lecture SSD NVMe | ~10–100 µs | Tamponner les lectures/écritures disque (`bufio`) évite de multiplier les appels système |
| Requête réseau locale / Internet | ~0,1 ms à > 100 ms | Un programme réseau passe l'essentiel de son temps à attendre des I/O : c'est là que les goroutines excellent |

### 2.2. Rôle du système d'exploitation (OS) et du noyau (*kernel*)

Le **noyau (*kernel*)** du système d'exploitation (Linux, noyau XNU de macOS, noyau Windows NT) s'exécute dans un mode privilégié (**espace noyau / *kernel space***) avec accès direct au matériel. Les programmes utilisateurs — dont vos binaires Go — s'exécutent dans un mode restreint (**espace utilisateur / *user space***).

Pour ouvrir un fichier, lire sur une socket réseau ou allouer de la mémoire auprès de l'OS, un programme effectue un **appel système (*syscall*)**, qui bascule temporairement vers le noyau. Les appels système sont sécurisés mais ont un coût : c'est pourquoi les programmes performants limitent le nombre d'appels système inutiles (par exemple en utilisant des tampons `bufio`).

### 2.3. Processus, mémoire virtuelle et threads

- **Processus (*process*)** : instance d'un programme en cours d'exécution. Chaque processus possède :
  - un identifiant unique (**PID**) ;
  - son propre **espace d'adressage virtuel** (isolé des autres processus : un processus ne peut pas lire directement la RAM d'un autre) ;
  - sa table de **descripteurs de fichiers** (*file descriptors* : fichiers ouverts, sockets, pipes) ;
  - son propre environnement (variables d'environnement, répertoire courant, utilisateur/permissions).
- **Segments mémoire d'un processus** :
  - **Code (*text*)** : instructions machine du programme (en lecture seule) ;
  - **Données globales / statiques** : variables globales et constantes ;
  - **Pile (*stack*)** : mémoire structurée en cadres d'appel (*stack frames*) pour les variables locales et adresses de retour des fonctions ; allocation/libération immédiate ;
  - **Tas (*heap*)** : zone d'allocation dynamique pour les données dont la durée de vie dépasse l'appel de fonction (gérée par le Garbage Collector en Go).
- **Thread OS** : unité d'exécution ordonnancée par le noyau à l'intérieur d'un processus. Plusieurs threads d'un même processus partagent le même espace mémoire (tas, variables globales, descripteurs de fichiers), mais chacun possède sa propre pile et ses registres.
  - **Lien direct avec Go** : une **goroutine** n'est pas un thread OS. Le runtime Go crée un nombre limité de threads OS et y exécute de nombreuses goroutines en espace utilisateur, ce qui réduit fortement le coût de création, de mémoire et de changement de contexte.

### 2.4. Flux standard, codes de sortie, variables d'environnement et signaux

Tout programme lancé sous un OS POSIX (Linux, macOS) hérite de quatre mécanismes système que Go expose directement via le package `os` :

1. **Trois flux standard (*standard streams*)** :
   - `stdin` (descripteur `0`) : entrée standard (`os.Stdin`) ;
   - `stdout` (descripteur `1`) : sortie standard des résultats (`os.Stdout`) ;
   - `stderr` (descripteur `2`) : sortie standard des erreurs et diagnostics (`os.Stderr`).
2. **Code de sortie (*exit code*)** : entier retourné au processus parent à la fin de l'exécution (`0` = succès ; non nul, généralement `1` à `255` = erreur).
3. **Variables d'environnement** : paires `CLÉ=VALEUR` transmises au processus au démarrage (`PATH`, `HOME`, `GOPATH`, `PORT`, etc.).
4. **Signaux système** : notifications asynchrones envoyées au processus (ex. `SIGINT` lors de `Ctrl+C`, `SIGTERM` lors de l'arrêt d'un conteneur Docker ou Kubernetes, `SIGKILL` qui tue immédiatement le processus sans interception possible).

---

## 3. Pratique / Code

Ce petit programme Go interroge directement les informations fournies par l'OS et le matériel via les packages standards `os` et `runtime` :

```go
package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erreur récupération répertoire :", err)
		os.Exit(1)
	}

	fmt.Printf("PID du processus     : %d\n", os.Getpid())
	fmt.Printf("OS / Architecture    : %s / %s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Cœurs logiques CPU   : %d\n", runtime.NumCPU())
	fmt.Printf("Répertoire courant   : %s\n", wd)
	fmt.Printf("Variable PATH définie: %t\n", os.Getenv("PATH") != "")
}
```

Ce programme montre déjà la distinction entre `os.Stdout` (`fmt.Printf`) pour la sortie normale et `os.Stderr` (`fmt.Fprintln(os.Stderr, ...)`) + `os.Exit(1)` pour signaler un échec au système d'exploitation.

---

## 4. Pièges courants et compromis

- **Confondre processus, thread OS et goroutine** :
  - Un processus isole la mémoire (changement de contexte coûteux).
  - Un thread OS partage la mémoire du processus mais est géré par le noyau (pile de taille fixe importante, souvent 1 à 8 Mo sur Linux/macOS, et changements de contexte impliquant le noyau).
  - Une goroutine est gérée par le runtime Go (pile dynamique démarrant à 2 Ko, ordonnancement en espace utilisateur).
- **Écrire les messages d'erreur ou de logs sur `stdout` dans un outil CLI** : si l'utilisateur redirige `stdout` vers un fichier ou un pipe (`mon-outil | jq`), mélanger les messages d'erreur dans `stdout` corrompt la sortie. Les erreurs et diagnostics doivent aller sur `stderr`.
- **Oublier de fermer les fichiers ou connexions réseau** : chaque fichier ou socket consomme un *file descriptor* au niveau de l'OS. Un processus Linux a une limite (`ulimit -n`, souvent 1024 ou plus) ; fuir des descripteurs mène à l'erreur `too many open files`.

---

## 5. Vérification

1. Quelle est la différence principale entre un **processus** et un **thread OS** en termes d'espace mémoire ?
2. Pourquoi la distinction entre `stdout` et `stderr` est-elle importante lors de l'écriture d'un programme CLI en Go ?
3. Pourquoi un programme qui effectue 100 000 petites écritures de 10 octets directement via des appels système est-il beaucoup plus lent qu'un programme qui regroupe ces écritures dans un tampon en mémoire ?
4. Quelle est la différence entre les signaux `SIGTERM` et `SIGKILL` lors de l'arrêt d'un service ?

---

## 6. À retenir

- Le CPU exécute les instructions sur des données situées dans les registres, les caches (L1/L2/L3) et la RAM ; les accès disque et réseau sont plusieurs ordres de grandeur plus lents.
- Le noyau de l'OS isole chaque **processus** dans son propre espace mémoire virtuel et contrôle l'accès au matériel via des **appels système (*syscalls*)**.
- Un programme interagit avec son OS via les flux standard (`stdin`, `stdout`, `stderr`), les **codes de sortie** (`0` = succès), les **variables d'environnement** et les **signaux** (`SIGINT`, `SIGTERM`).
- Les **goroutines** Go sont multiplexées en espace utilisateur sur un ensemble réduit de threads OS, ce qui rend la concurrence beaucoup moins coûteuse qu'un thread par tâche.

---

### Références fiables

- Documentation des packages `os` (`pkg.go.dev/os`) et `runtime` (`pkg.go.dev/runtime`)
- *Operating Systems: Three Easy Pieces* — Remzi H. Arpaci-Dusseau & Andrea C. Arpaci-Dusseau (ouvrage de référence librement consultable)
- *The Linux Programming Interface* — Michael Kerrisk (Chapitres 1 à 6 pour les bases POSIX)
