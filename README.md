# Locale

A Go library for internationalization and localization, providing culture-specific formatting for dates, times, numbers, and currencies.

## Installation

```bash
go get github.com/scorredoira/locale
```


## Features

- Culture-specific number formatting with thousands and decimal separators
- Date and time formatting with customizable patterns
- Currency formatting with symbol positioning
- Date and number parsing
- Translation store with hierarchical parent-child relationships
- Thread-safe operations

## Usage

### Basic Number and Currency Formatting

```go
import "github.com/scorredoira/locale"

// Use the default culture (English/US)
culture := locale.DefaultCulture

// Format numbers
fmt.Println(culture.Format("f", 1234.56, "", nil))  // "1,234.56"
fmt.Println(culture.Format("i", 1234567, "", nil))  // "1,234,567"

// Format currency
fmt.Println(culture.Format("c", 99.99, "", nil))    // "$99.99"
fmt.Println(culture.Format("c", 1000.00, "", nil))  // "$1,000.00"
fmt.Println(culture.Format("C", 1000.00, "", nil))  // "$1,000" (no trailing zeros)
```

### Using Predefined Cultures

The library comes with 22 predefined cultures ready to use:

```go
// Get a registered culture
es := locale.GetCulture("es")
fmt.Println(es.Format("f", 1234.56, "", nil))  // "1.234,56"
fmt.Println(es.Format("c", 99.99, "", nil))    // "99,99€"

// List all available cultures
codes := locale.GetAllCultures()
for _, code := range codes {
    culture := locale.GetCulture(code)
    fmt.Printf("%s: %s\n", code, culture.Name)
}

// Check if a culture exists
if locale.HasCulture("fr") {
    fr := locale.GetCulture("fr")
    // Use French culture
}
```

Available cultures: `es`, `gl`, `pt`, `nl`, `ca`, `en`, `gb`, `fr`, `he`, `tr`, `ru`, `de`, `it`, `no`, `et`, `ja`, `ko`, `zh_CN`, `zh_TW`, `my`, `id`

### Creating Custom Cultures

```go
// Create a custom culture
customCulture := &locale.Culture{
    Name:              "Custom",
    Code:              "custom",
    Language:          "custom",
    DecimalSeparator:  ',',
    ThousandSeparator: '.',
    NumberOfDecimals:  2,
    CurrencySymbol:    "¤",
    CurrencyName:      "Credits",
    LeftSymbol:        false,
    ShortDatePattern:  "dd-MM-yyyy",
    // ... other settings
}

// Register your custom culture
locale.RegisterCulture(customCulture)

// Now you can use it
custom := locale.GetCulture("custom")
fmt.Println(custom.Format("c", 1000.00, "", nil))  // "1.000,00¤"
```

### Date Formatting

```go
import "time"

culture := locale.DefaultCulture
now := time.Now()

// Using format constants
fmt.Println(culture.Format(locale.ShortDatePattern, now, "", nil))     // "10-15-2025"
fmt.Println(culture.Format(locale.LongDatePattern, now, "", nil))      // "Wed, October 15 2025"
fmt.Println(culture.Format(locale.ShortTimePattern, now, "", nil))     // "14:30"
fmt.Println(culture.Format(locale.DateTimePattern, now, "", nil))      // "10-15-2025 02:30 PM"

// Using format shortcuts
fmt.Println(culture.Format("d", now, "", nil))  // Short date
fmt.Println(culture.Format("D", now, "", nil))  // Long date
fmt.Println(culture.Format("t", now, "", nil))  // Short time
fmt.Println(culture.Format("g", now, "", nil))  // Date + time

// Custom date patterns
fmt.Println(culture.Format("yyyy-MM-dd", now, "", nil))           // "2025-10-15"
fmt.Println(culture.Format("MMMM dd, yyyy", now, "", nil))        // "October 15, 2025"
fmt.Println(culture.Format("ddd, MMM dd HH:mm", now, "", nil))   // "Wed, Oct 15 14:30"
```

### Parsing Numbers and Dates

```go
culture := locale.DefaultCulture

// Parse numbers
num, err := culture.ParseNumber("1,234.56")
if err == nil {
    fmt.Println(num)  // 1234.56
}

// Parse dates
date, err := culture.ParseDate("10-15-2025", "", nil)
if err == nil {
    fmt.Println(date)  // 2025-10-15 00:00:00 +0000 UTC
}

// Parse with specific format
date, err = culture.ParseDate("2025-10-15 14:30", "yyyy-MM-dd HH:mm", time.UTC)
```

### Translation Store

```go
// Create a translation store
store := locale.NewTranslationStore()

// Add translations
store.Set("es", "Monday", "Lunes")
store.Set("es", "January", "Enero")

// Use translations with date formatting
es := locale.NewCulture("es")
es.ShortDatePattern = "dd-MM-yyyy"

now := time.Date(2025, time.January, 6, 0, 0, 0, 0, time.UTC)  // A Monday in January
formatted := es.Format("ddd, MMMM dd", now, "es", store)
fmt.Println(formatted)  // "Lunes, Enero 06"

// Hierarchical translation stores
globalStore := locale.NewTranslationStore()
globalStore.Set("es", "Monday", "Lunes")

// Create a child store that inherits from parent
appStore := globalStore.Extend()
appStore.Set("es", "CustomKey", "CustomValue")

// Child can access parent translations
fmt.Println(appStore.Get("es", "Monday"))      // "Lunes" (from parent)
fmt.Println(appStore.Get("es", "CustomKey"))   // "CustomValue" (from child)
```

## Format Specifiers

### Date/Time Formats
- `d` - Short date pattern
- `D` - Long date pattern with weekday
- `t` - Short time pattern
- `T` - Long time pattern
- `g` - Short date and time
- `G` - Long date and time
- `M` - Date and month with weekday
- `H` - Date, month and time with weekday
- `v` - Month and day only

### Number Formats
- `i` - Integer with thousand separators
- `f` - Float with decimal places
- `c` - Currency with symbol
- `C` - Currency with symbol (no trailing zeros)

### Custom Date Pattern Tokens
- `d`, `dd` - Day (1-31, 01-31)
- `ddd` - Weekday name (Monday, Tuesday, etc.)
- `M`, `MM` - Month (1-12, 01-12)
- `MMM` - Short month name (Jan, Feb, etc.)
- `MMMM` - Full month name (January, February, etc.)
- `yy`, `yyyy` - Year (25, 2025)
- `h`, `hh` - Hour 12-hour format (1-12, 01-12)
- `H`, `HH` - Hour 24-hour format (0-23, 00-23)
- `m`, `mm` - Minutes (0-59, 00-59)
- `s`, `ss` - Seconds (0-59, 00-59)
- `PM` - AM/PM marker
- `z` - Timezone name
- `Z` - Timezone offset

## License

MIT
