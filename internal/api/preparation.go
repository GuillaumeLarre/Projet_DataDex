package api

import (
	"slices"
	"strings"
)

// Nom à utiliser pour un muscle dont le résultat de l'API ne convient pas //
var correspondanceIdMuscleEtNom = map[int]string{
	14: "External abdominal oblique",
}

// Nom à utiliser pour un matériel dont le résultat de l'API ne convient pas //
var correspondanceIdMaterielEtNom = map[int]string{
	7: "Bodyweight",
}

// Id pour trouver les résultats en anglais //
const langueAnglaise = 2

////////////////////////////////////////////////////
//////////////////// FONCTIONS /////////////////////
////////////////////////////////////////////////////

// GarderExercicesAvecNomEnAnglais garde seulement les exercices traduits en anglais //
func GarderExercicesAvecNomEnAnglais(listeExercices []Exercise) []Exercise {
	var nouvelleListe []Exercise
	for i := 0; i < len(listeExercices); i++ {
		for j := 0; j < len(listeExercices[i].Translations); j++ {
			if listeExercices[i].Translations[j].Language == langueAnglaise {
				listeExercices[i].Name = listeExercices[i].Translations[j].Name
				listeExercices[i].Description = normaliserContenuDescription(listeExercices[i].Translations[j].Description)
				nouvelleListe = append(nouvelleListe, listeExercices[i])
				break
			}
		}
	}
	return nouvelleListe
}

// definirNomAffichageMateriel remplace le nom du matériel s'il a une correspondance //
func definirNomAffichageMateriel(equipement *Equipment) {
	nom, ok := correspondanceIdMaterielEtNom[equipement.Id]
	if ok {
		equipement.Name = nom
	}
}

// DefinirNomAffichageListeMateriel applique definirNomAffichageMateriel à toute la liste //
func DefinirNomAffichageListeMateriel(listeEquipement []Equipment) {
	for i := 0; i < len(listeEquipement); i++ {
		definirNomAffichageMateriel(&listeEquipement[i])
	}
}

// definirNomAffichageMuscle choisit le nom affiché : le nom en anglais, sinon la correspondance, sinon le nom latin //
func definirNomAffichageMuscle(muscle *Muscle) {
	if muscle.NameEn == "" {
		nom, ok := correspondanceIdMuscleEtNom[muscle.Id]
		if !ok {
			muscle.DisplayName = muscle.Name
		} else {
			muscle.DisplayName = nom
		}
	} else {
		muscle.DisplayName = muscle.NameEn
	}
}

// DefinirNomsAffichageMuscle applique definirNomAffichageMuscle à toute la liste //
func DefinirNomsAffichageMuscle(listeMuscle []Muscle) {
	for i := 0; i < len(listeMuscle); i++ {
		definirNomAffichageMuscle(&listeMuscle[i])
	}
}

// ConstruireMapIdEtExerciceComplet associe chaque id à son exercice //
// Permet de retrouver un exercice sans parcourir toute la liste //
func ConstruireMapIdEtExerciceComplet(listeExercice []Exercise) map[int]Exercise {
	reference := make(map[int]Exercise, len(listeExercice))
	for i := 0; i < len(listeExercice); i++ {
		reference[listeExercice[i].Id] = listeExercice[i]
	}
	return reference
}

// TrierFiltreMuscles trie les muscles par ordre alphabétique //
func TrierFiltreMuscles(listeMuscle []Muscle) {
	slices.SortFunc(listeMuscle, func(a, b Muscle) int {
		return strings.Compare(a.DisplayName, b.DisplayName)
	})
}

// TrierFiltreMateriel trie le matériel par ordre alphabétique //
func TrierFiltreMateriel(listeEquipement []Equipment) {
	slices.SortFunc(listeEquipement, func(a, b Equipment) int {
		return strings.Compare(a.Name, b.Name)
	})
}
