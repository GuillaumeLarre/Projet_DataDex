# FIT — DataDex de musculation
 
FIT est un site web qui présente les exercices de musculation de l'API publique [wger](https://wger.de/api/v2/). Il permet de parcourir les exercices, de les rechercher, de les filtrer et de garder ses exercices favoris.
 
Projet de groupe réalisé en Go, HTML et CSS, avec la bibliothèque standard de Go uniquement.
 
**Équipe :** Amaury, Guillaume
 
---
 
## Fonctionnalités
 
| Code | Fonctionnalité | Description |
|---|---|---|
| FT1 | Recherche | Recherche textuelle sur le nom de l'exercice, ses muscles principaux et secondaires, et son matériel. Plusieurs mots peuvent être saisis : chaque mot doit être trouvé. |
| FT2 | Filtres | Trois filtres cumulables : catégorie, muscle principal et matériel. Ils se combinent avec la recherche. Les critères actifs s'affichent sous forme d'étiquettes, chacune retirable d'un clic, sans effacer les autres. |
| FT3 | Pagination | 10, 20, 30 ou 50 exercices par page, au choix de l'utilisateur (20 par défaut). |
| FT4 | Favoris | Ajout et retrait d'exercices en favoris. La liste est enregistrée dans un fichier `favoris.json`, commun à tous les visiteurs, et conservée au redémarrage du serveur. |
| FTX | Exercices similaires (bonus) | Sur la page détail, trois exercices qui travaillent le même muscle principal, pour continuer à parcourir la collection. |
| FTX | Tests unitaires (bonus) | Des tests écrits avec le package `testing` de la bibliothèque standard, lancés avec `go test ./...`. Ils couvrent la pagination, la recherche, les exercices similaires et la validation des redirections. |
 
Toute la recherche, le filtrage et la pagination sont faits **côté serveur, en Go**. Le site n'utilise pas de JavaScript pour manipuler les données.
 
---
 
## Lancer le projet
 
**Prérequis :** Go 1.22 ou plus récent, et une connexion internet (les données sont chargées depuis l'API wger au démarrage).
 
```bash
git clone https://github.com/GuillaumeLarre/Projet_DataDex.git
cd Projet_DataDex
go run .
```
 
Le serveur affiche le nombre de données chargées, puis le site est disponible sur **http://localhost:8080**.
 
Le chargement complet des exercices prend quelques secondes au démarrage : le site répond ensuite instantanément, puisque toutes les données sont gardées en mémoire.
 
---
 
## Pages et routes
 
| Méthode | Route | Page ou action |
|---|---|---|
| GET | `/` | Accueil, avec le nombre d'exercices, de catégories, de muscles et de matériel |
| GET | `/exercices` | Collection : liste des exercices avec recherche, filtres et pagination |
| GET | `/exercices/{id}` | Détail d'un exercice : catégorie, description par étapes, muscles et matériel |
| GET | `/favoris` | Liste des exercices favoris |
| POST | `/favoris` | Ajoute un exercice aux favoris |
| POST | `/favoris/{id}/supprimer` | Retire un exercice des favoris |
| GET | `/apropos` | À propos du projet et FAQ (retour d'expérience) |
| GET | `/static/…` | Fichiers statiques (CSS), logo et icône d'onglet |
| GET | toute autre adresse | Page d'erreur 404 |
 
Chaque page partage le même header et le même footer, définis dans `layout/layout.html`.
 
### Paramètres de `GET /exercices`
 
Tous les paramètres sont facultatifs et se combinent entre eux.
 
| Paramètre | Type | Rôle | Valeur par défaut |
|---|---|---|---|
| `q` | texte | Recherche textuelle | aucune recherche |
| `categorie` | identifiant | Filtre par catégorie | `0` (toutes) |
| `muscle` | identifiant | Filtre par muscle principal | `0` (tous) |
| `materiel` | identifiant | Filtre par matériel | `0` (tout) |
| `parPage` | nombre | Exercices par page : `10`, `20`, `30` ou `50` | `20` |
| `page` | nombre | Numéro de la page | `1` |
 
Exemple : `/exercices?q=Squat&categorie=9&muscle=10&materiel=3&parPage=30`
 
Comportement en cas de valeur invalide :
- un filtre qui n'est pas un nombre renvoie une erreur **400** ;
- un nombre par page non autorisé est remplacé par **20** ;
- un numéro de page hors limites renvoie à la **page 1**.
 
### Paramètres des routes de favoris
 
| Route | Paramètre | Origine | Rôle |
|---|---|---|---|
| `POST /favoris` | `id` | formulaire | Identifiant de l'exercice à ajouter |
| `POST /favoris` | `retour` | formulaire | Page vers laquelle revenir après l'ajout |
| `POST /favoris/{id}/supprimer` | `id` | chemin | Identifiant de l'exercice à retirer |
| `POST /favoris/{id}/supprimer` | `retour` | formulaire | Page vers laquelle revenir après le retrait |
 
Après l'action, le serveur redirige (code **303**, modèle Post/Redirect/Get) vers la page d'origine, ou vers `/favoris` si l'adresse de retour n'est pas valide. Seules les adresses internes au site sont acceptées.
 
---
 
## Endpoints de l'API wger utilisés
 
| Endpoint | Données récupérées |
|---|---|
| `https://wger.de/api/v2/exerciseinfo/` | Les exercices complets : traductions, catégorie, muscles, matériel |
| `https://wger.de/api/v2/exercisecategory/` | Les catégories (filtre) |
| `https://wger.de/api/v2/muscle/` | Les muscles (filtre) |
| `https://wger.de/api/v2/equipment/` | Le matériel (filtre) |
 
L'API renvoie ses résultats par pages. Le serveur suit le champ `next` de chaque réponse jusqu'à avoir récupéré toutes les données. Seuls les exercices disposant d'une traduction anglaise sont conservés.
 
---
 
## Choix techniques
 
- **Cache au démarrage** : toutes les données sont chargées une seule fois, avant le lancement du serveur. Les pages ne font ensuite aucun appel à l'API.
- **Chargement générique** : une seule fonction générique (`ChargerToutesLesDonnees[T]`) charge les quatre types de données.
- **Dégradation gracieuse** : seul l'échec du chargement des exercices rend le site indisponible, avec une page d'erreur. Un échec sur les catégories, les muscles ou le matériel est enregistré dans les logs, et le site continue de fonctionner.
- **Codes d'erreur exacts** : chaque page est d'abord écrite dans un tampon. Elle n'est envoyée qu'une fois complète, ce qui permet de renvoyer le bon code HTTP (400, 404, 500, 502, 504) avec une page d'erreur HTML.
- **Sécurité** : les pages sont générées avec `html/template`, qui échappe automatiquement le contenu. Les descriptions de l'API, au format HTML, sont nettoyées et découpées en paragraphes.
- **Favoris et accès concurrents** : un verrou (`sync.Mutex`) empêche deux requêtes de modifier la liste des favoris en même temps.
- **Interface sans JavaScript** : les menus de filtres et la FAQ utilisent les balises HTML `<details>` et `<summary>`.
 - **Nouvelles tentatives** : si une page de l'API échoue au démarrage (délai dépassé, coupure réseau, erreur du serveur), elle est redemandée jusqu'à trois fois, à une seconde d'intervalle. Les erreurs définitives (404, 401) ne sont pas réessayées.

---
 
## Arborescence
 
```
Projet_DataDex/
├── main.go                  Chargement des données et déclaration des routes
├── go.mod
├── internal/
│   ├── api/
│   │   ├── client.go        Client HTTP et chargement paginé de l'API
│   │   ├── models.go        Structures des données de l'API
│   │   ├── preparation.go   Noms d'affichage, tri, sélection des exercices
│   │   └── description.go   Nettoyage des descriptions HTML
│   └── web/
│       ├── server.go        Rendu des pages et des erreurs
│       ├── handlers.go      Handlers des routes
│       ├── handlers_test.go
│       ├── filters.go       Recherche et filtres
│       ├── filters_test.go
│       ├── pagination.go    Pagination
│       ├── pagination_test.go
│       └── favoris.go       Gestion et enregistrement des favoris
├── layout/
│   └── layout.html          Header, footer et en-tête communs
├── template/                Une page HTML par route
└── static/
    └── style.css            CSS
    └── logo.png
    └── favicon.png
```
 
Le fichier `favoris.json` est créé automatiquement au premier ajout. Il est exclu du dépôt par le `.gitignore`.
 
---
 
 ## Tests effectués
 
Tests manuels des cas limites, réalisés avec le serveur lancé en local (`go run .`). Les adresses sont à ajouter après `http://localhost:8080`.
 
**Bilan : 34 tests sur 34 conformes.**
 
### Routes et pages d'erreur
 
| N° | Test | Procédure | Résultat attendu | Résultat |
|---|---|---|---|---|
| T01 | Route inexistante | Ouvrir `/nimportequoi` | Page d'erreur **404** | ✅ |
| T02 | Identifiant non numérique | Ouvrir `/exercices/abc` | Page d'erreur **400** | ✅ |
| T03 | Identifiant inexistant | Ouvrir `/exercices/999999` | Page d'erreur **404** | ✅ |
| T04 | Identifiant négatif | Ouvrir `/exercices/-1` | Page d'erreur **404** | ✅ |
 
### Recherche et filtres
 
| N° | Test | Procédure | Résultat attendu | Résultat |
|---|---|---|---|---|
| T05 | Filtre non numérique | Ouvrir `/exercices?categorie=abc` | Page d'erreur **400** | ✅ |
| T06 | Filtre décimal | Ouvrir `/exercices?muscle=1.5` | Page d'erreur **400** | ✅ |
| T07 | Filtre inexistant | Ouvrir `/exercices?categorie=999` | « Aucun exercice ne correspond » | ✅ |
| T08 | Recherche sans résultat | Ouvrir `/exercices?q=zzzzz` | « 0 exercice trouvé » et « Aucun exercice ne correspond » | ✅ |
| T09 | Insensibilité à la casse | Comparer `/exercices?q=SQUAT` et `/exercices?q=squat` | Mêmes résultats | ✅ |
| T10 | Plusieurs mots | Ouvrir `/exercices?q=squat barbell` | Seuls les exercices contenant les deux mots | ✅ |
| T11 | Recherche vide | Ouvrir `/exercices?q=%20%20` | Tous les exercices | ✅ |
| T12 | Filtres cumulés | Choisir une catégorie, un muscle et un matériel, plus une recherche | Seuls les exercices qui respectent tous les critères | ✅ |
| T13 | Injection HTML | Ouvrir `/exercices?q=<script>alert(1)</script>` | Le texte s'affiche tel quel, aucun script ne s'exécute | ✅ |
 
### Pagination
 
| N° | Test | Procédure | Résultat attendu | Résultat |
|---|---|---|---|---|
| T14 | Nombre par page non autorisé | Ouvrir `/exercices?parPage=7` | 20 exercices par page | ✅ |
| T15 | Nombre par page non numérique | Ouvrir `/exercices?parPage=abc` | 20 exercices par page | ✅ |
| T16 | Page 0 | Ouvrir `/exercices?page=0` | Page 1 | ✅ |
| T17 | Page négative | Ouvrir `/exercices?page=-3` | Page 1 | ✅ |
| T18 | Page trop grande | Ouvrir `/exercices?page=9999` | Page 1 | ✅ |
| T19 | Première et dernière page | Aller sur la page 1, puis sur la dernière | « Précédente » désactivé en page 1, « Suivante » désactivé en dernière page | ✅ |
| T20 | Conservation des critères | Filtrer, rechercher, aller en page 2, puis choisir 50 par page | Filtres et recherche conservés, retour à la page 1 | ✅ |
| T21 | Pagination sans résultat | Ouvrir `/exercices?q=zzzzz` | Aucun lien de page actif | ✅ |
 
### Favoris
 
| N° | Test | Procédure | Résultat attendu | Résultat |
|---|---|---|---|---|
| T22 | Retour à la page d'origine | Filtrer, aller en page 2, ajouter un favori | Retour sur la même page, avec les mêmes filtres | ✅ |
| T23 | Pas de doublon | Ajouter un favori, recharger la page et confirmer le renvoi du formulaire | L'exercice n'apparaît qu'une fois dans `/favoris` | ✅ |
| T24 | Retrait | Retirer un favori depuis `/favoris` | Retour sur `/favoris`, l'exercice a disparu | ✅ |
| T25 | Liste vide | Retirer tous les favoris | Message « Aucun favori pour l'instant » | ✅ |
| T26 | Persistance | Ajouter un favori, arrêter puis relancer le serveur | Le favori est toujours présent | ✅ |
| T27 | Fichier absent | Supprimer `favoris.json`, relancer le serveur | Démarrage normal, aucun favori | ✅ |
| T28 | Fichier vide | Vider `favoris.json`, relancer le serveur | Le serveur démarre et le site fonctionne | ✅ |
 
### Requêtes forgées
 
| N° | Test | Commande | Résultat attendu | Résultat |
|---|---|---|---|---|
| T29 | Ajout avec un id non numérique | `curl.exe -i -X POST -d "id=abc" http://localhost:8080/favoris` | Code **400** | ✅ |
| T30 | Ajout avec un id inexistant | `curl.exe -i -X POST -d "id=999999" http://localhost:8080/favoris` | Code **404** | ✅ |
| T31 | Redirection vers un site externe | `curl.exe -i -X POST -d "id=<id valide>&retour=//google.com" http://localhost:8080/favoris` | Code **303** avec `Location: /favoris` | ✅ |
| T32 | Mauvaise méthode | `curl.exe -i http://localhost:8080/favoris/1/supprimer` | Code **404** : aucune route `GET` ne correspond, la route par défaut répond | ✅ |
 
### API hors ligne et données incomplètes
 
| N° | Test | Procédure | Résultat attendu | Résultat |
|---|---|---|---|---|
| T33 | API inaccessible | Couper la connexion internet, lancer le serveur, ouvrir `/` | Le serveur ne plante pas, page d'erreur **502** ou **504** | ✅ |
| T34 | Données manquantes | Ouvrir la page Détail d'exercices sans description ou sans muscles secondaires | Messages « Pas de … disponible », la page s'affiche correctement | ✅ |