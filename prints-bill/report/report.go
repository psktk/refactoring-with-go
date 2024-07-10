package report

import "fmt"

type R struct {
	Customer      string
	Plays         []Play
	TotalAmount   float64
	VolumeCredits float64
}

type Play struct {
	Name  string
	Seats int
	Cost  float64
}

func (p Play) Print() string {
	return fmt.Sprintf(`    <tr>
        <td>%s</td>
        <td>%d</td>
        <td>$%.2f</td>
    </tr>`, p.Name, p.Seats, p.Cost) + "\n"
}

func (r R) PrintHeader() string {
	return `    <tr>
        <th>Play</th>
        <th>Seats</th>
        <th>Cost</th>
    </tr>`
}

func (r R) PrintTotalAmount(amount float64) string {
	return fmt.Sprintf(`<p>Amount owed is <em>$%.2f</em></p>`, r.TotalAmount)
}

func (r R) PrintVolumeCredits(credits float64) string {
	return fmt.Sprintf(`<p>you earned <em>%.0f</em> credits</p>`, r.VolumeCredits)
}

func (r R) HTML() string {
	result := fmt.Sprintf(`<h1>Statement for %s</h1>`, r.Customer) + "\n"
	result += `<table>` + "\n" + r.PrintHeader() + "\n"

	for _, play := range r.Plays {
		result += play.Print()
	}

	result += `</table>` + "\n" + r.PrintTotalAmount(r.TotalAmount) + "\n" +
		r.PrintVolumeCredits(r.VolumeCredits)

	return result
}
