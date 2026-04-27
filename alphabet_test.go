package alphabet_test

import (
	"testing"

	"github.com/iliadenisov/alphabet"
)

func TestLoader(t *testing.T) {
	dict, err := alphabet.New(alphabet.Lang("test"), "\n\na \nb\r\n c \r\n\nd\ne\u00A0\n\u2009f\r\n\u044F\r\n\n")
	if nil != err {
		t.Fatal(err)
	}
	t.Run("Indexer", func(t *testing.T) {
		testToken := func(token string, expIdx byte) {
			i, err := dict.Index(token)
			if nil != err {
				t.Error(err)
			} else if expIdx != i {
				t.Errorf("want index: %d, got %d", expIdx, i)
			}
		}
		testToken("a", 0)
		testToken("f", 5)
		testToken("\u044f", 6)
	})
}

func TestDefault(t *testing.T) {
	dict := alphabet.Latin()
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
}
