// Package locale provides internationalization and localization support for Go applications.
// It includes culture-specific formatting for dates, times, numbers, and currencies.
package locale

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultCulture is the default culture used for formatting.
// Initialized to English (en) with US conventions.
var DefaultCulture *Culture

// cultures is the global registry of cultures
var cultures = make(map[string]*Culture)
var culturesMutex sync.RWMutex

func init() {
	initializeCultures()
	DefaultCulture = GetCulture("en")
}

// RegisterCulture registers a culture in the global registry using the culture's Code field.
// If a culture with the same code already exists, it will be overwritten.
// This function is thread-safe.
//
// Example:
//
//	customCulture := &locale.Culture{
//		Name:              "Custom",
//		Code:              "custom",
//		DecimalSeparator:  ',',
//		ThousandSeparator: '.',
//		// ... other settings
//	}
//	locale.RegisterCulture(customCulture)
func RegisterCulture(culture *Culture) {
	if culture == nil {
		return
	}
	culturesMutex.Lock()
	defer culturesMutex.Unlock()
	cultures[culture.Code] = culture
}

// GetCulture retrieves a culture from the global registry by its code.
// Returns nil if the culture is not found.
// This function is thread-safe.
//
// Example:
//
//	es := locale.GetCulture("es")
//	if es != nil {
//		formatted := es.Format("c", 1234.56, "", nil)
//	}
func GetCulture(code string) *Culture {
	culturesMutex.RLock()
	defer culturesMutex.RUnlock()
	return cultures[code]
}

// GetAllCultures returns a copy of all registered culture codes.
// This function is thread-safe.
//
// Example:
//
//	codes := locale.GetAllCultures()
//	for _, code := range codes {
//		culture := locale.GetCulture(code)
//		fmt.Printf("%s: %s\n", code, culture.Name)
//	}
func GetAllCultures() []string {
	culturesMutex.RLock()
	defer culturesMutex.RUnlock()

	codes := make([]string, 0, len(cultures))
	for code := range cultures {
		codes = append(codes, code)
	}
	return codes
}

// HasCulture checks if a culture with the given code exists in the registry.
// This function is thread-safe.
func HasCulture(code string) bool {
	culturesMutex.RLock()
	defer culturesMutex.RUnlock()
	_, exists := cultures[code]
	return exists
}

// NewCulture creates a new Culture instance with the given name.
// Returns a culture with default zero values that should be configured.
func NewCulture(name string) *Culture {
	return &Culture{
		Name: name,
	}
}

// Culture represents culture-specific formatting rules for dates, times, numbers, and currencies.
// It provides methods to format and parse values according to regional conventions.
//
// Example usage:
//
//	// Create a Spanish culture
//	es := locale.NewCulture("es")
//	es.DecimalSeparator = ','
//	es.ThousandSeparator = '.'
//	es.CurrencySymbol = "€"
//	es.LeftSymbol = false
//	es.ShortDatePattern = "dd-MM-yyyy"
//
//	// Format a number
//	formatted := es.Format("f", 1234.56, "", nil) // "1.234,56"
//
//	// Format currency
//	currency := es.Format("c", 1234.56, "", nil) // "1.234,56€"
type Culture struct {
	Name                 string        // Culture name (e.g., "en", "es", "fr")
	Code                 string        // Culture code (e.g., "en-US", "es-ES")
	Language             string        // Language name (e.g., "English", "Spanish")
	ShortTimePattern     string        // Short time format (e.g., "HH:mm")
	MonthDayPattern      string        // Month-day format (e.g., "MM-dd")
	DateMonthPattern     string        // Date-month format with weekday (e.g., "ddd, MMMM dd")
	LongDatePattern      string        // Long date format (e.g., "ddd, MMMM dd yyyy")
	CurrencySymbol       string        // Currency symbol (e.g., "$", "€", "£")
	CurrencyName         string        // Currency name (e.g., "Dollar", "Euro")
	LeftSymbol           bool          // True if currency symbol goes before the amount
	DateMonthTimePattern string        // Date-month-time format (e.g., "ddd, MMMM dd hh:mm PM")
	DateTimePattern      string        // Date-time format (e.g., "MM-dd-yyyy hh:mm PM")
	LongDateTimePattern  string        // Long date-time format (e.g., "ddd, MMMM dd yyyy hh:mm PM")
	ShortDatePattern     string        // Short date format (e.g., "MM-dd-yyyy")
	NumberOfDecimals     int           // Number of decimal places for float formatting
	FirstDayOfWeek       time.Weekday  // First day of the week (Sunday, Monday, etc.)
	ThousandSeparator    rune          // Thousands separator character (e.g., ',', '.')
	DecimalSeparator     rune          // Decimal separator character (e.g., '.', ',')
}

// Clone creates a deep copy of the Culture instance.
// Useful for creating culture variations without modifying the original.
func (c *Culture) Clone() *Culture {
	return &Culture{
		Name:                 c.Name,
		Code:                 c.Code,
		Language:             c.Language,
		DecimalSeparator:     c.DecimalSeparator,
		ThousandSeparator:    c.ThousandSeparator,
		NumberOfDecimals:     c.NumberOfDecimals,
		CurrencySymbol:       c.CurrencySymbol,
		CurrencyName:         c.CurrencyName,
		LeftSymbol:           c.LeftSymbol,
		DateMonthTimePattern: c.DateMonthTimePattern,
		DateTimePattern:      c.DateTimePattern,
		LongDateTimePattern:  c.LongDateTimePattern,
		ShortDatePattern:     c.ShortDatePattern,
		MonthDayPattern:      c.MonthDayPattern,
		LongDatePattern:      c.LongDatePattern,
		DateMonthPattern:     c.DateMonthPattern,
		ShortTimePattern:     c.ShortTimePattern,
		FirstDayOfWeek:       c.FirstDayOfWeek,
	}
}

// Format formats a value according to culture-specific rules.
//
// Supported format strings:
//   - Date/Time formats: "t" (short time), "d" (short date), "D" (long date),
//     "g" (date time), "G" (long date time), or custom patterns (e.g., "MM-dd-yyyy")
//   - Number formats: "i" (integer), "f" (float with decimals)
//   - Currency formats: "c" (currency with symbol), "C" (currency without trailing zeros)
//
// The language parameter is used for translating month and day names when translations is provided.
// Pass nil for translations if no translation is needed.
//
// Example:
//
//	culture := locale.DefaultCulture
//	culture.Format("d", time.Now(), "", nil)         // "10-15-2025"
//	culture.Format("f", 1234.56, "", nil)            // "1,234.56"
//	culture.Format("c", 99.99, "", nil)              // "$99.99"
func (c *Culture) Format(format string, v interface{}, language string, translations *TranslationStore) string {
	if v == nil {
		return ""
	}

	switch t := v.(type) {
	case time.Time:
		return c.formatDate(t, format, language, translations)
	case int:
		return c.formatNum(format, float64(t))
	case int32:
		return c.formatNum(format, float64(t))
	case int64:
		return c.formatNum(format, float64(t))
	case float64:
		return c.formatNum(format, t)
	default:
		if format == "" {
			format = "%v"
		}
		return fmt.Sprintf(format, v)
	}
}

func (c *Culture) formatDate(d time.Time, format string, language string, translations *TranslationStore) string {
	switch format {
	case "t":
		format = c.ShortTimePattern
	case "d":
		format = c.ShortDatePattern
	case "v":
		format = c.MonthDayPattern
	case "D":
		format = c.LongDatePattern
	case "H":
		format = c.DateMonthTimePattern
	case "M":
		format = c.DateMonthPattern
	case "g":
		format = c.DateTimePattern
	case "G":
		format = c.LongDateTimePattern
	}

	var parts []datePart

	for i, l := 0, len(format)-1; i <= l; i++ {
		c := format[i]
		switch c {
		case 'd':
			if i < l && format[i+1] == 'd' {
				if i < l-1 && format[i+2] == 'd' {
					parts = append(parts, datePart{token: "ddd"})
					i += 2
					continue
				}
				parts = append(parts, datePart{token: "dd"})
				i++
				continue
			}
			parts = append(parts, datePart{token: "d"})
			continue

		case 'M':
			if i < l && format[i+1] == 'M' {
				if i < l-2 && format[i+2] == 'M' && format[i+3] == 'M' {
					parts = append(parts, datePart{token: "MMMM"})
					i += 3
					continue
				}
				if i < l-1 && format[i+2] == 'M' {
					parts = append(parts, datePart{token: "MMMM"})
					i += 2
					continue
				}
				parts = append(parts, datePart{token: "MM"})
				i++
				continue
			}
			parts = append(parts, datePart{token: "M"})
			continue

		case 'y':
			if i < l && format[i+1] == 'y' {
				if i < l-2 && format[i+2] == 'y' && format[i+3] == 'y' {
					parts = append(parts, datePart{token: "yyyy"})
					i += 3
					continue
				}
				parts = append(parts, datePart{token: "yy"})
				i++
				continue
			}
			parts = append(parts, datePart{value: string(c)})

		case 'w':
			parts = append(parts, datePart{token: "w"})
			continue

		case 'h':
			if i < l && format[i+1] == 'h' {
				parts = append(parts, datePart{token: "hh"})
				i++
				continue
			}
			parts = append(parts, datePart{token: "h"})
			continue

		case 'H':
			if i < l && format[i+1] == 'H' {
				parts = append(parts, datePart{token: "HH"})
				i++
				continue
			}
			parts = append(parts, datePart{token: "H"})
			continue

		case 'm':
			if i < l && format[i+1] == 'm' {
				parts = append(parts, datePart{token: "mm"})
				i++
				continue
			}
			parts = append(parts, datePart{token: "m"})
			continue

		case 's':
			if i < l && format[i+1] == 's' {
				parts = append(parts, datePart{token: "ss"})
				i++
				continue
			}
			parts = append(parts, datePart{token: "s"})
			continue

		case 'z':
			parts = append(parts, datePart{token: "z"})
			continue

		case 'Z':
			parts = append(parts, datePart{token: "Z"})
			continue

		case 'P':
			if i < l && format[i+1] == 'M' {
				parts = append(parts, datePart{token: "PM"})
				i++
				continue
			}
			parts = append(parts, datePart{value: string(c)})
			continue

		case '\\':
			if i < l {
				parts = append(parts, datePart{value: string(format[i+1])})
				i++
				continue
			}

		default:
			parts = append(parts, datePart{value: string(c)})
		}
	}

	var result []string

	for _, part := range parts {
		switch part.token {
		case "d":
			result = append(result, strconv.Itoa(d.Day()))

		case "dd":
			result = append(result, padLeft(d.Day()))

		case "ddd":
			dayKey := WeekDays[d.Weekday()]
			if translations != nil {
				dayKey = translations.TranslateTo(language, dayKey)
			}
			result = append(result, dayKey)

		case "M":
			result = append(result, strconv.Itoa(int(d.Month())))

		case "MM":
			result = append(result, padLeft(int(d.Month())))

		case "MMM":
			monthKey := ShortMonthNames[d.Month()-1]
			if translations != nil {
				monthKey = translations.TranslateTo(language, monthKey)
			}
			result = append(result, monthKey)

		case "MMMM":
			monthKey := MonthNames[d.Month()-1]
			if translations != nil {
				monthKey = translations.TranslateTo(language, monthKey)
			}
			result = append(result, monthKey)

		case "yy":
			s := strconv.Itoa(d.Year())
			if len(s) > 2 {
				s = s[len(s)-2:]
			}
			result = append(result, s)

		case "yyyy":
			result = append(result, strconv.Itoa(d.Year()))

		case "w":
			result = append(result, strconv.Itoa(int(d.Weekday())))

		case "h":
			hours := d.Hour()
			if hours > 12 {
				hours -= 12
			}
			result = append(result, strconv.Itoa(hours))

		case "hh":
			hours := d.Hour()
			if hours > 12 {
				hours -= 12
			}
			result = append(result, padLeft(hours))

		case "HH":
			result = append(result, padLeft(d.Hour()))

		case "m":
			result = append(result, strconv.Itoa(d.Minute()))

		case "mm":
			result = append(result, padLeft(d.Minute()))

		case "s":
			result = append(result, strconv.Itoa(d.Second()))

		case "ss":
			result = append(result, padLeft(d.Second()))

		case "z":
			result = append(result, d.Format("MST"))

		case "Z":
			result = append(result, d.Format("-0700"))

		case "PM":
			if d.Hour() < 12 {
				result = append(result, "AM")
			} else {
				result = append(result, "PM")
			}

		case "":
			result = append(result, part.value)

		default:
			result = append(result, part.token)
		}
	}

	return strings.Join(result, "")
}

func padLeft(v int) string {
	s := strconv.Itoa(v)
	if len(s) == 1 {
		s = "0" + s
	}
	return s
}

func (c *Culture) formatNum(format string, v float64) string {
	switch format {
	case "i":
		s := strconv.FormatInt(int64(v), 10)
		b := new(bytes.Buffer)
		c.formatIntPart(s, b)
		return b.String()

	case "f":
		if c.NumberOfDecimals == 0 {
			return c.formatNum("i", v)
		}
		s := strconv.FormatFloat(v, 'f', c.NumberOfDecimals, 64)
		b := new(bytes.Buffer)
		i := strings.IndexRune(s, '.')
		c.formatIntPart(s[:i], b)
		b.WriteRune(c.DecimalSeparator)
		b.WriteString(s[i+1:])
		return b.String()

	case "c":
		if c.LeftSymbol {
			s := c.formatNum("f", math.Abs(v))
			if v < 0 {
				s = "-" + c.CurrencySymbol + s
			} else {
				s = c.CurrencySymbol + s
			}
			return s
		}
		s := c.formatNum("f", v)
		return s + c.CurrencySymbol

	case "C":
		SUFFIX := string(c.DecimalSeparator) + "00"
		if c.LeftSymbol {
			s := c.formatNum("f", math.Abs(v))
			if v < 0 {
				s = "-" + c.CurrencySymbol + s
			} else {
				s = c.CurrencySymbol + s
			}
			s = strings.TrimSuffix(s, SUFFIX)
			return s
		}
		s := c.formatNum("f", v)
		s += c.CurrencySymbol
		s = strings.TrimSuffix(s, SUFFIX)
		return s

	default:
		return fmt.Sprintf("[invalid '%s']", format)
	}
}

func (c *Culture) formatIntPart(v string, buf *bytes.Buffer) {
	if v[0] == '-' {
		buf.WriteRune('-')
		v = v[1:]
	}

	ln := len(v)

	for i := 0; i < ln; i++ {
		buf.WriteRune(rune(v[i]))

		if ln <= 3 || i >= ln-1 {
			continue
		}

		ix := ln - i - 1
		if ix%3 == 0 {
			buf.WriteRune(c.ThousandSeparator)
		}
	}

}

// ParseNumber parses a string representation of a number according to culture-specific rules.
// It handles the culture's thousand and decimal separators.
//
// Example:
//
//	culture := locale.DefaultCulture
//	num, err := culture.ParseNumber("1,234.56")  // Returns 1234.56
func (c *Culture) ParseNumber(v string) (float64, error) {
	if strings.ContainsRune(v, c.ThousandSeparator) {
		v = strings.Replace(v, string(c.ThousandSeparator), "", -1)
	}

	if c.DecimalSeparator != '.' {
		v = strings.Replace(v, string(c.DecimalSeparator), ".", -1)
	}

	return strconv.ParseFloat(v, 64)
}

// ParseDate parses a string representation of a date according to culture-specific patterns.
// If format is empty, it tries multiple default patterns including ShortDatePattern, DateTimePattern, and ShortTimePattern.
// If loc is nil, time.Local is used.
//
// Example:
//
//	culture := locale.DefaultCulture
//	date, err := culture.ParseDate("10-15-2025", "", nil)
//	date, err := culture.ParseDate("10-15-2025 14:30 PM", "MM-dd-yyyy hh:mm PM", time.UTC)
func (c *Culture) ParseDate(value, format string, loc *time.Location) (time.Time, error) {
	if strings.ContainsRune(value, '/') {
		// normalize token separators. Sim and Go use dashes
		value = strings.ReplaceAll(value, "/", "-")
	}

	var formats []string
	if format != "" {
		formats = []string{format}
	} else {
		formats = []string{
			c.ShortDatePattern,
			c.DateTimePattern,
			c.ShortTimePattern,
		}

		// The default formats don't include single digit days or months for example.
		// Add here more combinations
		formats = expandFormats(formats)
	}

	if loc == nil {
		loc = time.Local
	}

	for _, f := range formats {
		goFormat := toGoDateFormat(f)
		t, err := time.ParseInLocation(goFormat, value, loc)
		if err == nil {
			return checkLocation(t, loc), nil
		}
	}

	// try to fix the entered value, for example without year assume it is the current year
	if v, ok := tryToCorrectDate(value); ok {
		for _, f := range formats {
			goFormat := toGoDateFormat(f)
			t, err := time.ParseInLocation(goFormat, v, loc)
			if err == nil {
				return checkLocation(t, loc), nil
			}
		}
	}

	// try the default ISO format just in case
	if t, err := time.ParseInLocation(time.RFC3339, value, loc); err == nil {
		return checkLocation(t, loc), nil
	}

	// try the short version of ISO format just in case
	if t, err := time.ParseInLocation("2006-01-02T15:04", value, loc); err == nil {
		return checkLocation(t, loc), nil
	}

	if t, err := time.ParseInLocation("2006-01-02", value, loc); err == nil {
		return checkLocation(t, loc), nil
	}

	return time.Time{}, fmt.Errorf("failed to parse date: %s. Use your local format, or default to ISO-8601 (YYYY-MM-DD, e.g. 2006-01-02)", value)
}

func tryToCorrectDate(value string) (string, bool) {
	parts := strings.Split(value, "-")
	if len(parts) == 2 {
		return fmt.Sprintf("%s-%d", value, time.Now().Year()), true
	}
	return "", false
}

func expandFormats(formats []string) []string {
LOOP:
	for i, l := 0, len(formats); i < l; i++ {
		switch formats[i] {
		case "MM-dd-yyyy":
			formats = append(formats, "M-d-yyyy")
			formats = append(formats, "M-d-yy")
			break LOOP
		case "dd-MM-yyyy":
			formats = append(formats, "d-M-yyyy")
			formats = append(formats, "d-M-yy")
			break LOOP
		}
	}

	return formats
}

func checkLocation(t time.Time, loc *time.Location) time.Time {
	// GO BUG?? Sometimes it creates a timezone without name!!
	if t.Location().String() == "" {
		t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
	}
	return t
}

func toGoDateFormat(format string) string {
	var parts []string

	for i, l := 0, len(format)-1; i <= l; i++ {
		c := format[i]
		switch c {
		case 'd':
			if i < l && format[i+1] == 'd' {
				if i < l-1 && format[i+2] == 'd' {
					parts = append(parts, "Mon")
					i += 2
					continue
				}
				parts = append(parts, "02")
				i++
				continue
			}
			parts = append(parts, "2")
			continue

		case 'M':
			if i < l && format[i+1] == 'M' {
				if i < l-2 && format[i+2] == 'M' {
					parts = append(parts, "Jan")
					i += 2
					continue
				}
				parts = append(parts, "01")
				i++
				continue
			}
			parts = append(parts, "1")
			continue

		case 'y':
			if i < l && format[i+1] == 'y' {
				if i < l-2 && format[i+2] == 'y' && format[i+3] == 'y' {
					parts = append(parts, "2006")
					i += 3
					continue
				}
				parts = append(parts, "06")
				i++
				continue
			}
			parts = append(parts, string(c))

		case 'h':
			if i < l && format[i+1] == 'h' {
				parts = append(parts, "03")
				i++
				continue
			}
			parts = append(parts, "3")
			continue

		case 'H':
			if i < l && format[i+1] == 'H' {
				parts = append(parts, "15")
				i++
				continue
			}
			parts = append(parts, "3")
			continue

		case 'm':
			if i < l && format[i+1] == 'm' {
				parts = append(parts, "04")
				i++
				continue
			}
			parts = append(parts, "4")
			continue

		case 's':
			if i < l && format[i+1] == 's' {
				parts = append(parts, "05")
				i++
				continue
			}
			parts = append(parts, "5")
			continue

		case 'a':
			parts = append(parts, "PM")
			continue

		case 'z':
			parts = append(parts, "MST")
			continue

		case 'Z':
			parts = append(parts, "-0700")
			continue

		case '\\':
			if i < l {
				parts = append(parts, string(format[i+1]))
				i++
				continue
			}

		default:
			parts = append(parts, string(c))
		}
	}

	return strings.Join(parts, "")
}

// Format constants for use with Culture.Format method
const (
	ShortDatePattern     = "d" // Short date (e.g., "MM-dd-yyyy")
	LongDatePattern      = "D" // Long date with weekday (e.g., "ddd, MMMM dd yyyy")
	DateMonthPattern     = "M" // Date and month with weekday (e.g., "ddd, MMMM dd")
	DateTimePattern      = "g" // Short date and time (e.g., "MM-dd-yyyy hh:mm PM")
	DateMonthTimePattern = "H" // Date, month and time (e.g., "ddd, MMMM dd hh:mm PM")
	LongDateTimePattern  = "G" // Long date and time (e.g., "ddd, MMMM dd yyyy hh:mm PM")
	ShortTimePattern     = "t" // Short time (e.g., "HH:mm")
	LongTimePattern      = "T" // Long time (e.g., "HH:mm:ss")
	CurrencyPattern      = "c" // Currency with symbol (e.g., "$1,234.56")
	FloatPattern         = "f" // Float with decimal places (e.g., "1,234.56")
	IntPattern           = "i" // Integer with thousand separators (e.g., "1,234")
)

type datePart struct {
	token string
	value string
}

// WeekDays contains the names of weekdays in English.
// Can be used with TranslationStore to provide localized day names.
var WeekDays = []string{
	"Sunday",
	"Monday",
	"Tuesday",
	"Wednesday",
	"Thursday",
	"Friday",
	"Saturday",
}

// MonthNames contains the full names of months in English.
// Can be used with TranslationStore to provide localized month names.
var MonthNames = []string{
	"January",
	"February",
	"March",
	"April",
	"May",
	"June",
	"July",
	"August",
	"September",
	"October",
	"November",
	"December",
}

// ShortMonthNames contains the abbreviated names of months in English.
// Can be used with TranslationStore to provide localized short month names.
var ShortMonthNames = []string{
	"Jan",
	"Feb",
	"Mar",
	"Apr",
	"May",
	"Jun",
	"Jul",
	"Aug",
	"Sep",
	"Oct",
	"Nov",
	"Dec",
}
