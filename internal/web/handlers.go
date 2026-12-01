package web

import (
	"Projet_DataDex/internal/api"
	"net/http"
	"strconv"
)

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
			http.Error(w, "Veuillez entrer un nombre", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerCategorieExercices(listeExercice, idCategorie)
	}
	var idMateriel int
	if valeurMateriel != "" {
		var err error
		idMateriel, err = strconv.Atoi(valeurMateriel)
		if err != nil {
			http.Error(w, "Veuillez entrer un nombre", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerMaterielExercices(listeExercice, idMateriel)
	}
	var idMuscle int
	if valeurMuscle != "" {
		var err error
		idMuscle, err = strconv.Atoi(valeurMuscle)
		if err != nil {
			http.Error(w, "Veuillez entrer un nombre", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerMuscleExercices(listeExercice, idMuscle)
	}
	listeExercice = rechercheExercice(listeExercice, valeurRecherche)
	parPage := validerParPage(valeurParPage)
	nbTotalPages := calculerNombrePages(len(listeExercice), parPage)
	numPage := validerPage(valeurPage, nbTotalPages)
	listeExercice = decouperPage(listeExercice, numPage, parPage)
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
	}
	afficherPage(w, "exercices.html", donnees)
}
