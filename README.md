# AutoWorld — projet DataDex : fetch & show

Catalogue de voitures (marque, modèle, pays, première année) en **Go + HTML + CSS + JSON**.
Les données viennent de **Wikidata** (requête SPARQL, sans clé). Les favoris sont sauvegardés dans `favoris.json`.

## Lancer le site

```
go run .
```

Le site est disponible tout de suite sur http://localhost:8080. Les voitures se chargent en arrière-plan
(en général quelques secondes : une seule requête suffit) : une bannière s'affiche sur le site
pendant le chargement et la page se rafraîchit toute seule. Il faut une connexion internet.
Pour changer de port : variable d'environnement `PORT`.

## Fonctionnalités obligatoires (tout est codé à la main en Go)

| Code | Fonctionnalité | Où |
|---|---|---|
| FT1 | Recherche sur marque, modèle, année et pays (page Recherche) | `recherche.go` |
| FT2 | Filtres cumulables sur 3 propriétés : marque, pays, année (min/max) | `filtres.go` |
| FT3 | Pagination, avec choix de 10 / 20 / 30 / 50 résultats par page | `pagination.go` |
| FT4 | Favoris (ajout, suppression), persistants dans un seul fichier JSON commun à tous | `favoris.go`, `favoris.json` |

L'API sert uniquement à récupérer les données brutes : aucun paramètre de recherche, filtre ou pagination de l'API n'est utilisé.

## Images

Les images viennent de **Wikimedia Commons** : la même requête SPARQL récupère la propriété « image » (P18) de chaque modèle.
Le navigateur charge directement `https://commons.wikimedia.org/wiki/Special:FilePath/<fichier>?width=500` (miniature de 500 px (largeur standard de Wikimedia)),
seulement quand la carte est visible (`loading="lazy"`). Sans image pour un modèle, une icône 🚗 s'affiche. Le serveur Go ne télécharge aucune image.

## Pages

| URL | Page | Template |
|---|---|---|
| `/` | Accueil | `accueil.html` |
| `/catalogue` | Collection (filtres + pagination) | `catalogue.html` |
| `/voiture/<id>` | Détail d'une ressource | `voiture.html` |
| `/recherche` | Résultats de recherche | `recherche.html` |
| `/comparer` | Bonus : comparaison de deux modèles | `comparer.html` |
| `/aleatoire` | Bonus : redirige vers un modèle tiré au hasard (accepte les filtres du catalogue) | — |
| `/favoris` | Liste des favoris | `favoris.html` |
| `/apropos` | À propos / documentation | `apropos.html` |

Toutes les pages ont un header avec menu et un footer (définis dans `templates/layout.html`).

## Arborescence et répartition

| Fichier | Rôle | Qui |
|---|---|---|
| `main.go` | Démarrage, routes, affichage des templates | Ensemble |
| `api.go` | Requête SPARQL vers Wikidata | Personne 1 |
| `voitures.go` | Type `Voiture`, stockage, pages catalogue et détail | Personne 1 |
| `recherche.go` | Recherche texte et page recherche | Personne 1 |
| `filtres.go` | Filtres marque / pays / années | Personne 1 |
| `aleatoire.go` | Bonus : route /aleatoire | Personne 2 |
| `comparer.go` | Bonus : route /comparer | Personne 2 |
| `pagination.go` | Découpage en pages, choix du nombre par page | Personne 2 |
| `favoris.go` | Ajout / retrait de favoris, lecture/écriture JSON | Personne 2 |
| `favoris.json` | Sauvegarde des favoris | Personne 2 |
| `go.mod` | Module Go | Ensemble |
| `templates/catalogue.html`, `voiture.html`, `recherche.html` | Pages catalogue, détail, recherche | Personne 1 |
| `templates/accueil.html`, `favoris.html`, `apropos.html`, `comparer.html` | Autres pages | Personne 2 |
| `templates/layout.html` | Header, footer, carte, pagination communs | Personne 2 |
| `static/style.css` | Apparence | Personne 2 |

## Travailler à deux avec Git

- Une branche par fonctionnalité : `git checkout -b feature/filtres`, puis une Pull Request vers `main`.
- Chacun reste dans ses fichiers (voir le tableau) pour éviter les conflits.
- Avant de commencer : `git pull`.

## Réglages utiles

- Marques chargées : `marquesCatalogue` dans `api.go`.
- Pour une marque sans résultat : vérifier son **nom anglais** dans Wikidata, puis corriger `marquesCatalogue` dans `api.go`.
- Avant de lancer : mettre votre e-mail ou le lien du dépôt dans `agentWikidata` (`api.go`), Wikimedia le demande.
- Choix « par page » : `optionsParPage` dans `pagination.go`.
