package admissions

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"rsc.io/qr"

	"app/models"
)

// codeAlphabet leaves out 0, O, 1 and I, which are easy to misread when a
// code is typed from paper.
const codeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// NewVerificationCode is a fresh code for a letter, such as HU-V7K2-9QPD,
// prefixed with the institution's short name.
func NewVerificationCode(institution models.Institution) string {
	prefix := ""
	for _, r := range strings.ToUpper(institution.ShortName) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			prefix += string(r)
		}
	}
	if len(prefix) > 4 {
		prefix = prefix[:4]
	}
	if prefix == "" {
		prefix = "DL"
	}
	random := make([]byte, 8)
	rand.Read(random)
	for i, b := range random {
		random[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}

	return prefix + "-" + string(random[:4]) + "-" + string(random[4:])
}

// VerifyURL is the public page that confirms a letter with its code. It is
// what the letter's QR code points to.
func VerifyURL(ctx context.Context, code string) string {
	return urls.To(ctx, "/verify/"+code)
}

// VerifySite is the verify page's address as the letter prints it, without
// its scheme.
func VerifySite(ctx context.Context) string {
	return strings.TrimPrefix(strings.TrimPrefix(urls.To(ctx, "/verify"), "https://"), "http://")
}

// Verified is what the public verify page tells a bank, embassy or
// scholarship body about a genuine letter. It leaves out the decision's
// reason and anything else private to the applicant.
type Verified struct {
	Code      string            `json:"code"`
	Kind      models.LetterKind `json:"kind"`
	Reference string            `json:"reference"`
	SentAt    time.Time         `json:"sent_at"`
	Applicant string            `json:"applicant"`
	Programme *models.Programme `json:"programme"`
	Faculty   *models.Faculty   `json:"faculty"`
	Year      string            `json:"year"`
	Signer    string            `json:"signer"`
}

// NormalizeCode reads a code however it was typed: in any case, with or
// without its dashes and spaces.
func NormalizeCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(code) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}

	return b.String()
}

// VerifyLetter finds the letter a code was printed on, or nil when no
// letter has it.
func VerifyLetter(ctx context.Context, code string) (*Verified, error) {
	normalized := NormalizeCode(code)
	if len(normalized) < 8 {
		return nil, nil
	}
	record, err := model.Query[models.DecisionLetter]().
		WhereRaw("replace(verification_code, '-', '') = ?", normalized).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	list, err := model.Query[models.AdmissionList]().With("intake.academic_year", "faculty").WhereEq("id", record.AdmissionListID).Sole(ctx)
	if err != nil {
		return nil, err
	}
	application, err := model.Query[models.Application]().With("user", "decision_programme").WhereEq("id", record.ApplicationID).Sole(ctx)
	if err != nil {
		return nil, err
	}
	letter, err := LetterFor(ctx, list, application, "en")
	if err != nil {
		return nil, err
	}

	return &Verified{
		Code: record.VerificationCode, Kind: record.Kind, Reference: record.Reference, SentAt: record.SentAt,
		Applicant: letter.Applicant, Programme: application.DecisionProgramme, Faculty: list.Faculty, Year: letter.Year, Signer: letter.Signer,
	}, nil
}

// QRPath draws text as a QR code: one SVG path in a square of the returned
// size, with a quiet zone of four modules on each side.
func QRPath(text string) (string, int, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", 0, err
	}
	var path strings.Builder
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+4, y+4)
			}
		}
	}

	return path.String(), code.Size + 8, nil
}
