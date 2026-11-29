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
	valeur := r.URL.Query().Get("categorie")
	if valeur != "" {
		id, err := strconv.Atoi(valeur)
		if err != nil {
			http.Error(w, "Veuillez entrer un nombre", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerCategorieExercices(listeExercice, id)
	}
	afficherPage(w, "exercices.html", listeExercice)
}
