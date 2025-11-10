package helpers

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var re = regexp.MustCompile(`[^\d,]`)

func NormalizeBRLCurrency(input string) string {
	clean := re.ReplaceAllString(input, "")
	clean = strings.ReplaceAll(clean, ",", ".")
	return clean
}

func NowDateFrom(date time.Time) (string, error) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err == nil {
		return date.In(loc).Format("02-01-2006-15-04"), nil
	} else {
		return "", fmt.Errorf("erro carregando timezone: %v", err)
	}
}
