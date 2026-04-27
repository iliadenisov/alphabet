# Compact Alphabet

Module maps alphabet characters to compact byte indexes and decodes those
indexes back to text.

The package ships with embedded English and Russian alphabets and also supports
custom alphabets loaded from a line-based string.

## Installation

```sh
go get github.com/iliadenisov/alphabet
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/iliadenisov/alphabet"
)

func main() {
	latin := alphabet.Latin()

	encoded, err := latin.Encode("hello")
	if err != nil {
		panic(err)
	}

	decoded, err := latin.Decode(encoded)
	if err != nil {
		panic(err)
	}

	fmt.Println(encoded)
	fmt.Println(decoded)
}
```

## Embedded Alphabets

Use `Latin` for the cached English alphabet:

```go
latin := alphabet.Latin()
index, err := latin.Index("z")
```

Use `LoadEmbedded` for any embedded alphabet:

```go
russian, err := alphabet.LoadEmbedded(alphabet.Langs.LangRu)
if err != nil {
	panic(err)
}

index, err := russian.Index("я")
```

The embedded language constants are:

- `alphabet.Langs.LangEn`
- `alphabet.Langs.LangRu`
- `alphabet.Langs.LangUnknown`

## Custom Alphabets

Custom alphabets are line-based. Empty lines are ignored, tokens are trimmed,
and tokens are lowercased before indexing.

```go
dict, err := alphabet.New(alphabet.Lang("custom"), `
a
b
c
`)
if err != nil {
	panic(err)
}

index, err := dict.Index("A") // 0
```

Each token must be exactly one rune, and duplicate tokens are rejected.

## Encoding and Decoding

`Index` normalizes its input by trimming whitespace and lowercasing it.

`Encode` processes the input string rune by rune as-is. If callers need
case-insensitive encoding, they should normalize the string before calling
`Encode`.

```go
encoded, err := dict.Encode("abc")
decoded, err := dict.Decode(encoded)
```

## Errors

Indexing and decoding failures may return `InputError`. Use `errors.As` to
inspect the input fragment that caused the failure.

```go
var inputErr alphabet.InputError
if errors.As(err, &inputErr) {
	fmt.Println(inputErr.Subject)
}
```
