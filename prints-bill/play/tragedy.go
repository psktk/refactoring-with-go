package play

type Tragedy struct {
	name string
}

func NewTragedy(name string) Tragedy {
	return Tragedy{name: name}
}

func (t Tragedy) Name() string { return t.name }

func (t Tragedy) Amount(audience int) float64 {
	return calcAmountTragedy(audience)
}

func (t Tragedy) Credits(audience int) float64 {
	return baseCredits(audience)
}
