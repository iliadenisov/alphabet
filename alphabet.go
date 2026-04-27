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
	if nil != err {
		return 0, err
	}
	if index, err := i.tokenIndex(t); nil == err {
		return index, nil
	}
	s = strings.ToLower(s)
	t, err = tokenize(s)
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
	return new(l, extractEmbeddedTokens(string(bytes)))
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

func extractEmbeddedTokens(letters string) (result []string) {
	result = []string{}
	raw := strings.Split(strings.ReplaceAll(letters, "\r\n", "\n"), "\n")
	for i := range raw {
		if trimmed, ok := trim(raw[i]); ok {
			result = append(result, trimmed)
		}
	}
	return
}

func validate(input string) (result string, ok bool) {
	result, ok = trim(input)
	result = strings.ToLower(result)
	return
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
