package play

type Comedy struct {
	name string
}

func NewComedy(name string) Comedy {
	return Comedy{name: name}
}

func (c Comedy) Name() string { return c.name }

func (c Comedy) Amount(audience int) float64 {
	return calcAmountComedy(audience)
}

func (c Comedy) Credits(audience int) float64 {
	return baseCredits(audience) + extraCredits(audience)
}
