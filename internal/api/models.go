package api

////////////////////////////////////////////////
//////////////// LES STRUCTURES ////////////////
////////////////////////////////////////////////

// ApiData représente une page de réponse de l'API //
type ApiData[T any] struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []T    `json:"results"`
}

// Exercise représente un exercice //
// Les champs marqués json:"-" ne viennent pas de l'API //
type Exercise struct {
	Id               int           `json:"id"`
	Name             string        `json:"-"`
	Category         Category      `json:"category"`
	Muscles          []Muscle      `json:"muscles"`
	MusclesSecondary []Muscle      `json:"muscles_secondary"`
	Equipments       []Equipment   `json:"equipment"`
	Translations     []Translation `json:"translations"`
	Description      []string      `json:"-"`
}

// Category représente une catégorie //
type Category struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

// Muscle représente un muscle //
type Muscle struct {
	Id          int    `json:"id"`
	DisplayName string `json:"-"`
	Name        string `json:"name"`
	NameEn      string `json:"name_en"`
}

// Equipment représente un équipement //
type Equipment struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

// Translation contient le nom et la description d'un exercice dans une langue //
type Translation struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Language    int    `json:"language"`
}
