package rental

const CHILDRENS = 2
const NEW_RELEASE = 1
const REGULAR = 0

type Movie struct {
	title     string
	priceCode int
}

func NewMovie(title string, priceCode int) (m *Movie) {
	m = &Movie{}
	m.title = title
	m.priceCode = priceCode
	return
}
func (m *Movie) PriceCode() int {
	return m.priceCode
}
func (m *Movie) Title() string {
	return m.title
}
func (m *Movie) SetPriceCode(arg int) {
	m.priceCode = arg
}
