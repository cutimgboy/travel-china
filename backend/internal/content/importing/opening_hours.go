package importing

import (
	"regexp"
	"strconv"
	"strings"
)

var openingPattern = regexp.MustCompile(`([0-2]?[0-9]:[0-5][0-9])\s*[-~至]\s*([0-2]?[0-9]:[0-5][0-9])`)

func parseOpeningPeriods(value string) ([]OpeningPeriod, bool) {
	value = cleanText(value)
	matches := openingPattern.FindAllStringSubmatch(value, -1)
	if len(matches) == 0 {
		return nil, false
	}
	periods := make([]OpeningPeriod, 0, len(matches))
	for index, match := range matches {
		start, startOK := clockMinutes(match[1])
		end, endOK := clockMinutes(match[2])
		if !startOK || !endOK {
			return nil, false
		}
		periods = append(periods, OpeningPeriod{WeekdayScope: weekdayScope(value), Start: match[1], End: match[2], ClosesNextDay: end <= start, Order: index + 1})
	}
	return periods, true
}

func clockMinutes(value string) (int, bool) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, false
	}
	hour, hourErr := strconv.Atoi(parts[0])
	minute, minuteErr := strconv.Atoi(parts[1])
	if hourErr != nil || minuteErr != nil || hour > 23 || minute > 59 {
		return 0, false
	}
	return hour*60 + minute, true
}

func weekdayScope(value string) string {
	if strings.Contains(value, "周一至周日") || strings.Contains(value, "每天") {
		return "all"
	}
	return "unspecified"
}
