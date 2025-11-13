package transporthttp

import (
	"bytes"
	"fmt"
	"status-service/internal/domain/entities"

	"github.com/jung-kurt/gofpdf"
)

func RenderPDF(links []entities.Link) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "", 12)

	pdf.Cell(0, 10, "Internet resources report")
	pdf.Ln(12)

	for i, link := range links {
		line := fmt.Sprintf("%d. %s - %s", i+1, link.Address, link.Status)
		pdf.MultiCell(0, 8, line, "", "L", false)
	}

	buf := bytes.Buffer{}
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
