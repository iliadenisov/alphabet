// Package alphabet maps alphabet characters to byte indexes and back.
package alphabet

import (
	"embed"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode"
)

// Indexer maps single-character alphabet tokens to byte indexes.
type Indexer interface {
	// Lang returns the indexer's language.
	Lang() Lang
	// Size returns the number of tokens in the alphabet.
	Size() int
	// Character returns the alphabet token for idx.
	Character(idx byte) (string, error)
	// Index returns the index for letter.
	Index(letter string) (byte, error)

	// Encode returns the indexes for each rune in s.
	Encode(s string) ([]byte, error)
	// Decode returns the string represented by indexes i.
	Decode(i []byte) (string, error)
}

// Lang identifies an alphabet language.
type Lang string

// Code returns l as a string language code.
func (l Lang) Code() string {
	return string(l)
}

const (
	// MaxIndex is the package's 6-bit upper bound for alphabet sizes and indexes.
	MaxIndex byte = 0b00111111

	localeSuffix string = ".UTF-8"
)

//go:embed static
var static embed.FS

type indexer struct {
	lang    Lang
	encoder map[rune]byte
	decoder map[byte]rune
}

func (i indexer) Lang() Lang {
	return i.lang
}

func (i indexer) Index(symbol string) (byte, error) {
	s, ok := trim(symbol)
	if !ok {
		return MaxIndex + 1, newInputError(errfmt(fmt.Sprintf("invalid character='%s' of length=%d", symbol, len(symbol))), symbol)
	}
	t, err := tokenize(s)
	if err != nil {
		return 0, err
	}
	if index, err := i.tokenIndex(t); err == nil {
		return index, nil
	}
	s = strings.ToLower(s)
	t, err = tokenize(s)
	if err != nil {
		return 0, err
	}
	return i.tokenIndex(t)
}

func (i indexer) Encode(word string) ([]byte, error) {
	tokens := []rune(word)
	result := make([]byte, len(tokens))
	for idx, t := range tokens {
		ch, err := i.tokenIndex(t)
		if err != nil {
			return nil, newInputError(errfmt(fmt.Sprintf("cannot index '%s': %v", word, err)), string(t))
		}
		result[idx] = ch
	}
	return result, nil
}

func (i indexer) Decode(word []byte) (string, error) {
	result := make([]rune, len(word))
	for n, idx := range word {
		if v, ok := i.decoder[idx]; ok {
			result[n] = v
		} else {
			return "", newInputError(errfmt(fmt.Sprintf("non-existing index: %d", idx)), fmt.Sprintf("%d", idx))
		}
	}
	return string(result), nil
}

func (i indexer) Character(idx byte) (string, error) {
	if v, ok := i.decoder[idx]; ok {
		return string(v), nil
	} else {
		return "", newInputError(errfmt(fmt.Sprintf("non-existing index: %d", idx)), fmt.Sprintf("%d", idx))
	}
}

func (i indexer) Size() int {
	return len(i.decoder)
}

func (i indexer) tokenIndex(t rune) (byte, error) {
	if index, ok := i.encoder[t]; ok {
		return index, nil
	} else {
		return 0, errors.New(errfmt(fmt.Sprintf("character not found: '%s'", string(t))))
	}
}

func (i *indexer) load(tokens []rune) error {
	if len(tokens) > int(MaxIndex) {
		return errors.New(errfmt(fmt.Sprintf("source is too large: %d tokens given", len(tokens))))
	}
	i.encoder = make(map[rune]byte)
	i.decoder = make(map[byte]rune)
	for index, t := range tokens {
		i.encoder[t] = byte(index)
		i.decoder[byte(index)] = t
	}
	return nil
}

// New returns an Indexer for alphabet.
//
// The alphabet source is split by lines. Empty lines are ignored, tokens are
// trimmed, and tokens are lowercased before they are indexed.
func New(l Lang, alphabet string) (Indexer, error) {
	result, err := newIndexer(l, extractTokens(alphabet))
	if err != nil {
		return nil, err
	}
	return result, nil
}

var (
	cacheMu       sync.RWMutex
	embeddedCache = make(map[Lang]Indexer)
)

// LoadEmbedded returns an Indexer for the embedded static alphabet of l.
//
// The first call for a given language parses the embedded alphabet and caches
// the resulting Indexer; subsequent calls return the cached instance.
func LoadEmbedded(l Lang) (Indexer, error) {
	return loadOrCache(l)
}

// Embedded returns the cached embedded Indexer for lc, loading it on first use.
//
// It returns nil for a language that has no embedded alphabet; use LoadEmbedded
// to obtain the underlying error in that case.
func Embedded(lc Lang) Indexer {
	result, _ := loadOrCache(lc)
	return result
}

// loadOrCache returns the cached Indexer for l, loading and caching it on first
// use. It is safe for concurrent use.
func loadOrCache(l Lang) (Indexer, error) {
	cacheMu.RLock()
	cached, ok := embeddedCache[l]
	cacheMu.RUnlock()
	if ok {
		return cached, nil
	}

	loaded, err := loadEmbedded(l)
	if err != nil {
		return nil, err
	}

	cacheMu.Lock()
	defer cacheMu.Unlock()
	if cached, ok := embeddedCache[l]; ok { // another goroutine won the race
		return cached, nil
	}
	embeddedCache[l] = loaded
	return loaded, nil
}

func loadEmbedded(l Lang) (Indexer, error) {
	locale := string(l)
	if !strings.HasSuffix(locale, localeSuffix) {
		locale += localeSuffix
	}
	bytes, err := static.ReadFile("static/" + locale)
	if err != nil {
		return nil, errors.New(errfmt("unsupported locale: " + locale))
	}
	return newIndexer(l, extractEmbeddedTokens(string(bytes)))
}

// Latin returns the cached embedded English Indexer.
func Latin() (result Indexer) {
	return Embedded(Langs.LangEn)
}

func newIndexer(l Lang, rawTokens []string) (*indexer, error) {
	tokens := []rune{}
	cache := make(map[rune]bool)
	for _, symbol := range rawTokens {
		if nextToken, err := tokenize(symbol); err != nil {
			return nil, err
		} else if _, exists := cache[nextToken]; exists {
			return nil, errors.New(errfmt(fmt.Sprintf("duplicate symbol: '%s'", symbol)))
		} else {
			tokens = append(tokens, nextToken)
			cache[nextToken] = true
		}
	}
	result := indexer{lang: l}
	if err := result.load(tokens); err != nil {
		return nil, err
	}
	return &result, nil
}

func tokenize(symbol string) (rune, error) {
	runes := []rune(symbol)
	if len(runes) != 1 {
		return unicode.ReplacementChar, errors.New(errfmt(fmt.Sprintf("wrong symbol: '%s'", symbol)))
	}
	return runes[0], nil
}

// extractTokens splits a user-provided alphabet into trimmed, non-empty,
// lowercased tokens, one per line.
func extractTokens(letters string) []string {
	return splitTokens(strings.ToLower(letters))
}

// extractEmbeddedTokens splits an embedded alphabet into trimmed, non-empty
// tokens, one per line, preserving case.
func extractEmbeddedTokens(letters string) []string {
	return splitTokens(letters)
}

// splitTokens splits letters by line, trims each line, and drops empty ones.
func splitTokens(letters string) []string {
	result := []string{}
	for _, line := range strings.Split(strings.ReplaceAll(letters, "\r\n", "\n"), "\n") {
		if trimmed, ok := trim(line); ok {
			result = append(result, trimmed)
		}
	}
	return result
}

func trim(input string) (result string, ok bool) {
	result = strings.TrimSpace(input)
	ok = len(result) > 0
	return
}

// InputError describes an input value that cannot be indexed or decoded.
type InputError struct {
	message string
	// Subject is the input fragment that caused the error.
	Subject string
}

// Error returns the formatted error message.
func (err InputError) Error() string {
	return err.message
}

func newInputError(message string, subj string) error {
	return InputError{message: message, Subject: subj}
}

func errfmt(message string) string {
	return fmt.Sprint("alphabet: ", message)
}
