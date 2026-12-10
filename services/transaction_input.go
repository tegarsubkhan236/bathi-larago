package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"strings"

	"go.laravel.com/date"

	"app/repositories"
)

func documentNumber(ctx context.Context, prefix string) string {
	var suffix [8]byte
	rand.Read(suffix[:])
	return prefix + "-" + date.Now(ctx).Format("20060102") + "-" + hex.EncodeToString(suffix[:])
}

func documentItems(raw string, fallback repositories.DocumentItem, qty *regexp.Regexp, prices bool) ([]repositories.DocumentItem, bool) {
	return parseDocumentItems(raw, fallback, qty, prices, false)
}

func parseDocumentItems(raw string, fallback repositories.DocumentItem, qty *regexp.Regexp, prices, allowZero bool) ([]repositories.DocumentItem, bool) {
	items := []repositories.DocumentItem{fallback}
	if raw != "" && (len(raw) > 30000 || json.Unmarshal([]byte(raw), &items) != nil) {
		return nil, false
	}
	if len(items) == 0 || len(items) > 100 {
		return nil, false
	}
	seen := map[int64]bool{}
	for _, item := range items {
		if item.Item <= 0 || seen[item.Item] || !qty.MatchString(item.Quantity) || (!allowZero && strings.Trim(item.Quantity, "0.") == "") ||
			(prices && !cashAmount.MatchString(item.Cost)) {
			return nil, false
		}
		seen[item.Item] = true
	}
	return items, true
}
