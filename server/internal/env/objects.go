package env

// Object : une entité passive. Elle ne perçoit rien et n'agit pas, mais les
// agents peuvent la percevoir (par ex. un navire voit la limite de vitesse
// d'une zone). Ici : Route, Port et *RegulatedZone (dans zones.go).
type Object interface {
	ID() string
	Kind() string
}

// Port : un bout de route.
type Port struct {
	Name string
	Pos  Vec2
}

func (p Port) ID() string   { return p.Name }
func (p Port) Kind() string { return "port" }
