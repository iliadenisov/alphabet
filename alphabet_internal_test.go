package alphabet

import (
	"errors"
	"reflect"
	"testing"
	"unicode"
)

func TestLoadEmbeddedCachePanicsOnLoaderError(t *testing.T) {
	want := errors.New("load failed")

	defer func() {
		got := recover()
		if nil == got {
			t.Fatal("loadEmbeddedCache did not panic")
		}
		gotErr, ok := got.(error)
		if !ok {
			t.Fatalf("panic value = %T, want error", got)
		}
		if !errors.Is(gotErr, want) {
			t.Fatalf("panic error = %v, want %v", gotErr, want)
		}
	}()

	loadEmbeddedCache(func(Lang) (Indexer, error) {
		return nil, want
	})
}

func TestPrivateHelpers(t *testing.T) {
	token, ok := validate(" A ")
	if !ok {
		t.Fatal("validate(\" A \") returned ok=false")
	}
	if token != "a" {
		t.Fatalf("validate(\" A \") = %q, want a", token)
	}

	token, ok = validate("\t")
	if ok {
		t.Fatal("validate(\"\\t\") returned ok=true")
	}
	if token != "" {
		t.Fatalf("validate(\"\\t\") = %q, want empty string", token)
	}

	gotRune, err := tokenize("\u044f")
	if nil != err {
		t.Fatalf("tokenize(\"я\") returned error: %v", err)
	}
	if gotRune != '\u044f' {
		t.Fatalf("tokenize(\"я\") = %q, want я", gotRune)
	}

	gotRune, err = tokenize("")
	if nil == err {
		t.Fatal("tokenize(\"\") succeeded, want error")
	}
	if gotRune != unicode.ReplacementChar {
		t.Fatalf("tokenize(\"\") = %q, want unicode.ReplacementChar", gotRune)
	}

	tokens := extractTokens(" A \r\n\n b\u00A0\n")
	if want := []string{"a", "b"}; !reflect.DeepEqual(tokens, want) {
		t.Fatalf("extractTokens returned %v, want %v", tokens, want)
	}

	if got := errfmt("message"); got != "alphabet: message" {
		t.Fatalf("errfmt(\"message\") = %q, want alphabet: message", got)
	}
}
