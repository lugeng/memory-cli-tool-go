package utils

import (
	"crypto/rand"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/pkg/errors"
)

func GenerateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func GeneratePermalink(input string) string {
	result := strings.ToLower(input)
	
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	result = reg.ReplaceAllString(result, "-")
	
	result = strings.Trim(result, "-")
	
	result = strings.TrimSuffix(result, ".md")
	
	return result
}

func ParseTimeframe(timeframe string) (time.Time, error) {
	now := time.Now()
	
	switch strings.ToLower(timeframe) {
	case "today":
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), nil
	case "1d", "1 day":
		return now.AddDate(0, 0, -1), nil
	case "2d", "2 days":
		return now.AddDate(0, 0, -2), nil
	case "3d", "3 days":
		return now.AddDate(0, 0, -3), nil
	case "7d", "1w", "1 week":
		return now.AddDate(0, 0, -7), nil
	case "14d", "2w", "2 weeks":
		return now.AddDate(0, 0, -14), nil
	case "30d", "1m", "1 month":
		return now.AddDate(0, -1, 0), nil
	}
	
	if strings.HasSuffix(timeframe, "d") {
		daysStr := strings.TrimSuffix(timeframe, "d")
		if days := parseInt(daysStr); days > 0 {
			return now.AddDate(0, 0, -days), nil
		}
	}
	
	if strings.HasSuffix(timeframe, "w") {
		weeksStr := strings.TrimSuffix(timeframe, "w")
		if weeks := parseInt(weeksStr); weeks > 0 {
			return now.AddDate(0, 0, -weeks*7), nil
		}
	}
	
	if strings.HasSuffix(timeframe, "m") {
		monthsStr := strings.TrimSuffix(timeframe, "m")
		if months := parseInt(monthsStr); months > 0 {
			return now.AddDate(0, -months, 0), nil
		}
	}
	
	return time.Time{}, errors.New("unable to parse timeframe")
}

func parseInt(s string) int {
	result := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
		} else {
			return 0
		}
	}
	return result
}

func ToSnakeCase(name string) string {
	name = strings.TrimSpace(name)
	
	reg1 := regexp.MustCompile(`[\s\-\\.]+`)
	s1 := reg1.ReplaceAllString(name, "_")
	
	reg2 := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	s2 := reg2.ReplaceAllString(s1, "${1}_${2}")
	
	return strings.ToLower(s2)
}
