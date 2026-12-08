package api

import (
	"slices"
	"strings"
)

var correspondanceIdMuscleEtNom = map[int]string{
	14: "External abdominal oblique",
}

var correspondanceIdMaterielEtNom = map[int]string{
	7: "Bodyweight",
}

const langueAnglaise = 2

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

func definirNomAffichageMateriel(equipement *Equipment) {
	nom, ok := correspondanceIdMaterielEtNom[equipement.Id]
	if ok {
		equipement.Name = nom
	}
}

func DefinirNomAffichageListeMateriel(listeEquipement []Equipment) {
	for i := 0; i < len(listeEquipement); i++ {
		definirNomAffichageMateriel(&listeEquipement[i])
	}
}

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

func DefinirNomsAffichageMuscle(listeMuscle []Muscle) {
	for i := 0; i < len(listeMuscle); i++ {
		definirNomAffichageMuscle(&listeMuscle[i])
	}
}

func ConstruireMapIdEtExerciceComplet(listeExercice []Exercise) map[int]Exercise {
	reference := make(map[int]Exercise, len(listeExercice))
	for i := 0; i < len(listeExercice); i++ {
		reference[listeExercice[i].Id] = listeExercice[i]
	}
	return reference
}

func TrierFiltreMuscles(listeMuscle []Muscle) {
	slices.SortFunc(listeMuscle, func(a, b Muscle) int {
		return strings.Compare(a.DisplayName, b.DisplayName)
	})
}

func TrierFiltreMateriel(listeEquipement []Equipment) {
	slices.SortFunc(listeEquipement, func(a, b Equipment) int {
		return strings.Compare(a.Name, b.Name)
	})
}
