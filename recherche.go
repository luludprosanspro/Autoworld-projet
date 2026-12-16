// recherche.go — Personne 1
// FT1 : recherche texte codée à la main.
// Tous les mots saisis doivent apparaître dans l'une des propriétés de la voiture
// (marque, modèle, première année ou pays) : « honda civic » ou « bmw 2022 » fonctionnent.
package main

import (
	"net/http"
	"strconv"
	"strings"
)

func rechercher(liste []Voiture, terme string) []Voiture {
	mots := strings.Fields(strings.ToLower(terme))
	if len(mots) == 0 {
		return liste
	}

	var trouvees []Voiture
	for _, v := range liste {
		texte := strings.ToLower(v.Marque + " " + v.Modele + " " + strconv.Itoa(v.Annee) + " " + v.Pays)
		toutPresent := true
		for _, m := range mots {
			if !strings.Contains(texte, m) {
				toutPresent = false
				break
			}
		}
		if toutPresent {
			trouvees = append(trouvees, v)
		}
	}
	return trouvees
}

// ---------- Page recherche ----------

func handlerRecherche(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	terme := strings.TrimSpace(params.Get("q"))

	var resultats []Voiture
	if terme != "" {
		resultats = rechercher(courant().Voitures, terme)
	}

	page, _ := strconv.Atoi(params.Get("page"))
	params.Del("page")
	visibles, pagination := paginer(resultats, page, lireParPage(params), params)

	data := struct {
		Base
		Q          string
		Cherche    bool // vrai si l'utilisateur a saisi quelque chose
		Voitures   []Voiture
		Pagination Pagination
	}{
		Base:       nouvelleBase("Recherche"),
		Q:          terme,
		Cherche:    terme != "",
		Voitures:   visibles,
		Pagination: pagination,
	}
	rendre(w, "recherche", data, http.StatusOK)
}
