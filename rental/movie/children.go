package movie

type Children struct {
	title string
}

func NewChildren(title string) Children {
	return Children{title: title}
}

func (c Children) Title() string { return c.title }

func (c Children) Amount(daysRented int) float64 {
	return calcAmountChildren(daysRented)
}

func (c Children) RenterPoints(daysRented int) int { return 1 }
