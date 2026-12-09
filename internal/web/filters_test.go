package web

import (
	"Projet_DataDex/internal/api"
	"testing"
)

// creerListeSimilaire permet de fournir les données pour TestTrouverExercicesSimilaires //
func creerListeSimilaire() []api.Exercise {
	var liste []api.Exercise
	for i := 1; i <= 5; i++ {
		liste = append(liste, api.Exercise{Id: i, Muscles: []api.Muscle{{Id: 10}}})
	}
	liste = append(liste, api.Exercise{Id: 6, Muscles: []api.Muscle{{Id: 20}}})
	liste = append(liste, api.Exercise{Id: 7})
	return liste
}

// creerListeRecherche permet de fournir les données pour TestRechercheExercice //
func creerListeRecherche() []api.Exercise {
	e1 := api.Exercise{
		Id:         1,
		Name:       "Biceps Curl",
		Muscles:    []api.Muscle{{DisplayName: "Biceps"}},
		Equipments: []api.Equipment{{Name: "Dumbbell"}},
	}
	e2 := api.Exercise{
		Id:               2,
		Name:             "Barbell Squat",
		Muscles:          []api.Muscle{{DisplayName: "Quads"}},
		MusclesSecondary: []api.Muscle{{DisplayName: "Glutes"}},
		Equipments:       []api.Equipment{{Name: "Barbell"}},
	}
	e3 := api.Exercise{
		Id:         3,
		Name:       "Plank",
		Muscles:    []api.Muscle{{DisplayName: "Abs"}},
		Equipments: []api.Equipment{{Name: "Bodyweight"}},
	}
	liste := []api.Exercise{e1, e2, e3}
	return liste
}

// TestRechercheExercice vérifie rechercheExercice //
func TestRechercheExercice(t *testing.T) {
	cas := []struct {
		nomCas    string
		recherche string
		attendu   int
	}{
		{"recherche vide", "", 3},
		{"dans le nom", "squat", 1},
		{"majuscules", "SQUAT", 1},
		{"muscle principal", "biceps", 1},
		{"muscle secondaire", "glutes", 1},
		{"matériel", "dumbbell", 1},
		{"deux mots trouvés", "curl dumbbell", 1},
		{"deux mots un absent", "curl squat", 0},
		{"aucun résultat", "zzz", 0},
	}
	for _, c := range cas {
		liste := creerListeRecherche()
		resultat := rechercheExercice(liste, c.recherche)
		if len(resultat) != c.attendu {
			t.Errorf("%s Résultat : %d, Attendu : %d", c.nomCas, len(resultat), c.attendu)
		}
	}
}

// TestTrouverExercicesSimilaires vérifie trouverExercicesSimilaires //
func TestTrouverExercicesSimilaires(t *testing.T) {
	cas := []struct {
		nomCas           string
		positionListe    int
		maximum          int
		longueurAttendue int
	}{
		{"exercice exclu", 0, 10, 4},
		{"maximum respecté", 0, 2, 2},
		{"seul sur son muscle", 5, 3, 0},
		{"sans muscle principal", 6, 3, 0},
	}
	for _, c := range cas {
		liste := creerListeSimilaire()
		resultat := trouverExercicesSimilaires(liste[c.positionListe], liste, c.maximum)
		if len(resultat) != c.longueurAttendue {
			t.Errorf("%s Résultat : %d, Attendu : %d", c.nomCas, len(resultat), c.longueurAttendue)
		}
		for i := 0; i < len(resultat); i++ {
			if liste[c.positionListe].Id == resultat[i].Id {
				t.Errorf("%s, l'exercice affiché fait partie des similaires", c.nomCas)
			}
		}
	}
}
