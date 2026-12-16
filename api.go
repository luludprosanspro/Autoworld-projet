// api.go — Personne 1
// Récupération des modèles de voitures depuis Wikidata (requête SPARQL).
//
// Une seule requête suffit : elle renvoie, pour chaque modèle de voiture des marques choisies,
// son nom, sa marque, le pays de la marque, sa date de création (= première année de
// commercialisation) et, quand elle est connue, sa date de fin.
// Recherche, filtres et pagination restent codés à la main (recherche.go, filtres.go, pagination.go).
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	wikidataParDefaut = "https://query.wikidata.org/sparql"
	anneeMini         = 1900 // on ignore les dates plus anciennes (erreurs de saisie, voitures hippomobiles...)

	// Wikimedia demande un User-Agent qui permet de contacter les auteurs du programme.
	// Remplacez la partie après « contact : » par votre adresse e-mail ou le lien de votre dépôt GitHub.
	agentWikidata = "AutoWorld/1.0 (projet scolaire DataDex; contact : votre-email-ou-depot-github)"
)

// Marques du catalogue. Ce sont les NOMS ANGLAIS des marques dans Wikidata : si une marque
// ne donne aucun résultat (le terminal affiche « 0 lignes »), vérifiez son nom sur wikidata.org.
var marquesCatalogue = []string{
	"Alfa Romeo", "Audi", "BMW", "Citroën", "Dacia", "Ferrari", "Fiat", "Ford",
	"Honda", "Hyundai", "Kia", "Lamborghini", "Mazda", "Mercedes-Benz", "Nissan",
	"Opel", "Peugeot", "Porsche", "Renault", "Tesla", "Toyota", "Volkswagen",
}

// errRefus : le service a refusé la requête (HTTP 403 ou 429). Inutile d'insister.
var errRefus = errors.New("accès refusé par Wikidata")

var motifQID = regexp.MustCompile(`^Q[0-9]+$`)

// baseAPI permet de changer l'adresse du service avec la variable WIKIDATA_URL (utile pour les tests).
func baseAPI() string {
	if v := os.Getenv("WIKIDATA_URL"); v != "" {
		return v
	}
	return wikidataParDefaut
}

type valeur struct {
	Value string `json:"value"`
}

const prefixeCommons = "https://commons.wikimedia.org/wiki/Special:FilePath/"

type ligneSPARQL struct {
	Image       valeur `json:"image"`
	ModeleLabel valeur `json:"modeleLabel"`
	NomMarque   valeur `json:"nomMarque"`
	PaysLabel   valeur `json:"paysLabel"`
	Debut       valeur `json:"debut"`
	Fin         valeur `json:"fin"`
}

type reponseSPARQL struct {
	Results struct {
		Bindings []ligneSPARQL `json:"bindings"`
	} `json:"results"`
}

// construireRequete écrit la requête SPARQL.
// Q3231690 = « modèle d'automobile », P176 = fabricant, P571 = date de création,
// P576 = date de fin, P17 = pays, P18 = image (fichier Wikimedia Commons).
func construireRequete() string {
	noms := make([]string, 0, len(marquesCatalogue))
	for _, m := range marquesCatalogue {
		noms = append(noms, `"`+m+`"@en`)
	}
	return `SELECT ?modele ?modeleLabel ?nomMarque ?pays ?paysLabel ?debut ?fin ?image WHERE {
  VALUES ?nomMarque { ` + strings.Join(noms, " ") + ` }
  ?marque rdfs:label ?nomMarque .
  ?modele wdt:P31 wd:Q3231690 ;
          wdt:P176 ?marque ;
          wdt:P571 ?debut .
  OPTIONAL { ?modele wdt:P576 ?fin . }
  OPTIONAL { ?marque wdt:P17 ?pays . }
  OPTIONAL { ?modele wdt:P18 ?image . }
  SERVICE wikibase:label { bd:serviceParam wikibase:language "fr,en". }
}`
}

func unEssai(client *http.Client, requete string) ([]ligneSPARQL, error) {
	form := url.Values{}
	form.Set("query", requete)

	req, err := http.NewRequest(http.MethodPost, baseAPI(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/sparql-results+json")
	req.Header.Set("User-Agent", agentWikidata)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("%w (HTTP %d)", errRefus, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("statut HTTP %d", resp.StatusCode)
	}

	var rep reponseSPARQL
	if err := json.NewDecoder(resp.Body).Decode(&rep); err != nil {
		return nil, err
	}
	return rep.Results.Bindings, nil
}

// anneeDepuis extrait l'année d'une date Wikidata (ex : « 1948-01-01T00:00:00Z » -> 1948).
func anneeDepuis(date string) int {
	if len(date) < 4 {
		return 0
	}
	n, err := strconv.Atoi(date[:4])
	if err != nil {
		return 0
	}
	return n
}

// nettoyerNom retire la marque au début du nom (« BMW M4 » -> « M4 ») et ignore les noms
// vides ou réduits à un identifiant Wikidata (« Q12345 », quand le modèle n'a pas de nom).
func nettoyerNom(label, marque string) string {
	nom := strings.TrimSpace(label)
	if nom == "" || motifQID.MatchString(nom) {
		return ""
	}
	if len(nom) > len(marque) && strings.EqualFold(nom[:len(marque)], marque) && nom[len(marque)] == ' ' {
		nom = strings.TrimSpace(nom[len(marque):])
	}
	return nom
}

// imageCommons vérifie et normalise l'adresse d'une image Wikimedia Commons (https obligatoire).
// Toute autre adresse est ignorée.
func imageCommons(brut string) string {
	brut = strings.TrimSpace(brut)
	if strings.HasPrefix(brut, "http://") {
		brut = "https://" + brut[len("http://"):]
	}
	if !strings.HasPrefix(brut, prefixeCommons) {
		return ""
	}
	return brut
}

// chargerDepuisAPI interroge Wikidata et renvoie les voitures (une entrée par ligne de résultat ;
// les doublons sont fusionnés ensuite par initialiserVoitures).
func chargerDepuisAPI() []Voiture {
	client := &http.Client{Timeout: 90 * time.Second}
	requete := construireRequete()

	var lignes []ligneSPARQL
	var err error
	for essai := 0; essai < 3; essai++ {
		lignes, err = unEssai(client, requete)
		if err == nil || errors.Is(err, errRefus) {
			break
		}
		log.Println("Wikidata :", err)
		time.Sleep(time.Duration(essai+1) * 3 * time.Second)
	}
	if err != nil {
		log.Println("Wikidata :", err)
		if errors.Is(err, errRefus) {
			log.Println("Wikidata a refusé la requête : vérifie la constante agentWikidata dans api.go, ou réessaie dans quelques minutes.")
		}
		return nil
	}
	log.Printf("Wikidata : %d lignes reçues", len(lignes))

	maxAnnee := time.Now().Year() + 1
	compte := map[string]int{}
	voitures := make([]Voiture, 0, len(lignes))
	for _, l := range lignes {
		marque := l.NomMarque.Value
		debut := anneeDepuis(l.Debut.Value)
		if marque == "" || debut < anneeMini || debut > maxAnnee {
			continue
		}
		nom := nettoyerNom(l.ModeleLabel.Value, marque)
		if nom == "" {
			continue
		}
		pays := l.PaysLabel.Value
		if motifQID.MatchString(pays) {
			pays = ""
		}
		fin := anneeDepuis(l.Fin.Value)
		if fin < debut {
			fin = 0 // pas de date de fin connue (ou date incohérente)
		}
		voitures = append(voitures, construireVoiture(marque, nom, pays, imageCommons(l.Image.Value), debut, fin))
		compte[marque]++
	}

	for _, m := range marquesCatalogue {
		log.Printf("  %s : %d lignes", m, compte[m])
	}
	return voitures
}
