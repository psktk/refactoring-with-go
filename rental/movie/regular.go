package movie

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
