// favoris.go — Personne 2
// Favoris enregistrés dans favoris.json (liste d'ID de voitures).
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
)

const fichierFavoris = "favoris.json"

var (
	muFavoris  sync.RWMutex
	idsFavoris = []string{}
)

func chargerFavoris() {
	muFavoris.Lock()
	defer muFavoris.Unlock()

	data, err := os.ReadFile(fichierFavoris)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Println("favoris.json illisible :", err)
		}
		return
	}
	var ids []string
	if err := json.Unmarshal(data, &ids); err != nil {
		log.Println("favoris.json invalide :", err)
		return
	}
	if ids != nil {
		idsFavoris = ids
	}
}

// sauvegarderFavorisLocked doit être appelée avec muFavoris déjà verrouillé.
func sauvegarderFavorisLocked() error {
	data, err := json.MarshalIndent(idsFavoris, "", "  ")
	if err != nil {
		return err
	}
	tmp := fichierFavoris + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, fichierFavoris)
}

func estFavori(id string) bool {
	muFavoris.RLock()
	defer muFavoris.RUnlock()
	for _, f := range idsFavoris {
		if f == id {
			return true
		}
	}
	return false
}

// basculerFavori ajoute la voiture si elle n'est pas favorite, la retire sinon.
func basculerFavori(id string) error {
	muFavoris.Lock()
	defer muFavoris.Unlock()
	for i, f := range idsFavoris {
		if f == id {
			idsFavoris = append(idsFavoris[:i:i], idsFavoris[i+1:]...)
			return sauvegarderFavorisLocked()
		}
	}
	idsFavoris = append(idsFavoris, id)
	return sauvegarderFavorisLocked()
}

func listeFavoris() []Voiture {
	muFavoris.RLock()
	defer muFavoris.RUnlock()
	index := courant().Index
	liste := []Voiture{}
	for _, id := range idsFavoris {
		if v, ok := index[id]; ok {
			liste = append(liste, v)
		}
	}
	return liste
}

func nombreFavoris() int {
	return len(listeFavoris())
}

// destinationRetour renvoie vers la page d'où vient le clic (même site uniquement).
func destinationRetour(r *http.Request) string {
	if ref := r.Referer(); ref != "" {
		if u, err := url.Parse(ref); err == nil && u.Host == r.Host {
			dest := u.RequestURI()
			if strings.HasPrefix(dest, "/") && !strings.HasPrefix(dest, "//") {
				return dest
			}
		}
	}
	return "/favoris"
}

func handlerToggleFavori(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	id := r.FormValue("id")
	// On accepte une voiture connue, ou un favori existant (pour pouvoir toujours le retirer).
	if _, ok := courant().Index[id]; !ok && !estFavori(id) {
		http.NotFound(w, r)
		return
	}
	if err := basculerFavori(id); err != nil {
		log.Println("enregistrement favoris :", err)
		http.Error(w, "impossible d'enregistrer le favori", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, destinationRetour(r), http.StatusSeeOther)
}

func handlerFavoris(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Base
		Voitures []Voiture
	}{
		Base:     nouvelleBase("Mes favoris"),
		Voitures: listeFavoris(),
	}
	rendre(w, "favoris", data, http.StatusOK)
}
