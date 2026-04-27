package alphabet

import (
	"embed"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

type Indexer interface {
	// Lang returns name of the language
	Lang() Lang
	// Size returns alphabet size
	Size() int
	// Character returns alphabet's character by its index, or error when index if out of alphabet size
	Character(idx byte) (string, error)
	// Index returns character's index, or error when character is not present in alphabet
	Index(letter string) (byte, error)

	// Encode returns indexes from string s, or error when any character cannot be indexed
	Encode(s string) ([]byte, error)
	// Decode returns string from indexes i, or error when indexes cannot be found in alphabet
	Decode(i []byte) (string, error)
}

type Lang string

func (l Lang) Code() string {
	return string(l)
}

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
	LangEn      Lang
	LangRu      Lang
	LangUnknown Lang
}

func (l languages) ByCode(code string) Lang {
	switch {
	case code == Langs.LangEn.Code():
		return Langs.LangEn
	case code == Langs.LangRu.Code():
		return Langs.LangRu
	}
	return Langs.LangUnknown
}

var Langs *languages
var embeddedCache map[Lang]Indexer

func init() {
	Langs = &languages{
		LangEn:      "en",
		LangRu:      "ru",
		LangUnknown: "unknown",
	}
	embeddedCache = make(map[Lang]Indexer)
	loader := func(lc Lang) Indexer {
		result, err := LoadEmbedded(lc)
		if nil != err {
			panic(err) // in case someone decided to delete static alphabet
		}
		return result
	}
	embeddedCache[Langs.LangEn] = loader(Langs.LangEn)
	embeddedCache[Langs.LangRu] = loader(Langs.LangRu)
}

const (
	// max alpbabet length is 63 symbols using 6 less significant bits
	MaxIndex     byte   = 0b00111111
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

// TODO: test func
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
		if index > int(MaxIndex) {
			return errors.New(errfmt(fmt.Sprintf("source is too large: token '%s' index %d > %d", string(t), index, MaxIndex)))
		}
		i.encoder[t] = byte(index)
		i.decoder[byte(index)] = t
	}
	return nil
}

func New(l Lang, alphabet string) (Indexer, error) {
	result, err := new(l, extractTokens(alphabet))
	if nil != err {
		return nil, err
	}
	return result, nil
}

func LoadEmbedded(l Lang) (Indexer, error) {
	if v, ok := embeddedCache[l]; ok {
		return v, nil
	}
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

func Embedded(lc Lang) Indexer {
	return embeddedCache[lc]
}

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
		// trimmed, ok := validate(raw[i])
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

type InputError struct {
	message string
	Subject string
}

func (err InputError) Error() string {
	return err.message
}

func newInputError(message string, subj string) error {
	return InputError{message: message, Subject: subj}
}

func errfmt(message string) string {
	return fmt.Sprint("alphabet: ", message)
}
