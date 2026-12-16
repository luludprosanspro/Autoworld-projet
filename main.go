// AutoWorld — catalogue de voitures (Go + HTML + CSS + JSON).
// Fichier commun : point d'entrée, routes et affichage des templates.
package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"os"
)

// Base contient les données communes à toutes les pages.
// Chaque page l'embarque dans sa propre structure de données.
type Base struct {
	Titre      string
	NbFavoris  int
	Chargement bool // vrai tant que les données de l'API ne sont pas toutes chargées
}

func nouvelleBase(titre string) Base {
	return Base{Titre: titre, NbFavoris: nombreFavoris(), Chargement: !chargementTermine.Load()}
}

var pages = map[string]*template.Template{}

// chargerTemplates parse chaque page avec le gabarit commun layout.html.
func chargerTemplates() {
	funcs := template.FuncMap{"estFavori": estFavori}
	for _, nom := range []string{"accueil", "catalogue", "voiture", "recherche", "comparer", "favoris", "apropos"} {
		pages[nom] = template.Must(
			template.New(nom + ".html").Funcs(funcs).ParseFiles(
				"templates/layout.html",
				"templates/"+nom+".html",
			),
		)
	}
}

// rendre exécute le template dans un buffer avant d'écrire la réponse,
// pour ne jamais envoyer une page à moitié affichée en cas d'erreur.
func rendre(w http.ResponseWriter, nom string, data interface{}, statut int) {
	var buf bytes.Buffer
	if err := pages[nom].ExecuteTemplate(&buf, nom+".html", data); err != nil {
		log.Println("template", nom, ":", err)
		http.Error(w, "erreur d'affichage de la page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statut)
	buf.WriteTo(w)
}

func handlerAccueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	c := courant()
	data := struct {
		Base
		NbVoitures int
		Marques    []string
	}{
		Base:       nouvelleBase("Accueil"),
		NbVoitures: len(c.Voitures),
		Marques:    c.Marques,
	}
	rendre(w, "accueil", data, http.StatusOK)
}

func handlerAPropos(w http.ResponseWriter, r *http.Request) {
	rendre(w, "apropos", struct{ Base }{nouvelleBase("À propos")}, http.StatusOK)
}

func main() {
	chargerTemplates()
	chargerFavoris()

	// Le site démarre tout de suite ; les voitures arrivent quand l'API a répondu.
	go func() {
		log.Println("Chargement des voitures depuis Wikidata...")
		initialiserVoitures(chargerDepuisAPI())
		c := courant()
		log.Printf("%d voitures chargées, %d marques", len(c.Voitures), len(c.Marques))
		if len(c.Voitures) == 0 {
			log.Println("ATTENTION : aucune voiture chargée. Vérifie ta connexion internet.")
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", handlerAccueil)
	mux.HandleFunc("/catalogue", handlerCatalogue)
	mux.HandleFunc("/voiture/", handlerVoiture)
	mux.HandleFunc("/recherche", handlerRecherche)
	mux.HandleFunc("/comparer", handlerComparer)
	mux.HandleFunc("/aleatoire", handlerAleatoire)
	mux.HandleFunc("/favoris", handlerFavoris)
	mux.HandleFunc("/favoris/toggle", handlerToggleFavori)
	mux.HandleFunc("/apropos", handlerAPropos)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Site disponible sur http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
