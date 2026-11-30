/*
Package pdf lays out billing's invoice documents as one-page A4 PDFs with
the go-pdf/fpdf library. It draws only what billing wrote, in the PDF's
built-in Helvetica.
*/
package pdf

import (
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"

	"github.com/dimmihq/dimmi/app/billing"
)

/*
Renderer renders invoice documents as PDFs.
*/
type Renderer struct{}

var _ billing.DocumentRenderer = Renderer{}

/*
Render lays the document out as a PDF.
*/
func (Renderer) Render(doc billing.InvoiceDocument) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, 18)
	pdf.AddPage()

	page := page{pdf: pdf, text: pdf.UnicodeTranslatorFromDescriptor("")}
	page.header(doc)
	page.parties(doc)
	page.table(doc)
	page.footer(doc)

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, fmt.Errorf("render invoice pdf: %w", err)
	}

	return out.Bytes(), nil
}

/*
page is a PDF being drawn, with the translator its fonts need.
*/
type page struct {
	pdf  *fpdf.Fpdf
	text func(string) string
}

/*
cell is one box of text: its size, its text, the border drawn under it,
whether the next box starts on a new line, its alignment and whether it
is shaded.
*/
type cell struct {
	width, height float64
	text, border  string
	newLine       bool
	align         string
	fill          bool
}

func (p page) draw(c cell) {
	ln := 0
	if c.newLine {
		ln = 1
	}

	p.pdf.CellFormat(c.width, c.height, p.text(c.text), c.border, ln, c.align, c.fill, 0, "")
}

func (p page) header(doc billing.InvoiceDocument) {
	name := ""
	if len(doc.Issuer) > 0 {
		name = doc.Issuer[0]
	}

	p.pdf.SetFont("Helvetica", "B", 20)
	p.draw(cell{width: 100, height: 10, text: name, align: "L"})
	p.pdf.SetFont("Helvetica", "", 11)
	p.draw(cell{width: 0, height: 10, text: doc.Title, newLine: true, align: "R"})

	p.pdf.SetFont("Helvetica", "", 9)
	p.pdf.SetTextColor(90, 90, 90)

	for _, line := range doc.Issuer[min(1, len(doc.Issuer)):] {
		p.draw(cell{width: 0, height: 4.5, text: line, newLine: true, align: "L"})
	}

	p.pdf.Ln(8)
}

func (p page) parties(doc billing.InvoiceDocument) {
	p.pdf.SetTextColor(0, 0, 0)
	p.pdf.SetFont("Helvetica", "B", 10)
	p.draw(cell{width: 95, height: 5, text: "Billed to", align: "L"})
	p.draw(cell{width: 0, height: 5, text: "Details", newLine: true, align: "L"})

	p.pdf.SetFont("Helvetica", "", 9)

	for i := range max(len(doc.BilledTo), len(doc.Details)) {
		left, right := "", ""
		if i < len(doc.BilledTo) {
			left = doc.BilledTo[i]
		}

		if i < len(doc.Details) {
			right = doc.Details[i]
		}

		p.draw(cell{width: 95, height: 4.5, text: left, align: "L"})
		p.draw(cell{width: 0, height: 4.5, text: right, newLine: true, align: "L"})
	}

	p.pdf.Ln(8)
}

func (p page) table(doc billing.InvoiceDocument) {
	p.pdf.SetFont("Helvetica", "B", 9)
	p.pdf.SetFillColor(244, 244, 244)
	p.draw(cell{width: 110, height: 7, text: "Description", border: "B", align: "L", fill: true})
	p.draw(cell{width: 35, height: 7, text: "Quantity", border: "B", align: "R", fill: true})
	p.draw(cell{width: 0, height: 7, text: "Amount", border: "B", newLine: true, align: "R", fill: true})

	p.pdf.SetFont("Helvetica", "", 9)

	for _, line := range doc.Lines {
		p.draw(cell{width: 110, height: 7, text: line.Description, border: "B", align: "L"})
		p.draw(cell{width: 35, height: 7, text: line.Quantity, border: "B", align: "R"})
		p.draw(cell{width: 0, height: 7, text: line.Amount, border: "B", newLine: true, align: "R"})
	}

	p.pdf.SetFont("Helvetica", "B", 11)
	p.draw(cell{width: 145, height: 10, text: "Total", align: "R"})
	p.draw(cell{width: 0, height: 10, text: doc.Total, newLine: true, align: "R"})
}

func (p page) footer(doc billing.InvoiceDocument) {
	p.pdf.Ln(6)
	p.pdf.SetFont("Helvetica", "", 8)
	p.pdf.SetTextColor(110, 110, 110)
	p.pdf.MultiCell(0, 4, p.text(doc.Footnote), "", "L", false)
}
