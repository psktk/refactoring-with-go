package rental

type BillItem struct {
	MovieTitle string
	Amount     float64
}

type Bill struct {
	CustomerName string
	Items        []BillItem
	TotalAmount  float64
}
