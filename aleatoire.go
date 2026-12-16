// aleatoire.go — bonus
// Route /aleatoire : redirige vers une voiture tirée au hasard.
// Les filtres du catalogue fonctionnent aussi : /aleatoire?marque=BMW tire une BMW au hasard.
package main

import (
	"math/rand"
	"net/http"
)

func handlerAleatoire(w http.ResponseWriter, r *http.Request) {
	liste := appliquerFiltres(courant().Voitures, lireFiltres(r.URL.Query()))
	if len(liste) == 0 {
		http.Redirect(w, r, "/catalogue", http.StatusSeeOther)
		return
	}

	v := liste[rand.Intn(len(liste))]
	w.Header().Set("Cache-Control", "no-store") // un nouveau tirage à chaque clic
	http.Redirect(w, r, "/voiture/"+v.ID, http.StatusSeeOther)
}
