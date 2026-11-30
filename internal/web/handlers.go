package web

import (
	"net/http"
	"strconv"
)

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
	if valeurCategorie != "" {
		id, err := strconv.Atoi(valeurCategorie)
		if err != nil {
			http.Error(w, "Veuillez entrer un nombre", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerCategorieExercices(listeExercice, id)
	}
	if valeurMateriel != "" {
		id, err := strconv.Atoi(valeurMateriel)
		if err != nil {
			http.Error(w, "Veuillez entrer un nombre", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerMaterielExercices(listeExercice, id)
	}
	if valeurMuscle != "" {
		id, err := strconv.Atoi(valeurMuscle)
		if err != nil {
			http.Error(w, "Veuillez entrer un nombre", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerMuscleExercices(listeExercice, id)
	}
	listeExercice = rechercheExercice(listeExercice, valeurRecherche)
	afficherPage(w, "exercices.html", listeExercice)
}
