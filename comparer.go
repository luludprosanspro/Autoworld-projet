// comparer.go — bonus
// Route /comparer?a=<id>&b=<id> : compare deux modèles côte à côte.
package main

import (
	"fmt"
	"net/http"
	"strconv"
)

type groupeMarque struct {
	Marque   string
	Voitures []Voiture
}

type ligneComparaison struct {
	Libelle   string
	A         string
	B         string
	Different bool // vrai si les deux valeurs diffèrent (ligne mise en valeur)
}

func ligne(libelle, a, b string) ligneComparaison {
	return ligneComparaison{Libelle: libelle, A: a, B: b, Different: a != b}
}

func finTexte(v Voiture) string {
	if v.AnneeFin == 0 {
		return "non renseignée"
	}
	return strconv.Itoa(v.AnneeFin)
}

func paysTexte(v Voiture) string {
	if v.Pays == "" {
		return "non renseigné"
	}
	return v.Pays
}

func lignesComparaison(a, b Voiture) []ligneComparaison {
	return []ligneComparaison{
		ligne("Marque", a.Marque, b.Marque),
		ligne("Modèle", a.Modele, b.Modele),
		ligne("Première année", strconv.Itoa(a.Annee), strconv.Itoa(b.Annee)),
		ligne("Fin de production", finTexte(a), finTexte(b)),
		ligne("Pays de la marque", paysTexte(a), paysTexte(b)),
	}
}

func resumeComparaison(a, b Voiture) string {
	na := a.Marque + " " + a.Modele
	nb := b.Marque + " " + b.Modele
	switch {
	case a.Annee < b.Annee:
		return fmt.Sprintf("%s est apparu en premier (%d), %d an(s) avant %s (%d).", na, a.Annee, b.Annee-a.Annee, nb, b.Annee)
	case a.Annee > b.Annee:
		return fmt.Sprintf("%s est apparu en premier (%d), %d an(s) avant %s (%d).", nb, b.Annee, a.Annee-b.Annee, na, a.Annee)
	default:
		return fmt.Sprintf("Les deux modèles sont apparus la même année dans Wikidata (%d).", a.Annee)
	}
}

func handlerComparer(w http.ResponseWriter, r *http.Request) {
	c := courant()
	q := r.URL.Query()
	idA, idB := q.Get("a"), q.Get("b")
	va, okA := c.Index[idA]
	vb, okB := c.Index[idB]

	// Les voitures sont déjà triées par marque : on les regroupe pour les listes déroulantes.
	var groupes []groupeMarque
	for _, v := range c.Voitures {
		n := len(groupes)
		if n == 0 || groupes[n-1].Marque != v.Marque {
			groupes = append(groupes, groupeMarque{Marque: v.Marque})
			n++
		}
		groupes[n-1].Voitures = append(groupes[n-1].Voitures, v)
	}

	data := struct {
		Base
		Groupes    []groupeMarque
		A, B       Voiture
		Lignes     []ligneComparaison
		Resume     string
		Message    string
	}{
		Base:       nouvelleBase("Comparer"),
		Groupes:    groupes,
	}
	if okA {
		data.A = va
	}
	if okB {
		data.B = vb
	}

	switch {
	case idA == "" && idB == "":
		// rien choisi : on affiche seulement le formulaire
	case okA && okB && idA == idB:
		data.Message = "Choisis deux modèles différents pour les comparer."
	case okA && okB:
		data.Lignes = lignesComparaison(va, vb)
		data.Resume = resumeComparaison(va, vb)
	case okA || okB:
		data.Message = "Choisis un deuxième modèle pour lancer la comparaison."
	default:
		data.Message = "Modèle introuvable : choisis-en un dans la liste."
	}

	rendre(w, "comparer", data, http.StatusOK)
}
