package httpapi

import (
	"crypto/sha256"
	"net/mail"
	"strings"

	"roomy/lab3/internal/domain"
)

func Identify(header, email string) (domain.Author, error) {
	if header != "" {
		scheme, token, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" || strings.ContainsAny(token, " \r\n\t") {
			return domain.Author{}, domain.ErrAuth
		}
		if email != "" {
			return domain.Author{}, domain.ErrInput
		}
		digest := sha256.Sum256([]byte(token))
		return domain.Author{Session: digest[:]}, nil
	}
	email = strings.TrimSpace(email)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return domain.Author{}, domain.ErrInput
	}
	return domain.Author{Email: email}, nil
}
