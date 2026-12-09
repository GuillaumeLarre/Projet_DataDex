package web

import (
	"Projet_DataDex/internal/api"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const erreurIdentifiant = "L'identifiant de l'exercice doit être un nombre entier"
const erreurExercice = "Cet exercice n'existe pas"
const nombreExercicesSimilaires = 3

type PageExercices struct {
	ListeExercice            []api.Exercise
	ListeMateriel            []api.Equipment
	ListeMuscle              []api.Muscle
	ListeCategorie           []api.Category
	Recherche                string
	ValeurCategorie          int
	ValeurMuscle             int
	ValeurMateriel           int
	ValeurParPage            int
	ValeurNumPage            int
	ValeurNbTotalPages       int
	ValeursAutoriseesParPage []int
	NumeroPagePrecedente     int
	NumeroPageSuivante       int
	ListeFavoris             map[int]bool
	UrlActuelle              string
	NombreResultats          int
}

type PageDetail struct {
	Exercice            api.Exercise
	UrlActuelle         string
	ListeFavoris        map[int]bool
	ExercicesSimilaires []api.Exercise
}

type PageFavoris struct {
	ListeExercice []api.Exercise
}

type PageAccueil struct {
	NombreExercices  int
	NombreCategories int
	NombreMuscles    int
	NombreMateriel   int
}

func verifierRedirectionValable(chemin string) bool {
	_, err := url.Parse(chemin)
	if err != nil {
		return false
	}
	if !strings.HasPrefix(chemin, "/") || strings.HasPrefix(chemin, "//") || strings.HasPrefix(chemin, `/\`) {
		return false
	}
	return true
}

func AfficherListeExercices(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	var listeExercice = EnsembleExercices
	valeurCategorie := r.URL.Query().Get("categorie")
	valeurMateriel := r.URL.Query().Get("materiel")
	valeurMuscle := r.URL.Query().Get("muscle")
	valeurRecherche := r.URL.Query().Get("q")
	valeurPage := r.URL.Query().Get("page")
	valeurParPage := r.URL.Query().Get("parPage")
	var idCategorie int
	if valeurCategorie != "" {
		var err error
		idCategorie, err = strconv.Atoi(valeurCategorie)
		if err != nil {
			afficherErreur(w, "Le filtre catégorie doit être un identifiant numérique", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerCategorieExercices(listeExercice, idCategorie)
	}
	var idMateriel int
	if valeurMateriel != "" {
		var err error
		idMateriel, err = strconv.Atoi(valeurMateriel)
		if err != nil {
			afficherErreur(w, "Le filtre matériel doit être un identifiant numérique", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerMaterielExercices(listeExercice, idMateriel)
	}
	var idMuscle int
	if valeurMuscle != "" {
		var err error
		idMuscle, err = strconv.Atoi(valeurMuscle)
		if err != nil {
			afficherErreur(w, "Le filtre muscle doit être un identifiant numérique", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerMuscleExercices(listeExercice, idMuscle)
	}
	listeExercice = rechercheExercice(listeExercice, valeurRecherche)
	parPage := validerParPage(valeurParPage)
	nombreResultats := len(listeExercice)
	nbTotalPages := calculerNombrePages(nombreResultats, parPage)
	numPage := validerPage(valeurPage, nbTotalPages)
	listeExercice = decouperPage(listeExercice, numPage, parPage)
	listeFavoris := construireCopieListeFavoris()
	urlActuelle := r.URL.RequestURI()
	donnees := PageExercices{
		ListeExercice:            listeExercice,
		ListeMateriel:            EnsembleEquipements,
		ListeMuscle:              EnsembleMuscles,
		ListeCategorie:           EnsembleCategories,
		Recherche:                valeurRecherche,
		ValeurCategorie:          idCategorie,
		ValeurMuscle:             idMuscle,
		ValeurMateriel:           idMateriel,
		ValeurParPage:            parPage,
		ValeurNumPage:            numPage,
		ValeurNbTotalPages:       nbTotalPages,
		ValeursAutoriseesParPage: valeursAutoriseesParPage,
		NumeroPagePrecedente:     numPage - 1,
		NumeroPageSuivante:       numPage + 1,
		ListeFavoris:             listeFavoris,
		UrlActuelle:              urlActuelle,
		NombreResultats:          nombreResultats,
	}
	afficherPage(w, "exercices.html", donnees)
}

func AjouterFavoris(w http.ResponseWriter, r *http.Request) {
	idTexte := r.FormValue("id")
	redirection := r.FormValue("retour")
	id, err := strconv.Atoi(idTexte)
	if err != nil {
		afficherErreur(w, erreurIdentifiant, http.StatusBadRequest)
		return
	}
	_, existe := EnsembleIdExercice[id]
	if !existe {
		afficherErreur(w, erreurExercice, http.StatusNotFound)
		return
	}
	err = ajoutEtEnregistrementFavoris(id)
	if err != nil {
		log.Println("Problème enregistrement du favoris :", err)
		afficherErreur(w, "Un problème avec notre serveur est survenu", http.StatusInternalServerError)
		return
	}
	if verifierRedirectionValable(redirection) {
		http.Redirect(w, r, redirection, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/favoris", http.StatusSeeOther)
}

func SupprimerFavoris(w http.ResponseWriter, r *http.Request) {
	idTexte := r.PathValue("id")
	id, err := strconv.Atoi(idTexte)
	if err != nil {
		afficherErreur(w, erreurIdentifiant, http.StatusBadRequest)
		return
	}
	redirection := r.FormValue("retour")
	err = supprimerEnregistrementFavoris(id)
	if err != nil {
		if errors.Is(err, errFavoriInexistant) {
			afficherErreur(w, "Cet exercice n'est pas dans les favoris", http.StatusNotFound)
			return
		}
		log.Println("Problème de suppression du favoris :", err)
		afficherErreur(w, "Un problème avec notre serveur est survenu", http.StatusInternalServerError)
		return
	}
	if verifierRedirectionValable(redirection) {
		http.Redirect(w, r, redirection, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/favoris", http.StatusSeeOther)
}

func AfficherFavoris(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	listeExercices := construireListeFavoris()
	donnees := PageFavoris{
		ListeExercice: listeExercices,
	}
	afficherPage(w, "favoris.html", donnees)
}

func AfficherPageDetail(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	idTexte := r.PathValue("id")
	url := r.URL.RequestURI()
	id, err := strconv.Atoi(idTexte)
	if err != nil {
		afficherErreur(w, erreurIdentifiant, http.StatusBadRequest)
		return
	}
	exercice, existe := EnsembleIdExercice[id]
	if !existe {
		afficherErreur(w, erreurExercice, http.StatusNotFound)
		return
	}
	listeExercicesSimilaires := trouverExercicesSimilaires(exercice, EnsembleExercices, nombreExercicesSimilaires)
	listeFavoris := construireCopieListeFavoris()
	donnees := PageDetail{
		Exercice:            exercice,
		UrlActuelle:         url,
		ListeFavoris:        listeFavoris,
		ExercicesSimilaires: listeExercicesSimilaires,
	}
	afficherPage(w, "detail.html", donnees)
}

func AfficherPageAccueil(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	donnees := PageAccueil{
		NombreExercices:  len(EnsembleExercices),
		NombreCategories: len(EnsembleCategories),
		NombreMuscles:    len(EnsembleMuscles),
		NombreMateriel:   len(EnsembleEquipements),
	}
	afficherPage(w, "accueil.html", donnees)
}

func AfficherPageApropos(w http.ResponseWriter, r *http.Request) {
	afficherPage(w, "apropos.html", nil)
}

func AfficherPageIntrouvable(w http.ResponseWriter, r *http.Request) {
	afficherErreur(w, "Page introuvable", http.StatusNotFound)
}
