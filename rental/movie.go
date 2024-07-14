package rental

type Movie interface {
	Title() string
	Amount(daysRented int) float64
	RenterPoints(daysRented int) int
}

type Regular struct {
	title string
}

func NewRegular(title string) Regular {
	return Regular{title: title}
}

func (r Regular) Title() string { return r.title }

func (r Regular) Amount(daysRented int) float64 {
	return calcAmountRegular(daysRented)
}

func (r Regular) RenterPoints(daysRented int) int { return 1 }

type NewRelease struct {
	title string
}

func NewNewRelease(title string) NewRelease {
	return NewRelease{title: title}
}

func (n NewRelease) Title() string { return n.title }

func (n NewRelease) Amount(daysRented int) float64 {
	return calcAmountNewRelease(daysRented)
}

func (n NewRelease) RenterPoints(daysRented int) (points int) {
	points++
	if daysRented > 1 {
		points++
	}
	return
}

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

func calcAmountRegular(daysRented int) float64 {
	amount := 2.0
	if daysRented > 2 {
		amount += float64(daysRented-2) * 1.5
	}
	return amount
}

func calcAmountNewRelease(daysRented int) float64 {
	return float64(daysRented) * 3.0
}

func calcAmountChildren(daysRented int) float64 {
	amount := 1.5
	if daysRented > 3 {
		amount += float64(daysRented-3) * 1.5
	}
	return amount
}
