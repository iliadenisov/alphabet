# Compact Alphabet

Module maps alphabet characters to compact byte indexes and decodes those
indexes back to text.

The package ships with embedded alphabets for 194 CLDR base languages and also
supports custom alphabets loaded from a line-based string.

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

Use `LoadEmbedded` or `Embedded` with the typed language constants in `Langs`:

```go
ukrainian := alphabet.Embedded(alphabet.Langs.LangUk)
index, err := ukrainian.Index("я")
```

Embedded alphabets are parsed on first use and cached, so repeated calls for the
same language return the same indexer. `Embedded` returns `nil` for a language
without an embedded alphabet; use `LoadEmbedded` to get an explicit error
instead.

Every embedded language has a `Langs.Lang*` field and a `LangDescription`:

```go
desc := alphabet.Langs.LangUk.Description()
fmt.Println(desc.Original) // українська
fmt.Println(desc.English)  // Ukrainian
```

Use `SupportedLangs` to iterate over embedded languages:

```go
for _, lang := range alphabet.SupportedLangs() {
	fmt.Println(lang.Code(), lang.Description().English)
}
```

The embedded alphabet data comes from CLDR 48.2.0 `cldr-misc-full`
`exemplarCharacters`. Language descriptions come from CLDR 48.2.0
`cldr-localenames-full`.

Only base language codes without regions or script variants are embedded. A CLDR
language is included only when its exemplar set is non-empty, has at most 63
tokens, and every token is exactly one rune. Languages such as `th`, `ja`, `zh`,
`vi`, `ko`, `km`, `fil`, `nl`, `uz`, `be`, `cs`, `hr`, `hu`, and `sk` are
excluded because their base CLDR exemplar sets exceed those limits or contain
multi-rune letters.

Supported language codes:

```text
aa af ak an apc ar asa ast az ba bal bew bez bg bgc bgn bho bm bqi bua ca ccp ceb cgg ckb cop cv da dav de dje dv dyo dz ebu el en eo es et eu fa ff fi fo fr frr fur ga gaa gd gl gsw guz gv haw he hnj hy ia id ie io is it jbo jmc jv ka kaa kab kam kde kgp khq ki kk kl kln ks ksb ksh ku kw ky lag lb lij lld lmo lo lrc lt ltg luo luy lv mdf mer mfe mg mgh mhn mic mk mn ms mua mus my myv mzn naq nb nd nds nn no nqo nr nso ny nyn oc om pap pi pis pl prg ps pt raj rhg rif rm rn ro rof ru rw rwk saq sat sbp sc scn sdh se seh ses sg shn skr sl sma smj smn sms sn so sr ss ssy st su sv szl ta teo tg tk tn tok tpi tr ts tt twq tyv uk ur ve vec vo vun wa wae wbp wo xh xog yrl za
```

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

`Index` trims its input and first checks the exact token. If the exact token is
not present, it retries with the lowercased token. This keeps embedded CLDR
tokens such as Turkish `İ` addressable while preserving case-insensitive lookup
for lowercase alphabets.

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
