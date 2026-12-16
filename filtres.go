// filtres.go — Personne 1
// FT2 : filtres cumulables sur trois propriétés (marque, pays, année), codés à la main.
// On parcourt la collection et on ne garde que les voitures qui respectent TOUS les filtres actifs.
package main

import (
	"net/url"
	"strconv"
)

type Filtres struct {
	Marque   string
	Pays     string
	AnneeMin int // 0 = pas de limite
	AnneeMax int // 0 = pas de limite
}

func lireFiltres(q url.Values) Filtres {
	min, _ := strconv.Atoi(q.Get("annee_min"))
	max, _ := strconv.Atoi(q.Get("annee_max"))
	if min > 0 && max > 0 && min > max {
		min, max = max, min
	}
	return Filtres{
		Marque:   q.Get("marque"),
		Pays:     q.Get("pays"),
		AnneeMin: min,
		AnneeMax: max,
	}
}

func appliquerFiltres(liste []Voiture, f Filtres) []Voiture {
	if f.Marque == "" && f.Pays == "" && f.AnneeMin == 0 && f.AnneeMax == 0 {
		return liste
	}
	var retenues []Voiture
	for _, v := range liste {
		if f.Marque != "" && v.Marque != f.Marque {
			continue
		}
		if f.Pays != "" && v.Pays != f.Pays {
			continue
		}
		if f.AnneeMin > 0 && v.Annee < f.AnneeMin {
			continue
		}
		if f.AnneeMax > 0 && v.Annee > f.AnneeMax {
			continue
		}
		retenues = append(retenues, v)
	}
	return retenues
}
