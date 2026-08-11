package importing

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	pricePattern = regexp.MustCompile(`^[¥￥]\s*([0-9]+(?:\.[0-9]{1,2})?)\s*/\s*人$`)
	nonPhone     = regexp.MustCompile(`[\s()\-]+`)
	phoneDigits  = regexp.MustCompile(`^\+?[0-9]+$`)
	e164Phone    = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
	punctuation  = regexp.MustCompile(`[\s\p{P}]+`)
)

func normalizeRecord(raw RawEvidence, timezone *time.Location) (Candidate, []QualityCode) {
	if timezone == nil {
		timezone = time.UTC
	}
	candidate := Candidate{
		Name:               cleanDisplayName(raw.Name),
		NormalizedName:     normalizedKey(raw.Name),
		Address:            cleanText(raw.Address),
		NormalizedAddress:  normalizedKey(raw.Address),
		PoiCategory:        ProposedPoiCategory,
		ExploreCategory:    ProposedExploreCategory,
		ExploreSubcategory: ProposedExploreSubcategory,
	}
	quality := make([]QualityCode, 0, 4)
	if phone, ok := normalizePhone(raw.Phone); ok {
		candidate.Phone = &phone
	} else if strings.TrimSpace(raw.Phone) != "" {
		quality = append(quality, QualityInvalidPhone)
	}
	if price, ok := normalizePrice(raw.Price); ok {
		candidate.AveragePriceCNY = &price
	} else if strings.TrimSpace(raw.Price) != "" {
		quality = append(quality, QualityInvalidPrice)
	}
	if location, present, ok := normalizeLocation(raw.Longitude, raw.Latitude); present {
		if ok {
			candidate.Location = &location
		} else {
			quality = append(quality, QualityMissingCoordinates)
		}
	} else {
		quality = append(quality, QualityMissingCoordinates)
	}
	if media := normalizeOptionalText(raw.MediaURL); media != nil {
		candidate.MediaURL = media
	} else {
		quality = append(quality, QualityMissingMedia)
	}
	if collectedAt, ok := parseCollectedAt(raw.CollectedAt, timezone); ok {
		candidate.CollectedAt = &collectedAt
	} else if strings.TrimSpace(raw.CollectedAt) != "" {
		quality = append(quality, QualityInvalidCollectedAt)
	}
	periods, ok := parseOpeningPeriods(raw.OpeningHours)
	if ok {
		candidate.OpeningPeriods = periods
	} else if strings.TrimSpace(raw.OpeningHours) != "" {
		quality = append(quality, QualityInvalidOpeningHours)
	}
	if buildingOnlyAddress(candidate.Address) {
		quality = append(quality, QualityBuildingOnlyAddress)
	}
	return candidate, quality
}

func cleanDisplayName(value string) string {
	value = cleanText(value)
	if strings.HasSuffix(value, "最近浏览") {
		return strings.TrimSpace(strings.TrimSuffix(value, "最近浏览"))
	}
	return value
}

func cleanText(value string) string {
	return strings.Join(strings.Fields(norm.NFKC.String(strings.TrimSpace(value))), " ")
}

func normalizedKey(value string) string {
	return strings.ToLower(punctuation.ReplaceAllString(cleanDisplayName(value), ""))
}

func normalizePhone(value string) (string, bool) {
	phone := nonPhone.ReplaceAllString(norm.NFKC.String(value), "")
	if !phoneDigits.MatchString(phone) || strings.HasPrefix(phone, "0000000") {
		return "", false
	}
	canonical := ""
	switch {
	case strings.HasPrefix(phone, "+"):
		canonical = phone
	case strings.HasPrefix(phone, "86"):
		canonical = "+" + phone
	case strings.HasPrefix(phone, "0"):
		canonical = "+86" + strings.TrimPrefix(phone, "0")
	case len(phone) == 11 && strings.HasPrefix(phone, "1"):
		canonical = "+86" + phone
	default:
		return "", false
	}
	if !e164Phone.MatchString(canonical) {
		return "", false
	}
	return canonical, true
}

func normalizePrice(value string) (string, bool) {
	matches := pricePattern.FindStringSubmatch(cleanText(value))
	if len(matches) != 2 {
		return "", false
	}
	amount, err := strconv.ParseFloat(matches[1], 64)
	if err != nil || amount < 0 || amount > 9999999999.99 {
		return "", false
	}
	return fmt.Sprintf("%.2f", amount), true
}

func normalizeLocation(longitude, latitude string) (GeoPoint, bool, bool) {
	if isPlaceholder(longitude) || isPlaceholder(latitude) {
		return GeoPoint{}, false, false
	}
	lon, lonErr := strconv.ParseFloat(cleanText(longitude), 64)
	lat, latErr := strconv.ParseFloat(cleanText(latitude), 64)
	if lonErr != nil || latErr != nil || lon < -180 || lon > 180 || lat < -90 || lat > 90 || (lon == 0 && lat == 0) {
		return GeoPoint{}, true, false
	}
	return GeoPoint{Longitude: lon, Latitude: lat}, true, true
}

func normalizeOptionalText(value string) *string {
	if isPlaceholder(value) {
		return nil
	}
	cleaned := cleanText(value)
	if cleaned == "" {
		return nil
	}
	return &cleaned
}

func isPlaceholder(value string) bool {
	value = cleanText(value)
	return value == "" || value == "UI加密" || value == "未提供" || value == "UI加密/未提供"
}

func parseCollectedAt(value string, timezone *time.Location) (time.Time, bool) {
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04", time.RFC3339} {
		parsed, err := time.ParseInLocation(layout, cleanText(value), timezone)
		if err == nil {
			return parsed.UTC(), true
		}
	}
	return time.Time{}, false
}

func buildingOnlyAddress(value string) bool {
	if value == "" {
		return false
	}
	hasDigit := false
	for _, character := range value {
		if unicode.IsDigit(character) {
			hasDigit = true
			break
		}
	}
	return !hasDigit && strings.HasSuffix(value, "大厦")
}
