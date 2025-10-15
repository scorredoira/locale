package locale

import "time"

// initializeCultures registers all predefined cultures in the global registry
func initializeCultures() {
	// Spanish
	RegisterCulture(&Culture{
		Name:                 "Spanish",
		Code:                 "es",
		Language:             "es",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Galician
	RegisterCulture(&Culture{
		Name:                 "Galician",
		Code:                 "gl",
		Language:             "gl",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Portuguese
	RegisterCulture(&Culture{
		Name:                 "Portuguese",
		Code:                 "pt",
		Language:             "pt",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Dutch
	RegisterCulture(&Culture{
		Name:                 "Dutch",
		Code:                 "nl",
		Language:             "nl",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Catalan
	RegisterCulture(&Culture{
		Name:                 "Catalan",
		Code:                 "ca",
		Language:             "ca",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// English (US)
	RegisterCulture(&Culture{
		Name:                 "English",
		Code:                 "en",
		Language:             "en",
		NumberOfDecimals:     2,
		DecimalSeparator:     '.',
		ThousandSeparator:    ',',
		CurrencySymbol:       "$",
		CurrencyName:         "Dollar",
		LeftSymbol:           true,
		DateTimePattern:      "MM-dd-yyyy hh:mm PM",
		ShortDatePattern:     "MM-dd-yyyy",
		MonthDayPattern:      "MM-dd",
		DateMonthTimePattern: "ddd, MMMM dd hh:mm PM",
		LongDatePattern:      "ddd, MMMM dd yyyy",
		DateMonthPattern:     "ddd, MMMM dd",
		ShortTimePattern:     "hh:mm PM",
		FirstDayOfWeek:       time.Sunday,
	})

	// English (GB)
	RegisterCulture(&Culture{
		Name:                 "English GB",
		Code:                 "gb",
		Language:             "en",
		NumberOfDecimals:     2,
		DecimalSeparator:     '.',
		ThousandSeparator:    ',',
		CurrencySymbol:       "£",
		CurrencyName:         "Pound",
		LeftSymbol:           true,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, MMMM dd HH:mm",
		LongDatePattern:      "ddd, MMMM dd yyyy",
		DateMonthPattern:     "ddd, MMMM dd",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Sunday,
	})

	// French
	RegisterCulture(&Culture{
		Name:                 "French",
		Code:                 "fr",
		Language:             "fr",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Hebrew
	RegisterCulture(&Culture{
		Name:                 "Hebrew",
		Code:                 "he",
		Language:             "he",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "₪",
		CurrencyName:         "Shekel",
		LeftSymbol:           true,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Sunday,
	})

	// Turkish
	RegisterCulture(&Culture{
		Name:                 "Turkish",
		Code:                 "tr",
		Language:             "tr",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "₺",
		CurrencyName:         "TL",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Russian
	RegisterCulture(&Culture{
		Name:                 "Russian",
		Code:                 "ru",
		Language:             "ru",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "₽",
		CurrencyName:         "RUB",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// German
	RegisterCulture(&Culture{
		Name:                 "German",
		Code:                 "de",
		Language:             "de",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Italian
	RegisterCulture(&Culture{
		Name:                 "Italian",
		Code:                 "it",
		Language:             "it",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd-MM-yyyy HH:mm",
		ShortDatePattern:     "dd-MM-yyyy",
		MonthDayPattern:      "dd-MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Norwegian
	RegisterCulture(&Culture{
		Name:                 "Norwegian",
		Code:                 "no",
		Language:             "no",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "kr",
		CurrencyName:         "Norwegian Krone",
		LeftSymbol:           false,
		DateTimePattern:      "dd.MM.yyyy HH:mm",
		ShortDatePattern:     "dd.MM.yyyy",
		MonthDayPattern:      "dd.MM",
		DateMonthTimePattern: "ddd d. MMMM HH:mm",
		LongDatePattern:      "dddd d. MMMM yyyy",
		DateMonthPattern:     "MMMM yyyy",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Estonian
	RegisterCulture(&Culture{
		Name:                 "Estonian",
		Code:                 "et",
		Language:             "et",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "€",
		CurrencyName:         "Euro",
		LeftSymbol:           false,
		DateTimePattern:      "dd.MM.yyyy HH:mm",
		ShortDatePattern:     "dd.MM.yyyy",
		MonthDayPattern:      "dd.MM",
		DateMonthTimePattern: "E, d. MMMM HH:mm",
		LongDatePattern:      "EEEE, d. MMMM yyyy",
		DateMonthPattern:     "MMMM yyyy",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Japanese
	RegisterCulture(&Culture{
		Name:                 "Japanese",
		Code:                 "ja",
		Language:             "ja",
		NumberOfDecimals:     2,
		DecimalSeparator:     '.',
		ThousandSeparator:    ',',
		CurrencySymbol:       "¥",
		CurrencyName:         "Yen",
		LeftSymbol:           false,
		DateTimePattern:      "yyyy/MM/dd HH:mm",
		ShortDatePattern:     "yyyy/MM/dd",
		MonthDayPattern:      "MM/dd",
		DateMonthTimePattern: "yyyy/MM/dd HH:mm",
		LongDatePattern:      "yyyy年MM月dd日",
		DateMonthPattern:     "yyyy年MM月",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Sunday,
	})

	// Korean
	RegisterCulture(&Culture{
		Name:                 "Korean",
		Code:                 "ko",
		Language:             "ko",
		NumberOfDecimals:     2,
		DecimalSeparator:     '.',
		ThousandSeparator:    ',',
		CurrencySymbol:       "₩",
		CurrencyName:         "Won",
		LeftSymbol:           false,
		DateTimePattern:      "yyyy.MM.dd HH:mm",
		ShortDatePattern:     "yyyy.MM.dd",
		MonthDayPattern:      "MM.dd",
		DateMonthTimePattern: "yyyy.MM.dd HH:mm",
		LongDatePattern:      "yyyy년 MM월 dd일",
		DateMonthPattern:     "yyyy년 MM월",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Sunday,
	})

	// Chinese (Simplified)
	RegisterCulture(&Culture{
		Name:                 "Chinese (Simplified)",
		Code:                 "zh_CN",
		Language:             "zh_CN",
		NumberOfDecimals:     2,
		DecimalSeparator:     '.',
		ThousandSeparator:    ',',
		CurrencySymbol:       "¥",
		CurrencyName:         "Renminbi",
		LeftSymbol:           false,
		DateTimePattern:      "yyyy-MM-dd HH:mm",
		ShortDatePattern:     "yyyy-MM-dd",
		MonthDayPattern:      "MM-dd",
		DateMonthTimePattern: "yyyy-MM-dd HH:mm",
		LongDatePattern:      "yyyy年MM月dd日",
		DateMonthPattern:     "yyyy年MM月",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Sunday,
	})

	// Chinese (Traditional)
	RegisterCulture(&Culture{
		Name:                 "Chinese (Traditional)",
		Code:                 "zh_TW",
		Language:             "zh_TW",
		NumberOfDecimals:     2,
		DecimalSeparator:     '.',
		ThousandSeparator:    ',',
		CurrencySymbol:       "NT$",
		CurrencyName:         "New Taiwan Dollar",
		LeftSymbol:           false,
		DateTimePattern:      "yyyy-MM-dd HH:mm",
		ShortDatePattern:     "yyyy-MM-dd",
		MonthDayPattern:      "MM-dd",
		DateMonthTimePattern: "yyyy-MM-dd HH:mm",
		LongDatePattern:      "yyyy年MM月dd日",
		DateMonthPattern:     "yyyy年MM月",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Sunday,
	})

	// Malay
	RegisterCulture(&Culture{
		Name:                 "Malay",
		Code:                 "my",
		Language:             "my",
		NumberOfDecimals:     2,
		DecimalSeparator:     '.',
		ThousandSeparator:    ',',
		CurrencySymbol:       "RM",
		CurrencyName:         "Ringgit Malaysia",
		LeftSymbol:           false,
		DateTimePattern:      "dd/MM/yyyy HH:mm",
		ShortDatePattern:     "dd/MM/yyyy",
		MonthDayPattern:      "dd/MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})

	// Indonesian
	RegisterCulture(&Culture{
		Name:                 "Indonesian",
		Code:                 "id",
		Language:             "id",
		NumberOfDecimals:     2,
		DecimalSeparator:     ',',
		ThousandSeparator:    '.',
		CurrencySymbol:       "Rp",
		CurrencyName:         "Rupiah Indonesia",
		LeftSymbol:           false,
		DateTimePattern:      "dd/MM/yyyy HH:mm",
		ShortDatePattern:     "dd/MM/yyyy",
		MonthDayPattern:      "dd/MM",
		DateMonthTimePattern: "ddd, dd MMMM HH:mm",
		LongDatePattern:      "ddd, dd MMMM yyyy",
		DateMonthPattern:     "ddd, dd MMMM",
		ShortTimePattern:     "HH:mm",
		FirstDayOfWeek:       time.Monday,
	})
}
