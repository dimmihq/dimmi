package billing

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/dimmihq/dimmi/app/models"
)

/*
Issuer is who issues the invoices: printed at the top of each.
*/
type Issuer struct {
	Name    string
	Address string
	TaxID   string
}

/*
DocumentRenderer turns an invoice document into a file, such as a PDF.
Billing writes what the invoice says; the renderer only lays it out, so
the format can change without touching billing.
*/
type DocumentRenderer interface {
	// Render lays the document out as a file.
	Render(doc InvoiceDocument) ([]byte, error)
}

/*
InvoiceDocument is everything an invoice file says, already written for
a reader: who issues it, who it is to, its details, its lines, the
total and a closing note. Amounts carry the currency's code, which any
font can draw.
*/
type InvoiceDocument struct {
	Title    string
	Issuer   []string
	BilledTo []string
	Details  []string
	Lines    []DocumentLine
	Total    string
	Footnote string
}

/*
DocumentLine is one line of an invoice document.
*/
type DocumentLine struct {
	Description string
	Quantity    string
	Amount      string
}

/*
invoiceDetails is who the invoice is to, as it was when it was issued.
*/
type invoiceDetails struct {
	LegalName    string  `json:"legal_name"`
	Address      string  `json:"address"`
	Country      string  `json:"country"`
	TaxID        string  `json:"tax_id"`
	BillingEmail *string `json:"billing_email"`
}

/*
Document writes the invoice out for a reader.
*/
func Document(issuer Issuer, workspaceName string, invoice Invoice) InvoiceDocument {
	var to invoiceDetails
	_ = json.Unmarshal(invoice.Invoice.Details, &to)

	inv := invoice.Invoice
	doc := InvoiceDocument{
		Title:    "Invoice " + inv.Number,
		Issuer:   []string{issuer.Name},
		BilledTo: billedTo(to, workspaceName),
		Details: []string{
			"Period: " + inv.PeriodStart.Time.Format("January 2006"),
			"Issued: " + inv.CreatedAt.Format("2 January 2006"),
			"Status: " + statusWord(inv.Status),
			"Currency: " + inv.Currency,
		},
		Total:    amountText(inv.TotalMinor, inv.Currency),
		Footnote: footnote(inv.Status),
	}

	doc.Issuer = append(doc.Issuer, lines(issuer.Address)...)
	if issuer.TaxID != "" {
		doc.Issuer = append(doc.Issuer, "Tax ID "+issuer.TaxID)
	}

	if inv.PaidAt != nil {
		doc.Details = append(doc.Details, "Paid: "+inv.PaidAt.Format("2 January 2006"))
	}

	for _, line := range invoice.Lines {
		description := line.Description
		if line.Rate != "" && line.Rate != "free" && line.Rate != "included" {
			description += " (" + line.Rate + ")"
		}

		quantity := ""
		if line.Quantity > 0 {
			quantity = thousands(line.Quantity)
		}

		doc.Lines = append(doc.Lines, DocumentLine{
			Description: plain(description), Quantity: quantity, Amount: lineAmount(line, inv.Currency),
		})
	}

	return doc
}

func billedTo(to invoiceDetails, workspaceName string) []string {
	name := to.LegalName
	if name == "" {
		name = workspaceName
	}

	out := []string{name}
	out = append(out, lines(to.Address)...)

	if to.Country != "" {
		out = append(out, to.Country)
	}

	if to.TaxID != "" {
		out = append(out, "Tax ID "+to.TaxID)
	}

	if to.BillingEmail != nil && *to.BillingEmail != "" {
		out = append(out, *to.BillingEmail)
	}

	return out
}

func statusWord(status string) string {
	switch status {
	case InvoicePaid:
		return "Paid"
	case InvoiceCarried:
		return "Carried to next month"
	case InvoicePastDue:
		return "Past due"
	default:
		return "Due"
	}
}

func footnote(status string) string {
	if status == InvoiceCarried {
		return "This month came to less than the monthly minimum, so it was not charged. " +
			"It is added to next month's invoice."
	}

	return "Charged to the card on file. Prices exclude any taxes you may owe where you are."
}

func lineAmount(line models.BillingInvoiceLine, currency string) string {
	if line.Rate == "free" || line.Rate == "included" {
		return "free"
	}

	if line.AmountMinor < 0 {
		return "-" + amountText(-line.AmountMinor, currency)
	}

	return amountText(line.AmountMinor, currency)
}

/*
amountText writes an amount in minor units with the currency's code, such
as USD 36.60 or NGN 24,400.00.
*/
func amountText(minor int64, currency string) string {
	fraction := strconv.FormatInt(minor%100, 10)
	if len(fraction) == 1 {
		fraction = "0" + fraction
	}

	return currency + " " + thousands(minor/100) + "." + fraction
}

/*
plain swaps signs a plain font may not draw for the currency's code.
*/
func plain(s string) string {
	return strings.NewReplacer("₦", "NGN ", "−", "-").Replace(s)
}

func lines(text string) []string {
	var out []string

	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}

	return out
}
