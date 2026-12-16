// voitures.go — Personne 1
// Modèle de données (Voiture), stockage en mémoire et pages catalogue / détail.
package main

import (
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
)

// Voiture représente UN modèle du catalogue (ex : BMW M4), quelle que soit la génération.
// Annee est la première année de commercialisation (date de création dans Wikidata).
// AnneeFin est l'année de fin de production, ou 0 si elle n'est pas connue (modèle toujours produit ou date absente).
// L'ID est un « slug » stable (ex : bmw-m4), utilisé dans les URLs et dans favoris.json.
type Voiture struct {
	ID       string
	Marque   string
	Modele   string
	Pays     string // pays de la marque (peut être vide)
	Image    string // adresse d'une image Wikimedia Commons (peut être vide)
	Annee    int
	AnneeFin int
}

// ImageURL renvoie l'adresse d'une version réduite de l'image (500 px de large), ou "" s'il n'y en a pas.
// Commons fabrique la miniature à la demande grâce au paramètre width.
func (v Voiture) ImageURL() string {
	if v.Image == "" {
		return ""
	}
	return v.Image + "?width=500"
}

// Catalogue regroupe toutes les données chargées. Il est remplacé d'un seul bloc
// quand le chargement se termine, donc les pages n'ont jamais de données à moitié chargées.
type Catalogue struct {
	Voitures  []Voiture
	Index     map[string]Voiture
	Marques   []string
	Annees    []int // premières années, de la plus récente à la plus ancienne
	ListePays []string
}

var (
	donnees           atomic.Pointer[Catalogue]
	chargementTermine atomic.Bool
	catalogueVide     = &Catalogue{Index: map[string]Voiture{}}
)

// courant renvoie les données actuelles (un catalogue vide tant que l'API n'a pas répondu).
func courant() *Catalogue {
	if c := donnees.Load(); c != nil {
		return c
	}
	return catalogueVide
}

var motifNonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// construireVoiture crée une entrée brute. Les entrées du même modèle sont fusionnées
// ensuite par initialiserVoitures.
func construireVoiture(marque, modele, pays, image string, debut, fin int) Voiture {
	modele = strings.TrimSpace(modele)
	brut := strings.ToLower(marque + " " + modele)
	id := strings.Trim(motifNonAlnum.ReplaceAllString(brut, "-"), "-")
	return Voiture{ID: id, Marque: marque, Modele: modele, Pays: pays, Image: image, Annee: debut, AnneeFin: fin}
}

// initialiserVoitures fusionne les entrées d'un même modèle (plus petite année de début,
// plus grande année de fin), trie la liste et publie le catalogue.
func initialiserVoitures(liste []Voiture) {
	index := make(map[string]Voiture, len(liste))
	for _, v := range liste {
		existant, ok := index[v.ID]
		if !ok {
			index[v.ID] = v
			continue
		}
		if v.Annee < existant.Annee {
			existant.Annee = v.Annee
		}
		if v.AnneeFin > existant.AnneeFin {
			existant.AnneeFin = v.AnneeFin
		}
		// Pays : on garde le premier par ordre alphabétique pour un résultat toujours identique.
		if existant.Pays == "" || (v.Pays != "" && v.Pays < existant.Pays) {
			existant.Pays = v.Pays
		}
		// Image : même principe, la première par ordre alphabétique.
		if existant.Image == "" || (v.Image != "" && v.Image < existant.Image) {
			existant.Image = v.Image
		}
		index[v.ID] = existant
	}

	unique := make([]Voiture, 0, len(index))
	for _, v := range index {
		unique = append(unique, v)
	}
	sort.Slice(unique, func(i, j int) bool {
		a, b := unique[i], unique[j]
		if a.Marque != b.Marque {
			return a.Marque < b.Marque
		}
		return a.Modele < b.Modele
	})

	setMarques := map[string]bool{}
	setAnnees := map[int]bool{}
	setPays := map[string]bool{}
	for _, v := range unique {
		setMarques[v.Marque] = true
		setAnnees[v.Annee] = true
		if v.Pays != "" {
			setPays[v.Pays] = true
		}
	}

	listeMarques := make([]string, 0, len(setMarques))
	for m := range setMarques {
		listeMarques = append(listeMarques, m)
	}
	sort.Strings(listeMarques)

	listeAnnees := make([]int, 0, len(setAnnees))
	for a := range setAnnees {
		listeAnnees = append(listeAnnees, a)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(listeAnnees)))

	listePays := make([]string, 0, len(setPays))
	for p := range setPays {
		listePays = append(listePays, p)
	}
	sort.Strings(listePays)

	// Le catalogue est publié en une seule fois : les pages ne voient jamais de données à moitié chargées.
	index2 := make(map[string]Voiture, len(unique))
	for _, v := range unique {
		index2[v.ID] = v
	}
	donnees.Store(&Catalogue{
		Voitures:  unique,
		Index:     index2,
		Marques:   listeMarques,
		Annees:    listeAnnees,
		ListePays: listePays,
	})
	chargementTermine.Store(true)
}

// ---------- Page catalogue (collection) : filtres + pagination ----------

type donneesCatalogue struct {
	Base
	Voitures   []Voiture
	Filtres    Filtres
	Marques    []string
	Annees     []int
	ListePays  []string
	Pagination Pagination
}

func handlerCatalogue(w http.ResponseWriter, r *http.Request) {
	c := courant()
	params := r.URL.Query()

	f := lireFiltres(params)
	resultats := appliquerFiltres(c.Voitures, f)

	page, _ := strconv.Atoi(params.Get("page"))
	params.Del("page") // les liens de pagination rajoutent leur propre numéro de page
	visibles, pagination := paginer(resultats, page, lireParPage(params), params)

	data := donneesCatalogue{
		Base:       nouvelleBase("Catalogue"),
		Voitures:   visibles,
		Filtres:    f,
		Marques:    c.Marques,
		Annees:     c.Annees,
		ListePays:  c.ListePays,
		Pagination: pagination,
	}
	rendre(w, "catalogue", data, http.StatusOK)
}

// ---------- Page ressource (détail) ----------

func handlerVoiture(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/voiture/")
	v, ok := courant().Index[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	data := struct {
		Base
		V Voiture
	}{
		Base: nouvelleBase(v.Marque + " " + v.Modele),
		V:    v,
	}
	rendre(w, "voiture", data, http.StatusOK)
}
