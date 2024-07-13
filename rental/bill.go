package rental

type BillItem struct {
	MovieTitle string
	Amount     float64
	Points     int
}

type Bill struct {
	CustomerName string
	Items        []BillItem
	TotalAmount  float64
	TotalPoints  int
}
