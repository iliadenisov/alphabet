package alphabet_test

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/iliadenisov/alphabet"
)

func TestLanguageHelpers(t *testing.T) {
	supported := alphabet.SupportedLangs()
	if got, want := len(supported), 194; got != want {
		t.Fatalf("len(SupportedLangs()) = %d, want %d", got, want)
	}

	fieldLangs := supportedLangFields(t)
	if got, want := len(fieldLangs), len(supported); got != want {
		t.Fatalf("Langs has %d supported fields, want %d", got, want)
	}

	seen := make(map[alphabet.Lang]bool)
	for _, lang := range supported {
		t.Run(lang.Code(), func(t *testing.T) {
			if lang == alphabet.Langs.LangUnknown {
				t.Fatal("SupportedLangs contains LangUnknown")
			}
			if seen[lang] {
				t.Fatalf("SupportedLangs contains duplicate %q", lang)
			}
			seen[lang] = true

			if !fieldLangs[lang] {
				t.Fatalf("SupportedLangs contains %q, but Langs has no matching Lang* field", lang)
			}

			if got := lang.Code(); got != string(lang) {
				t.Fatalf("Code() = %q, want %q", got, string(lang))
			}

			fromCode, err := alphabet.NewLang(lang.Code())
			if nil != err {
				t.Fatalf("NewLang(%q) returned error: %v", lang.Code(), err)
			}
			if fromCode != lang {
				t.Fatalf("NewLang(%q) = %q, want %q", lang.Code(), fromCode, lang)
			}

			if got := alphabet.Langs.ByCode(lang.Code()); got != lang {
				t.Fatalf("ByCode(%q) = %q, want %q", lang.Code(), got, lang)
			}

			description := lang.Description()
			if description.Original == "" {
				t.Fatal("Description().Original is empty")
			}
			if description.English == "" {
				t.Fatal("Description().English is empty")
			}
		})
	}

	if got := alphabet.Langs.LangUk.Code(); got != "uk" {
		t.Fatalf("LangUk.Code() = %q, want uk", got)
	}
	ukDescription := alphabet.Langs.LangUk.Description()
	if ukDescription.Original != "українська" {
		t.Fatalf("LangUk.Description().Original = %q, want українська", ukDescription.Original)
	}
	if ukDescription.English != "Ukrainian" {
		t.Fatalf("LangUk.Description().English = %q, want Ukrainian", ukDescription.English)
	}

	if _, err := alphabet.NewLang("xx"); nil == err {
		t.Fatal("NewLang(\"xx\") succeeded, want error")
	}

	if got := alphabet.Langs.ByCode("xx"); got != alphabet.Langs.LangUnknown {
		t.Fatalf("ByCode(\"xx\") = %q, want %q", got, alphabet.Langs.LangUnknown)
	}
}

func TestNewNormalizesAndIndexesAlphabet(t *testing.T) {
	dict, err := alphabet.New(alphabet.Lang("test"), "\n\na \nb\r\n c \r\n\nd\ne\u00A0\n\u2009f\r\n\u044F\r\n\n")
	if nil != err {
		t.Fatal(err)
	}

	if got := dict.Lang(); got != alphabet.Lang("test") {
		t.Fatalf("Lang() = %q, want test", got)
	}
	if got := dict.Size(); got != 7 {
		t.Fatalf("Size() = %d, want 7", got)
	}

	assertIndex(t, dict, "a", 0)
	assertIndex(t, dict, "A", 0)
	assertIndex(t, dict, "f", 5)
	assertIndex(t, dict, "\u044f", 6)

	character, err := dict.Character(6)
	if nil != err {
		t.Fatalf("Character(6) returned error: %v", err)
	}
	if character != "\u044f" {
		t.Fatalf("Character(6) = %q, want я", character)
	}

	encoded, err := dict.Encode("abc")
	if nil != err {
		t.Fatalf("Encode(\"abc\") returned error: %v", err)
	}
	if want := []byte{0, 1, 2}; !reflect.DeepEqual(encoded, want) {
		t.Fatalf("Encode(\"abc\") = %v, want %v", encoded, want)
	}

	decoded, err := dict.Decode(encoded)
	if nil != err {
		t.Fatalf("Decode(%v) returned error: %v", encoded, err)
	}
	if decoded != "abc" {
		t.Fatalf("Decode(%v) = %q, want abc", encoded, decoded)
	}
}

func TestIndexerErrors(t *testing.T) {
	dict, err := alphabet.New(alphabet.Lang("test"), "a\nb\nc\n")
	if nil != err {
		t.Fatal(err)
	}

	if _, err := dict.Index(""); nil == err {
		t.Fatal("Index(\"\") succeeded, want error")
	} else {
		assertInputError(t, err, "")
	}

	if _, err := dict.Index("ab"); nil == err {
		t.Fatal("Index(\"ab\") succeeded, want error")
	}

	if _, err := dict.Index("z"); nil == err {
		t.Fatal("Index(\"z\") succeeded, want error")
	}

	if _, err := dict.Encode("az"); nil == err {
		t.Fatal("Encode(\"az\") succeeded, want error")
	} else {
		assertInputError(t, err, "z")
	}

	if _, err := dict.Decode([]byte{0, alphabet.MaxIndex + 1}); nil == err {
		t.Fatal("Decode with invalid index succeeded, want error")
	} else {
		assertInputError(t, err, fmt.Sprintf("%d", alphabet.MaxIndex+1))
	}

	if _, err := dict.Character(alphabet.MaxIndex + 1); nil == err {
		t.Fatal("Character with invalid index succeeded, want error")
	} else {
		assertInputError(t, err, fmt.Sprintf("%d", alphabet.MaxIndex+1))
	}
}

func TestNewErrors(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "duplicate symbol", source: "a\nA\n"},
		{name: "multi-rune symbol", source: "ab\n"},
		{name: "too large alphabet", source: makeAlphabet(int(alphabet.MaxIndex) + 1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := alphabet.New(alphabet.Lang("test"), tt.source); nil == err {
				t.Fatal("New succeeded, want error")
			}
		})
	}
}

func TestEmbeddedAlphabets(t *testing.T) {
	dict := alphabet.Latin()
	if nil == dict {
		t.Fatal("Latin() returned nil")
	}

	var expIdx byte = 0
	for c := 'a'; c <= 'z'; c++ {
		i, err := dict.Index(string(c))
		if nil != err {
			t.Error(err)
		} else if expIdx != i {
			t.Errorf("want index: %d, got %d", expIdx, i)
		}
		expIdx++
	}

	if got := alphabet.Embedded(alphabet.Langs.LangEn); got != dict {
		t.Fatal("Embedded(en) did not return the Latin indexer")
	}

	for _, lang := range alphabet.SupportedLangs() {
		t.Run(lang.Code(), func(t *testing.T) {
			dict, err := alphabet.LoadEmbedded(lang)
			if nil != err {
				t.Fatalf("LoadEmbedded(%q) returned error: %v", lang, err)
			}
			if got := alphabet.Embedded(lang); got != dict {
				t.Fatalf("Embedded(%q) did not return the cached indexer", lang)
			}
			if dict.Lang() != lang {
				t.Fatalf("Lang() = %q, want %q", dict.Lang(), lang)
			}
			if dict.Size() == 0 {
				t.Fatal("Size() = 0, want non-empty alphabet")
			}
			if dict.Size() > int(alphabet.MaxIndex) {
				t.Fatalf("Size() = %d, want <= %d", dict.Size(), alphabet.MaxIndex)
			}
			for i := 0; i < dict.Size(); i++ {
				character, err := dict.Character(byte(i))
				if nil != err {
					t.Fatalf("Character(%d) returned error: %v", i, err)
				}
				if got := len([]rune(character)); got != 1 {
					t.Fatalf("Character(%d) has %d runes, want 1", i, got)
				}
			}
		})
	}

	ru, err := alphabet.LoadEmbedded(alphabet.Langs.LangRu)
	if nil != err {
		t.Fatalf("LoadEmbedded(ru) returned error: %v", err)
	}
	if got := ru.Size(); got != 33 {
		t.Fatalf("Russian embedded size = %d, want 33", got)
	}
	assertIndex(t, ru, "\u044f", 32)

	uk, err := alphabet.LoadEmbedded(alphabet.Langs.LangUk)
	if nil != err {
		t.Fatalf("LoadEmbedded(uk) returned error: %v", err)
	}
	assertIndex(t, uk, "ґ", 4)
	assertIndex(t, uk, "ї", 12)
	assertIndex(t, uk, "ʼ", 33)

	tr, err := alphabet.LoadEmbedded(alphabet.Langs.LangTr)
	if nil != err {
		t.Fatalf("LoadEmbedded(tr) returned error: %v", err)
	}
	assertIndex(t, tr, "ç", 3)
	assertIndex(t, tr, "ı", 10)
	assertIndex(t, tr, "İ", 12)

	fromFile, err := alphabet.LoadEmbedded(alphabet.Lang("en.UTF-8"))
	if nil != err {
		t.Fatalf("LoadEmbedded(en.UTF-8) returned error: %v", err)
	}
	if got := fromFile.Lang(); got != alphabet.Lang("en.UTF-8") {
		t.Fatalf("Lang() = %q, want en.UTF-8", got)
	}
	if got := fromFile.Size(); got != 26 {
		t.Fatalf("Loaded en.UTF-8 size = %d, want 26", got)
	}

	if _, err := alphabet.LoadEmbedded(alphabet.Lang("missing")); nil == err {
		t.Fatal("LoadEmbedded(missing) succeeded, want error")
	}

	if got := alphabet.Embedded(alphabet.Lang("missing")); nil != got {
		t.Fatal("Embedded(missing) returned an indexer, want nil")
	}
}

func TestEmbeddedConcurrentAccess(t *testing.T) {
	langs := alphabet.SupportedLangs()

	const goroutines = 32
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for _, lang := range langs {
				loaded, err := alphabet.LoadEmbedded(lang)
				if err != nil {
					t.Errorf("LoadEmbedded(%q) returned error: %v", lang, err)
					return
				}
				if cached := alphabet.Embedded(lang); cached != loaded {
					t.Errorf("Embedded(%q) returned a different instance than LoadEmbedded", lang)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func assertIndex(t *testing.T, dict alphabet.Indexer, token string, expIdx byte) {
	t.Helper()

	i, err := dict.Index(token)
	if nil != err {
		t.Fatalf("Index(%q) returned error: %v", token, err)
	}
	if expIdx != i {
		t.Fatalf("Index(%q) = %d, want %d", token, i, expIdx)
	}
}

func assertInputError(t *testing.T, err error, subject string) {
	t.Helper()

	if got := err.Error(); got == "" {
		t.Fatal("Error() returned an empty message")
	}

	var inputErr alphabet.InputError
	if !errors.As(err, &inputErr) {
		t.Fatalf("error type = %T, want alphabet.InputError", err)
	}
	if inputErr.Subject != subject {
		t.Fatalf("InputError.Subject = %q, want %q", inputErr.Subject, subject)
	}
}

func makeAlphabet(size int) string {
	var b strings.Builder
	for i := 0; i < size; i++ {
		b.WriteRune(rune(0xE000 + i))
		b.WriteByte('\n')
	}
	return b.String()
}

func supportedLangFields(t *testing.T) map[alphabet.Lang]bool {
	t.Helper()

	value := reflect.ValueOf(alphabet.Langs).Elem()
	result := make(map[alphabet.Lang]bool)
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		lang := value.Field(i).Interface().(alphabet.Lang)
		if field.Name == "LangUnknown" {
			if lang != alphabet.Langs.LangUnknown {
				t.Fatalf("LangUnknown = %q, want %q", lang, alphabet.Langs.LangUnknown)
			}
			continue
		}
		if lang == "" {
			t.Fatalf("%s is empty", field.Name)
		}
		result[lang] = true
	}
	return result
}
