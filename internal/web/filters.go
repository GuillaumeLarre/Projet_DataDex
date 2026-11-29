package web

import (
	"Projet_DataDex/internal/api"
)

func filtrerCategorieExercices(listeExercice []api.Exercise, idCategorie int) []api.Exercise {
	if idCategorie == 0 {
		return listeExercice
	}
	var nouvelleListe []api.Exercise
	for i := 0; i < len(listeExercice); i++ {
		if listeExercice[i].Category.Id == idCategorie {
			nouvelleListe = append(nouvelleListe, listeExercice[i])
		}
	}
	return nouvelleListe
}
