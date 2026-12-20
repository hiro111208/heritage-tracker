package domain

// Site is a World Heritage property in the catalogue.
type Site struct {
	ID               int64
	UNESCOID         int
	Name             string
	ShortDescription *string
	Description      *string
	Justification    *string
	Category         string
	InscriptionYear  *int
	Transboundary    bool
	Countries        []Country
	Visited          bool
}
