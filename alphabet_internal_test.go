package alphabet

import (
	"reflect"
	"testing"
	"unicode"
)

func TestPrivateHelpers(t *testing.T) {
	gotRune, err := tokenize("я")
	if err != nil {
		t.Fatalf("tokenize(\"я\") returned error: %v", err)
	}
	if gotRune != 'я' {
		t.Fatalf("tokenize(\"я\") = %q, want я", gotRune)
	}

	gotRune, err = tokenize("")
	if err == nil {
		t.Fatal("tokenize(\"\") succeeded, want error")
	}
	if gotRune != unicode.ReplacementChar {
		t.Fatalf("tokenize(\"\") = %q, want unicode.ReplacementChar", gotRune)
	}

	tokens := extractTokens(" A \r\n\n b \n")
	if want := []string{"a", "b"}; !reflect.DeepEqual(tokens, want) {
		t.Fatalf("extractTokens returned %v, want %v", tokens, want)
	}

	embedded := extractEmbeddedTokens(" A \nb\n")
	if want := []string{"A", "b"}; !reflect.DeepEqual(embedded, want) {
		t.Fatalf("extractEmbeddedTokens returned %v, want %v", embedded, want)
	}

	if got := errfmt("message"); got != "alphabet: message" {
		t.Fatalf("errfmt(\"message\") = %q, want alphabet: message", got)
	}
}
