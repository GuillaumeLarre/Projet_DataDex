package web

import (
	"Projet_DataDex/internal/api"
	"testing"
)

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

func TestVerifierRedirectionValable(t *testing.T) {
	cas := []struct {
		nomCas  string
		chemin  string
		attendu bool
	}{
		{"page interne", "/favoris", true},
		{"page avec paramètres", "/exercices?q=curl&page=2", true},
		{"adresse vide", "", false},
		{"sans barre au début", "favoris", false},
		{"autre site, double barre", "//google.com", false},
		{"autre site barre inversée", `/\google.com`, false},
		{"autre site, adresse complète", "https://google.com", false},
		{"tabulation cachée", "/\t/google.com", false},
	}
	for _, c := range cas {
		resultat := verifierRedirectionValable(c.chemin)
		if resultat != c.attendu {
			t.Errorf("%s Adresse testée : %q, Résultat : %t, Attendu : %t", c.nomCas, c.chemin, resultat, c.attendu)
		}
	}
}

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
