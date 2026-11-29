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

func filtrerMaterielExercices(listeExercice []api.Exercise, idEquipement int) []api.Exercise {
	if idEquipement == 0 {
		return listeExercice
	}
	var nouvelleListe []api.Exercise
	for i := 0; i < len(listeExercice); i++ {
		for j := 0; j < len(listeExercice[i].Equipments); j++ {
			if listeExercice[i].Equipments[j].Id == idEquipement {
				nouvelleListe = append(nouvelleListe, listeExercice[i])
				break
			}
		}
	}
	return nouvelleListe
}

func filtrerMuscleExercices(listeExercice []api.Exercise, idMuscle int) []api.Exercise {
	if idMuscle == 0 {
		return listeExercice
	}
	var nouvelleListe []api.Exercise
	for i := 0; i < len(listeExercice); i++ {
		for j := 0; j < len(listeExercice[i].Muscles); j++ {
			if listeExercice[i].Muscles[j].Id == idMuscle {
				nouvelleListe = append(nouvelleListe, listeExercice[i])
				break
			}
		}
	}
	return nouvelleListe
}
