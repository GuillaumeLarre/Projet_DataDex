package web

import (
	"net/http"
)

func AfficherListeExercices(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	afficherPage(w, "exercices.html", EnsembleExercices)
}
