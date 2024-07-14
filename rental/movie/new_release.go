package movie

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
