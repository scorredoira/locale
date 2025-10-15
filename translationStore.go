package locale

import (
	"strings"
	"sync"
)

// TranslationStore manages translations using a parent-child approach for efficient memory usage.
// Each store has its own translations and an optional parent store for fallback lookups.
// Parents are read-only to prevent circular references and ensure data integrity.
type TranslationStore struct {
	data   map[string]map[string]string // Local translations: [lang][key] = value
	parent *TranslationStore            // Parent store for fallback lookups (read-only)
	mu     sync.RWMutex
}

// NewTranslationStore creates a new empty translation store
func NewTranslationStore() *TranslationStore {
	return &TranslationStore{
		data: make(map[string]map[string]string),
	}
}

// Get retrieves a translation for a given language and key.
// First searches in local data, then falls back to parent if not found.
// Returns empty string if not found in any store.
func (t *TranslationStore) Get(lang, key string) string {
	if t == nil {
		return ""
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	// First check local data
	if langData, ok := t.data[lang]; ok {
		if value, ok := langData[key]; ok {
			return value
		}
	}

	// Fallback to parent if available
	if t.parent != nil {
		return t.parent.Get(lang, key)
	}

	return ""
}

// Set adds a single translation to the local store
func (t *TranslationStore) Set(lang, key, value string) {
	if t == nil {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.data[lang] == nil {
		t.data[lang] = make(map[string]string)
	}
	t.data[lang][key] = value
}

// SetBatch adds multiple translations to the local store
func (t *TranslationStore) SetBatch(lang string, translations map[string]string) {
	if t == nil || len(translations) == 0 {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.data[lang] == nil {
		t.data[lang] = make(map[string]string)
	}
	for k, v := range translations {
		t.data[lang][k] = v
	}
}

// Clear removes all local translations (parent remains unchanged)
func (t *TranslationStore) Clear() {
	if t == nil {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.data = make(map[string]map[string]string)
}

// Languages returns a list of all available languages from this store and its parent chain
func (t *TranslationStore) Languages() []string {
	if t == nil {
		return nil
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	langSet := make(map[string]bool)

	// Collect languages from local data
	for lang := range t.data {
		langSet[lang] = true
	}

	// Collect languages from parent chain
	if t.parent != nil {
		parentLangs := t.parent.Languages()
		for _, lang := range parentLangs {
			langSet[lang] = true
		}
	}

	langs := make([]string, 0, len(langSet))
	for lang := range langSet {
		langs = append(langs, lang)
	}
	return langs
}

// HasLanguage checks if a language exists in this store or its parent chain
func (t *TranslationStore) HasLanguageLayer(lang string) bool {
	if t == nil {
		return false
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	// Check local data
	if _, ok := t.data[lang]; ok {
		return true
	}

	return false
}

// HasLanguage checks if a language exists in this store or its parent chain
func (t *TranslationStore) HasLanguage(lang string) bool {
	if t == nil {
		return false
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	// Check local data
	if _, ok := t.data[lang]; ok {
		return true
	}

	// Check parent chain
	if t.parent != nil {
		return t.parent.HasLanguage(lang)
	}

	return false
}

// GetLanguageData returns all translations for a language by merging local data with parent chain.
// Local translations override parent translations.
// Returns nil if language doesn't exist in any store.
func (t *TranslationStore) GetLanguageData(lang string) map[string]string {
	if t == nil {
		return nil
	}

	t.mu.RLock()
	defer t.mu.RUnlock()

	result := make(map[string]string)
	found := false

	// First merge from parent chain (lowest priority)
	if t.parent != nil {
		parentData := t.parent.GetLanguageData(lang)
		if parentData != nil {
			found = true
			for k, v := range parentData {
				result[k] = v
			}
		}
	}

	// Then merge local data (highest priority)
	if langData, ok := t.data[lang]; ok {
		found = true
		for k, v := range langData {
			result[k] = v
		}
	}

	if !found {
		return nil
	}

	// Return a copy to prevent external modifications
	copy := make(map[string]string, len(result))
	for k, v := range result {
		copy[k] = v
	}
	return copy
}

// Extend creates a new TranslationStore with this store as its parent.
// The new store inherits all translations from this store but can add/override locally.
// Changes to the parent store are automatically visible to the child.
func (t *TranslationStore) Extend() *TranslationStore {
	if t == nil {
		return nil
	}

	return &TranslationStore{
		data:   make(map[string]map[string]string),
		parent: t,
	}
}

// Translate translates text using the specified language with context stripping support.
// This is the same logic used by the built-in T() function.
// Returns the original text if no translation is found.
func (t *TranslationStore) Translate(lang, text string) string {
	if t == nil || text == "" {
		return text
	}

	// Remove the scan prefix (::)
	cleanText := text
	if strings.HasPrefix(text, "::") {
		cleanText = text[2:]
	}

	// Get translation
	value := cleanText
	if translated := t.Get(lang, cleanText); translated != "" {
		value = translated
	}

	// Remove the context part (for translations like "::Lunes::L" -> "L")
	if i := strings.Index(value, "::"); i != -1 {
		value = value[i+2:]
	}

	return value
}

// TranslateTo translates text to a specific language with context stripping support.
// This is a convenience method that explicitly specifies the target language.
func (t *TranslationStore) TranslateTo(lang, text string) string {
	return t.Translate(lang, text)
}

// GetParent returns the parent store (for property access)
func (t *TranslationStore) GetParent() *TranslationStore {
	if t == nil {
		return nil
	}
	return t.parent
}
