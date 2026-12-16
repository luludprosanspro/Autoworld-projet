// pagination.go — Personne 2
// FT3 : pagination codée à la main. L'utilisateur choisit le nombre de résultats par page
// (paramètre par_page) ; les liens conservent la recherche et les filtres en cours.
package main

import (
	"html/template"
	"net/url"
	"strconv"
)

const parPageDefaut = 20

var optionsParPage = []int{10, 20, 30, 50}

type LienPage struct {
	Numero   int
	Lien     template.URL
	Courante bool
}

type Pagination struct {
	Courante    int
	Total       int
	ParPage     int
	Options     []int
	NbResultats int
	APrecedente bool
	ASuivante   bool
	Precedente  template.URL
	Suivante    template.URL
	Pages       []LienPage // fenêtre de pages autour de la page courante
}

// lireParPage lit par_page dans l'URL et n'accepte que les valeurs proposées.
func lireParPage(params url.Values) int {
	n, _ := strconv.Atoi(params.Get("par_page"))
	for _, o := range optionsParPage {
		if n == o {
			return n
		}
	}
	return parPageDefaut
}

func lienPage(params url.Values, n int) template.URL {
	p := url.Values{}
	for k, v := range params {
		p[k] = v
	}
	p.Set("page", strconv.Itoa(n))
	return template.URL("?" + p.Encode())
}

// paginer renvoie les éléments de la page demandée et les infos de navigation.
func paginer(liste []Voiture, page, parPage int, params url.Values) ([]Voiture, Pagination) {
	if parPage < 1 {
		parPage = parPageDefaut
	}
	nb := len(liste)
	total := (nb + parPage - 1) / parPage
	if total < 1 {
		total = 1
	}
	if page < 1 {
		page = 1
	}
	if page > total {
		page = total
	}

	debut := (page - 1) * parPage
	fin := debut + parPage
	if fin > nb {
		fin = nb
	}

	p := Pagination{
		Courante:    page,
		Total:       total,
		ParPage:     parPage,
		Options:     optionsParPage,
		NbResultats: nb,
	}
	if page > 1 {
		p.APrecedente = true
		p.Precedente = lienPage(params, page-1)
	}
	if page < total {
		p.ASuivante = true
		p.Suivante = lienPage(params, page+1)
	}
	for n := page - 2; n <= page+2; n++ {
		if n < 1 || n > total {
			continue
		}
		p.Pages = append(p.Pages, LienPage{Numero: n, Lien: lienPage(params, n), Courante: n == page})
	}

	return liste[debut:fin], p
}
