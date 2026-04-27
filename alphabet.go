// Package alphabet maps alphabet characters to byte indexes and back.
package alphabet

import (
	"embed"
	"errors"
	"fmt"
	"strings"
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

// NewLang returns a known Lang for code.
func NewLang(code string) (Lang, error) {
	switch code {
	case Langs.LangEn.Code():
		return Langs.LangEn, nil
	case Langs.LangRu.Code():
		return Langs.LangRu, nil
	default:
		return "", errors.New(errfmt(fmt.Sprintf("unexpected Lang code: %q", code)))
	}
}

type languages struct {
	// LangEn identifies the embedded English alphabet.
	LangEn Lang
	// LangRu identifies the embedded Russian alphabet.
	LangRu Lang
	// LangUnknown identifies an unsupported language code.
	LangUnknown Lang
}

// ByCode returns a known language for code or LangUnknown.
func (l languages) ByCode(code string) Lang {
	switch {
	case code == Langs.LangEn.Code():
		return Langs.LangEn
	case code == Langs.LangRu.Code():
		return Langs.LangRu
	}
	return Langs.LangUnknown
}

// Langs contains the languages supported by the embedded alphabets.
var Langs *languages
var embeddedCache map[Lang]Indexer

func init() {
	Langs = &languages{
		LangEn:      "en",
		LangRu:      "ru",
		LangUnknown: "unknown",
	}
	embeddedCache = loadEmbeddedCache(loadEmbedded)
}

func loadEmbeddedCache(loader func(Lang) (Indexer, error)) map[Lang]Indexer {
	cache := make(map[Lang]Indexer)
	for _, lang := range []Lang{Langs.LangEn, Langs.LangRu} {
		result, err := loader(lang)
		if nil != err {
			panic(err) // An embedded alphabet was removed or renamed.
		}
		cache[lang] = result
	}
	return cache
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
	s, ok := validate(symbol)
	if !ok {
		return MaxIndex + 1, newInputError(errfmt(fmt.Sprintf("invalid character='%s' of length=%d", symbol, len(symbol))), symbol)
	}
	t, err := tokenize(s)
	if nil != err {
		return 0, err
	}
	return i.tokenIndex(t)
}

func (i indexer) Encode(word string) ([]byte, error) {
	tokens := []rune(word)
	result := make([]byte, len(tokens))
	for idx, t := range tokens {
		ch, err := i.tokenIndex(t)
		if nil != err {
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
			return "", newInputError(errfmt(fmt.Sprintf("non-existing index: %d", idx)), string(idx))
		}
	}
	return string(result), nil
}

func (i indexer) Character(idx byte) (string, error) {
	if v, ok := i.decoder[idx]; ok {
		return string(v), nil
	} else {
		return "", newInputError(errfmt(fmt.Sprintf("non-existing index: %d", idx)), string(idx))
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
	result, err := new(l, extractTokens(alphabet))
	if nil != err {
		return nil, err
	}
	return result, nil
}

// LoadEmbedded returns an Indexer loaded from the embedded static alphabet for l.
func LoadEmbedded(l Lang) (Indexer, error) {
	if v, ok := embeddedCache[l]; ok {
		return v, nil
	}
	return loadEmbedded(l)
}

func loadEmbedded(l Lang) (Indexer, error) {
	locale := string(l)
	if !strings.HasSuffix(locale, localeSuffix) {
		locale += localeSuffix
	}
	bytes, err := static.ReadFile("static/" + locale)
	if nil != err {
		return nil, errors.New(errfmt("unsupported locale: " + locale))
	}
	return New(l, string(bytes))
}

// Embedded returns the cached embedded Indexer for lc.
func Embedded(lc Lang) Indexer {
	return embeddedCache[lc]
}

// Latin returns the cached embedded English Indexer.
func Latin() (result Indexer) {
	return Embedded(Langs.LangEn)
}

func new(l Lang, rawTokens []string) (*indexer, error) {
	tokens := []rune{}
	cache := make(map[rune]bool)
	for _, symbol := range rawTokens {
		if nextToken, err := tokenize(symbol); nil != err {
			return nil, err
		} else if _, exists := cache[nextToken]; exists {
			return nil, errors.New(errfmt(fmt.Sprintf("duplicate symbol: '%s'", symbol)))
		} else {
			tokens = append(tokens, nextToken)
			cache[nextToken] = true
		}
	}
	result := indexer{lang: l}
	if err := result.load(tokens); nil != err {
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

func extractTokens(letters string) (result []string) {
	result = []string{}
	raw := strings.Split(strings.ReplaceAll(strings.ToLower(letters), "\r\n", "\n"), "\n")
	for i := range raw {
		if trimmed, ok := validate(raw[i]); ok {
			result = append(result, trimmed)
		}
	}
	return
}

func validate(input string) (result string, ok bool) {
	result = strings.ToLower(strings.TrimSpace(input))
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
