package web

import (
	"Projet_DataDex/internal/api"
	"strings"
)

////////////////////////////////////////////////////
//////////////////// FONCTIONS /////////////////////
////////////////////////////////////////////////////

// filtrerCategorieExercices garde les exercices de la catégorie choisie. 0 veut dire "aucun filtre" //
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

// filtrerMaterielExercices garde les exercices qui utilisent le matériel choisi. 0 veut dire "aucun filtre" //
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

// filtrerMuscleExercices garde les exercices qui utilisent le muscle principal choisi. 0 veut dire "aucun filtre" //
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

// contientMot vérifie si le nom contient le mot //
func contientMot(nom string, mot string) bool {
	return strings.Contains(strings.ToLower(nom), mot)
}

// trouverMotNomMuscle indique si le mot apparaît dans le nom d'un des muscles //
func trouverMotNomMuscle(listeMuscle []api.Muscle, mot string) bool {
	for i := 0; i < len(listeMuscle); i++ {
		if contientMot(listeMuscle[i].DisplayName, mot) {
			return true
		}
	}
	return false
}

// trouverMotNomMateriel indique si le mot apparaît dans le nom d'un de ses matériels //
func trouverMotNomMateriel(listeMateriel []api.Equipment, mot string) bool {
	for i := 0; i < len(listeMateriel); i++ {
		if contientMot(listeMateriel[i].Name, mot) {
			return true
		}
	}
	return false
}

// rechercheMot indique si le mot apparaît dans le nom, les muscles principaux, secondaires ou le matériel //
func rechercheMot(exercice api.Exercise, mot string) bool {
	return contientMot(exercice.Name, mot) || trouverMotNomMuscle(exercice.Muscles, mot) || trouverMotNomMuscle(exercice.MusclesSecondary, mot) || trouverMotNomMateriel(exercice.Equipments, mot)
}

// rechercheExercice garde les exercices qui contiennent tous les mots du texte. Un texte vide signifie tous les exercices //
func rechercheExercice(listeExercice []api.Exercise, texte string) []api.Exercise {
	var nouvelleListe []api.Exercise
	listeMots := strings.Fields(strings.ToLower(texte))
	if len(listeMots) == 0 {
		return listeExercice
	}
	for i := 0; i < len(listeExercice); i++ {
		trouve := true
		for j := 0; j < len(listeMots); j++ {
			if !rechercheMot(listeExercice[i], listeMots[j]) {
				trouve = false
				break
			}
		}
		if trouve {
			nouvelleListe = append(nouvelleListe, listeExercice[i])
		}
	}
	return nouvelleListe
}

// trouverExercicesSimilaires renvoie un nombre d'exercices qui ont le même premier muscle principal (nombre limité par maximum) //
func trouverExercicesSimilaires(exercice api.Exercise, liste []api.Exercise, maximum int) []api.Exercise {
	var nouvelleListe []api.Exercise
	if len(exercice.Muscles) == 0 {
		return nouvelleListe
	}
	listeComplete := filtrerMuscleExercices(liste, exercice.Muscles[0].Id)
	for i := 0; i < len(listeComplete); i++ {
		if exercice.Id != listeComplete[i].Id {
			nouvelleListe = append(nouvelleListe, listeComplete[i])
		}
		if len(nouvelleListe) == maximum {
			break
		}
	}
	return nouvelleListe
}
