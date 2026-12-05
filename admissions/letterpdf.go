package admissions

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/go-pdf/fpdf"
	"rsc.io/qr"

	"app/models"
)

const (
	pageLeft   = 22.0
	pageWidth  = 210.0 - 2*pageLeft
	footerTop  = 245.0
	lineHeight = 5.6
)

// LetterPDF writes the letter an applicant was sent as a two-page PDF, the
// English letter and then the French one. Every page carries the letter's
// verification code and a QR code that opens the public verify page.
func LetterPDF(ctx context.Context, w io.Writer, application models.Application, record models.DecisionLetter) error {
	code, err := qr.Encode(VerifyURL(ctx, record.VerificationCode), qr.M)
	if err != nil {
		return err
	}
	site := VerifySite(ctx)

	pdf := fpdf.New("P", "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(pageLeft, 20, pageLeft)
	pdf.SetAutoPageBreak(true, 297-footerTop+6)
	pdf.SetCreationDate(record.SentAt)
	pdf.SetCatalogSort(true)
	pdf.AliasNbPages("")

	// The footer of a page is drawn when the next page starts, so it reads
	// the language of the page it closes rather than the loop's.
	current := "en"
	pdf.SetFooterFunc(func() {
		fr := current == "fr"
		pick := func(en, french string) string {
			if fr {
				return french
			}
			return en
		}
		pdf.SetDrawColor(228, 228, 231)
		pdf.SetLineWidth(0.3)
		pdf.RoundedRect(pageLeft, footerTop, pageWidth, 32, 2, "1234", "D")

		size := 26.0
		module := size / float64(code.Size)
		left, top := pageLeft+pageWidth-size-3, footerTop+3
		pdf.SetFillColor(24, 24, 27)
		for y := range code.Size {
			for x := range code.Size {
				if code.Black(x, y) {
					pdf.Rect(left+float64(x)*module, top+float64(y)*module, module, module, "F")
				}
			}
		}

		pdf.SetTextColor(24, 24, 27)
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetXY(pageLeft+5, footerTop+4)
		pdf.CellFormat(120, 5, tr(pick("Verifiable letter", "Lettre vérifiable")), "", 2, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8.5)
		pdf.SetTextColor(82, 82, 91)
		pdf.MultiCell(120, 4.2, tr(pick(
			"Banks, embassies and scholarship bodies can confirm this letter is genuine at "+site+" with this code, or by scanning the QR code.",
			"Les banques, ambassades et organismes de bourses peuvent vérifier l'authenticité de cette lettre sur "+site+" avec ce code, ou en scannant le code QR.",
		)), "", "L", false)
		pdf.SetX(pageLeft + 5)
		pdf.SetFont("Courier", "B", 12)
		pdf.SetTextColor(24, 24, 27)
		pdf.CellFormat(120, 7, record.VerificationCode, "", 0, "L", false, 0, "")

		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(113, 113, 122)
		pdf.SetXY(pageLeft, footerTop+36)
		pdf.CellFormat(pageWidth, 4, tr(fmt.Sprintf(pick("Page %d of {nb} · English", "Page %d sur {nb} · Français"), pdf.PageNo())), "", 0, "C", false, 0, "")
	})

	for _, locale := range []string{"en", "fr"} {
		letter, err := sentLetter(ctx, application, record, locale)
		if err != nil {
			return err
		}
		if locale == "en" {
			content := letter.Content()
			pdf.SetTitle(content.Title, true)
			pdf.SetCreator(letter.Institution, true)
		}
		pdf.AddPage()
		current = locale
		writeLetter(pdf, tr, letter)
	}

	return pdf.Output(w)
}

func writeLetter(pdf *fpdf.Fpdf, tr func(string) string, letter Letter) {
	content := letter.Content()

	pdf.SetFillColor(52, 81, 209)
	pdf.RoundedRect(pageLeft, 20, 12, 12, 2, "1234", "F")
	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetXY(pageLeft, 20)
	pdf.CellFormat(12, 12, initials(letter.Institution), "", 0, "CM", false, 0, "")

	pdf.SetTextColor(24, 24, 27)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetXY(pageLeft+15, 20.5)
	pdf.CellFormat(100, 6, tr(letter.Institution), "", 2, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(82, 82, 91)
	pdf.CellFormat(100, 5, tr(letter.Faculty), "", 0, "L", false, 0, "")

	pdf.SetXY(pageLeft, 20.5)
	pdf.SetFont("Courier", "", 9)
	pdf.CellFormat(pageWidth, 6, "REF "+letter.Reference, "", 2, "R", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	pdf.CellFormat(pageWidth, 5, tr(content.Date), "", 0, "R", false, 0, "")

	pdf.SetDrawColor(52, 81, 209)
	pdf.SetLineWidth(0.5)
	pdf.Line(pageLeft, 37, pageLeft+pageWidth, 37)

	pdf.SetXY(pageLeft, 46)
	pdf.SetTextColor(24, 24, 27)
	pdf.SetFont("Helvetica", "B", 14)
	pdf.MultiCell(0, 7, tr(content.Title), "", "L", false)
	pdf.Ln(4)

	pdf.SetFont("Helvetica", "", 10.5)
	pdf.MultiCell(0, lineHeight, tr(joined(content.Greeting)), "", "L", false)
	pdf.Ln(3)
	for _, paragraph := range content.Paragraphs {
		pdf.MultiCell(0, lineHeight, tr(joined(paragraph)), "", "L", false)
		pdf.Ln(3)
	}

	pdf.Ln(6)
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.MultiCell(0, lineHeight, tr(content.Signer), "", "L", false)
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(82, 82, 91)
	pdf.MultiCell(0, 4.6, tr(content.SignerRole), "", "L", false)
}

func joined(segments []Segment) string {
	var b strings.Builder
	for _, segment := range segments {
		b.WriteString(segment.Text)
	}

	return b.String()
}

func initials(name string) string {
	var out []rune
	for _, word := range strings.Fields(name) {
		out = append(out, []rune(strings.ToUpper(word))[0])
		if len(out) == 2 {
			break
		}
	}

	return string(out)
}
