// Code generated from CLDR 48.2.0. DO NOT EDIT BY HAND.

package alphabet

import (
	"errors"
	"fmt"
)

// langDescription describes a supported language.
type langDescription struct {
	// Original is the language name in that language when CLDR provides it.
	Original string
	// English is the language name in English.
	English string
}

// Description returns l's language description.
func (l Lang) Description() langDescription {
	if description, ok := langDescriptions[l]; ok {
		return description
	}
	return langDescription{Original: l.Code(), English: l.Code()}
}

// NewLang returns a known Lang for code.
func NewLang(code string) (Lang, error) {
	if lang, ok := langByCode[code]; ok {
		return lang, nil
	}
	return "", errors.New(errfmt(fmt.Sprintf("unexpected Lang code: %q", code)))
}

type languages struct {
	LangAa  Lang
	LangAf  Lang
	LangAk  Lang
	LangAn  Lang
	LangApc Lang
	LangAr  Lang
	LangAsa Lang
	LangAst Lang
	LangAz  Lang
	LangBa  Lang
	LangBal Lang
	LangBew Lang
	LangBez Lang
	LangBg  Lang
	LangBgc Lang
	LangBgn Lang
	LangBho Lang
	LangBm  Lang
	LangBqi Lang
	LangBua Lang
	LangCa  Lang
	LangCcp Lang
	LangCeb Lang
	LangCgg Lang
	LangCkb Lang
	LangCop Lang
	LangCv  Lang
	LangDa  Lang
	LangDav Lang
	LangDe  Lang
	LangDje Lang
	LangDv  Lang
	LangDyo Lang
	LangDz  Lang
	LangEbu Lang
	LangEl  Lang
	LangEn  Lang
	LangEo  Lang
	LangEs  Lang
	LangEt  Lang
	LangEu  Lang
	LangFa  Lang
	LangFf  Lang
	LangFi  Lang
	LangFo  Lang
	LangFr  Lang
	LangFrr Lang
	LangFur Lang
	LangGa  Lang
	LangGaa Lang
	LangGd  Lang
	LangGl  Lang
	LangGsw Lang
	LangGuz Lang
	LangGv  Lang
	LangHaw Lang
	LangHe  Lang
	LangHnj Lang
	LangHy  Lang
	LangIa  Lang
	LangId  Lang
	LangIe  Lang
	LangIo  Lang
	LangIs  Lang
	LangIt  Lang
	LangJbo Lang
	LangJmc Lang
	LangJv  Lang
	LangKa  Lang
	LangKaa Lang
	LangKab Lang
	LangKam Lang
	LangKde Lang
	LangKgp Lang
	LangKhq Lang
	LangKi  Lang
	LangKk  Lang
	LangKl  Lang
	LangKln Lang
	LangKs  Lang
	LangKsb Lang
	LangKsh Lang
	LangKu  Lang
	LangKw  Lang
	LangKy  Lang
	LangLag Lang
	LangLb  Lang
	LangLij Lang
	LangLld Lang
	LangLmo Lang
	LangLo  Lang
	LangLrc Lang
	LangLt  Lang
	LangLtg Lang
	LangLuo Lang
	LangLuy Lang
	LangLv  Lang
	LangMdf Lang
	LangMer Lang
	LangMfe Lang
	LangMg  Lang
	LangMgh Lang
	LangMhn Lang
	LangMic Lang
	LangMk  Lang
	LangMn  Lang
	LangMs  Lang
	LangMua Lang
	LangMus Lang
	LangMy  Lang
	LangMyv Lang
	LangMzn Lang
	LangNaq Lang
	LangNb  Lang
	LangNd  Lang
	LangNds Lang
	LangNn  Lang
	LangNo  Lang
	LangNqo Lang
	LangNr  Lang
	LangNso Lang
	LangNy  Lang
	LangNyn Lang
	LangOc  Lang
	LangOm  Lang
	LangPap Lang
	LangPi  Lang
	LangPis Lang
	LangPl  Lang
	LangPrg Lang
	LangPs  Lang
	LangPt  Lang
	LangRaj Lang
	LangRhg Lang
	LangRif Lang
	LangRm  Lang
	LangRn  Lang
	LangRo  Lang
	LangRof Lang
	LangRu  Lang
	LangRw  Lang
	LangRwk Lang
	LangSaq Lang
	LangSat Lang
	LangSbp Lang
	LangSc  Lang
	LangScn Lang
	LangSdh Lang
	LangSe  Lang
	LangSeh Lang
	LangSes Lang
	LangSg  Lang
	LangShn Lang
	LangSkr Lang
	LangSl  Lang
	LangSma Lang
	LangSmj Lang
	LangSmn Lang
	LangSms Lang
	LangSn  Lang
	LangSo  Lang
	LangSr  Lang
	LangSs  Lang
	LangSsy Lang
	LangSt  Lang
	LangSu  Lang
	LangSv  Lang
	LangSzl Lang
	LangTa  Lang
	LangTeo Lang
	LangTg  Lang
	LangTk  Lang
	LangTn  Lang
	LangTok Lang
	LangTpi Lang
	LangTr  Lang
	LangTs  Lang
	LangTt  Lang
	LangTwq Lang
	LangTyv Lang
	LangUk  Lang
	LangUr  Lang
	LangVe  Lang
	LangVec Lang
	LangVo  Lang
	LangVun Lang
	LangWa  Lang
	LangWae Lang
	LangWbp Lang
	LangWo  Lang
	LangXh  Lang
	LangXog Lang
	LangYrl Lang
	LangZa  Lang
	// LangUnknown identifies an unsupported language code.
	LangUnknown Lang
}

// ByCode returns a known language for code or LangUnknown.
func (l languages) ByCode(code string) Lang {
	if lang, ok := langByCode[code]; ok {
		return lang
	}
	return l.LangUnknown
}

// Langs contains the languages supported by the embedded alphabets.
var Langs *languages

var (
	embeddedCache    map[Lang]Indexer
	langByCode       map[string]Lang
	langDescriptions map[Lang]langDescription
	supportedLangs   []Lang
)

type languageDefinition struct {
	code        string
	description langDescription
	assign      func(*languages, Lang)
}

var languageDefinitions = []languageDefinition{
	{code: "aa", description: langDescription{Original: "Afar", English: "Afar"}, assign: func(l *languages, lang Lang) { l.LangAa = lang }},
	{code: "af", description: langDescription{Original: "Afrikaans", English: "Afrikaans"}, assign: func(l *languages, lang Lang) { l.LangAf = lang }},
	{code: "ak", description: langDescription{Original: "Akan", English: "Akan"}, assign: func(l *languages, lang Lang) { l.LangAk = lang }},
	{code: "an", description: langDescription{Original: "aragon\u00e9s", English: "Aragonese"}, assign: func(l *languages, lang Lang) { l.LangAn = lang }},
	{code: "apc", description: langDescription{Original: "\u0627\u0644\u0639\u0627\u0645\u064a\u0629", English: "North Levantine Arabic"}, assign: func(l *languages, lang Lang) { l.LangApc = lang }},
	{code: "ar", description: langDescription{Original: "\u0627\u0644\u0639\u0631\u0628\u064a\u0629", English: "Arabic"}, assign: func(l *languages, lang Lang) { l.LangAr = lang }},
	{code: "asa", description: langDescription{Original: "Kipare", English: "Asu"}, assign: func(l *languages, lang Lang) { l.LangAsa = lang }},
	{code: "ast", description: langDescription{Original: "asturianu", English: "Asturian"}, assign: func(l *languages, lang Lang) { l.LangAst = lang }},
	{code: "az", description: langDescription{Original: "az\u0259rbaycan", English: "Azerbaijani"}, assign: func(l *languages, lang Lang) { l.LangAz = lang }},
	{code: "ba", description: langDescription{Original: "\u0431\u0430\u0448\u04a1\u043e\u0440\u0442", English: "Bashkir"}, assign: func(l *languages, lang Lang) { l.LangBa = lang }},
	{code: "bal", description: langDescription{Original: "\u0628\u0644\u06c6\u0686\u06cc", English: "Baluchi"}, assign: func(l *languages, lang Lang) { l.LangBal = lang }},
	{code: "bew", description: langDescription{Original: "Betawi", English: "Betawi"}, assign: func(l *languages, lang Lang) { l.LangBew = lang }},
	{code: "bez", description: langDescription{Original: "Hibena", English: "Bena"}, assign: func(l *languages, lang Lang) { l.LangBez = lang }},
	{code: "bg", description: langDescription{Original: "\u0431\u044a\u043b\u0433\u0430\u0440\u0441\u043a\u0438", English: "Bulgarian"}, assign: func(l *languages, lang Lang) { l.LangBg = lang }},
	{code: "bgc", description: langDescription{Original: "\u0939\u0930\u093f\u092f\u093e\u0923\u0935\u0940", English: "Haryanvi"}, assign: func(l *languages, lang Lang) { l.LangBgc = lang }},
	{code: "bgn", description: langDescription{Original: "\u0628\u0644\u0648\u0686\u06cc (\u0631\u062e\u0634\u0627\u0646\u06cc)", English: "Western Balochi"}, assign: func(l *languages, lang Lang) { l.LangBgn = lang }},
	{code: "bho", description: langDescription{Original: "\u092d\u094b\u091c\u092a\u0941\u0930\u0940", English: "Bhojpuri"}, assign: func(l *languages, lang Lang) { l.LangBho = lang }},
	{code: "bm", description: langDescription{Original: "bamanakan", English: "Bambara"}, assign: func(l *languages, lang Lang) { l.LangBm = lang }},
	{code: "bqi", description: langDescription{Original: "Bakhtiari", English: "Bakhtiari"}, assign: func(l *languages, lang Lang) { l.LangBqi = lang }},
	{code: "bua", description: langDescription{Original: "\u0431\u0443\u0440\u044f\u0430\u0434", English: "Buriat"}, assign: func(l *languages, lang Lang) { l.LangBua = lang }},
	{code: "ca", description: langDescription{Original: "catal\u00e0", English: "Catalan"}, assign: func(l *languages, lang Lang) { l.LangCa = lang }},
	{code: "ccp", description: langDescription{Original: "\U0001110c\U0001110b\U00011134\U0001111f\U00011133\U00011126", English: "Chakma"}, assign: func(l *languages, lang Lang) { l.LangCcp = lang }},
	{code: "ceb", description: langDescription{Original: "Cebuano", English: "Cebuano"}, assign: func(l *languages, lang Lang) { l.LangCeb = lang }},
	{code: "cgg", description: langDescription{Original: "Rukiga", English: "Chiga"}, assign: func(l *languages, lang Lang) { l.LangCgg = lang }},
	{code: "ckb", description: langDescription{Original: "\u06a9\u0648\u0631\u062f\u06cc\u06cc \u0646\u0627\u0648\u06d5\u0646\u062f\u06cc", English: "Central Kurdish"}, assign: func(l *languages, lang Lang) { l.LangCkb = lang }},
	{code: "cop", description: langDescription{Original: "Coptic", English: "Coptic"}, assign: func(l *languages, lang Lang) { l.LangCop = lang }},
	{code: "cv", description: langDescription{Original: "\u0447\u04d1\u0432\u0430\u0448 \u0447\u04d7\u043b\u0445\u0438", English: "Chuvash"}, assign: func(l *languages, lang Lang) { l.LangCv = lang }},
	{code: "da", description: langDescription{Original: "dansk", English: "Danish"}, assign: func(l *languages, lang Lang) { l.LangDa = lang }},
	{code: "dav", description: langDescription{Original: "Kitaita", English: "Taita"}, assign: func(l *languages, lang Lang) { l.LangDav = lang }},
	{code: "de", description: langDescription{Original: "Deutsch", English: "German"}, assign: func(l *languages, lang Lang) { l.LangDe = lang }},
	{code: "dje", description: langDescription{Original: "Zarmaciine", English: "Zarma"}, assign: func(l *languages, lang Lang) { l.LangDje = lang }},
	{code: "dv", description: langDescription{Original: "Divehi", English: "Divehi"}, assign: func(l *languages, lang Lang) { l.LangDv = lang }},
	{code: "dyo", description: langDescription{Original: "joola", English: "Jola-Fonyi"}, assign: func(l *languages, lang Lang) { l.LangDyo = lang }},
	{code: "dz", description: langDescription{Original: "\u0f62\u0fab\u0f7c\u0f44\u0f0b\u0f41", English: "Dzongkha"}, assign: func(l *languages, lang Lang) { l.LangDz = lang }},
	{code: "ebu", description: langDescription{Original: "K\u0129embu", English: "Embu"}, assign: func(l *languages, lang Lang) { l.LangEbu = lang }},
	{code: "el", description: langDescription{Original: "\u0395\u03bb\u03bb\u03b7\u03bd\u03b9\u03ba\u03ac", English: "Greek"}, assign: func(l *languages, lang Lang) { l.LangEl = lang }},
	{code: "en", description: langDescription{Original: "English", English: "English"}, assign: func(l *languages, lang Lang) { l.LangEn = lang }},
	{code: "eo", description: langDescription{Original: "Esperanto", English: "Esperanto"}, assign: func(l *languages, lang Lang) { l.LangEo = lang }},
	{code: "es", description: langDescription{Original: "espa\u00f1ol", English: "Spanish"}, assign: func(l *languages, lang Lang) { l.LangEs = lang }},
	{code: "et", description: langDescription{Original: "eesti", English: "Estonian"}, assign: func(l *languages, lang Lang) { l.LangEt = lang }},
	{code: "eu", description: langDescription{Original: "euskara", English: "Basque"}, assign: func(l *languages, lang Lang) { l.LangEu = lang }},
	{code: "fa", description: langDescription{Original: "\u0641\u0627\u0631\u0633\u06cc", English: "Persian"}, assign: func(l *languages, lang Lang) { l.LangFa = lang }},
	{code: "ff", description: langDescription{Original: "Pulaar", English: "Fula"}, assign: func(l *languages, lang Lang) { l.LangFf = lang }},
	{code: "fi", description: langDescription{Original: "suomi", English: "Finnish"}, assign: func(l *languages, lang Lang) { l.LangFi = lang }},
	{code: "fo", description: langDescription{Original: "f\u00f8royskt", English: "Faroese"}, assign: func(l *languages, lang Lang) { l.LangFo = lang }},
	{code: "fr", description: langDescription{Original: "fran\u00e7ais", English: "French"}, assign: func(l *languages, lang Lang) { l.LangFr = lang }},
	{code: "frr", description: langDescription{Original: "Nordfriisk", English: "Northern Frisian"}, assign: func(l *languages, lang Lang) { l.LangFrr = lang }},
	{code: "fur", description: langDescription{Original: "furlan", English: "Friulian"}, assign: func(l *languages, lang Lang) { l.LangFur = lang }},
	{code: "ga", description: langDescription{Original: "Gaeilge", English: "Irish"}, assign: func(l *languages, lang Lang) { l.LangGa = lang }},
	{code: "gaa", description: langDescription{Original: "G\u00e3", English: "Ga"}, assign: func(l *languages, lang Lang) { l.LangGaa = lang }},
	{code: "gd", description: langDescription{Original: "G\u00e0idhlig", English: "Scottish Gaelic"}, assign: func(l *languages, lang Lang) { l.LangGd = lang }},
	{code: "gl", description: langDescription{Original: "galego", English: "Galician"}, assign: func(l *languages, lang Lang) { l.LangGl = lang }},
	{code: "gsw", description: langDescription{Original: "Schwiizert\u00fc\u00fctsch", English: "Swiss German"}, assign: func(l *languages, lang Lang) { l.LangGsw = lang }},
	{code: "guz", description: langDescription{Original: "Ekegusii", English: "Gusii"}, assign: func(l *languages, lang Lang) { l.LangGuz = lang }},
	{code: "gv", description: langDescription{Original: "Gaelg", English: "Manx"}, assign: func(l *languages, lang Lang) { l.LangGv = lang }},
	{code: "haw", description: langDescription{Original: "\u02bb\u014clelo Hawai\u02bbi", English: "Hawaiian"}, assign: func(l *languages, lang Lang) { l.LangHaw = lang }},
	{code: "he", description: langDescription{Original: "\u05e2\u05d1\u05e8\u05d9\u05ea", English: "Hebrew"}, assign: func(l *languages, lang Lang) { l.LangHe = lang }},
	{code: "hnj", description: langDescription{Original: "\U0001e100\U0001e104\U0001e130\U0001e129\U0001e10d\U0001e11c\U0001e130", English: "Hmong Njua"}, assign: func(l *languages, lang Lang) { l.LangHnj = lang }},
	{code: "hy", description: langDescription{Original: "\u0570\u0561\u0575\u0565\u0580\u0565\u0576", English: "Armenian"}, assign: func(l *languages, lang Lang) { l.LangHy = lang }},
	{code: "ia", description: langDescription{Original: "interlingua", English: "Interlingua"}, assign: func(l *languages, lang Lang) { l.LangIa = lang }},
	{code: "id", description: langDescription{Original: "Indonesia", English: "Indonesian"}, assign: func(l *languages, lang Lang) { l.LangId = lang }},
	{code: "ie", description: langDescription{Original: "Interlingue", English: "Interlingue"}, assign: func(l *languages, lang Lang) { l.LangIe = lang }},
	{code: "io", description: langDescription{Original: "Ido", English: "Ido"}, assign: func(l *languages, lang Lang) { l.LangIo = lang }},
	{code: "is", description: langDescription{Original: "\u00edslenska", English: "Icelandic"}, assign: func(l *languages, lang Lang) { l.LangIs = lang }},
	{code: "it", description: langDescription{Original: "italiano", English: "Italian"}, assign: func(l *languages, lang Lang) { l.LangIt = lang }},
	{code: "jbo", description: langDescription{Original: "la .lojban.", English: "Lojban"}, assign: func(l *languages, lang Lang) { l.LangJbo = lang }},
	{code: "jmc", description: langDescription{Original: "Kimachame", English: "Machame"}, assign: func(l *languages, lang Lang) { l.LangJmc = lang }},
	{code: "jv", description: langDescription{Original: "Jawa", English: "Javanese"}, assign: func(l *languages, lang Lang) { l.LangJv = lang }},
	{code: "ka", description: langDescription{Original: "\u10e5\u10d0\u10e0\u10d7\u10e3\u10da\u10d8", English: "Georgian"}, assign: func(l *languages, lang Lang) { l.LangKa = lang }},
	{code: "kaa", description: langDescription{Original: "\u049b\u0430\u0440\u0430\u049b\u0430\u043b\u043f\u0430\u049b\u0448\u0430", English: "Kara-Kalpak"}, assign: func(l *languages, lang Lang) { l.LangKaa = lang }},
	{code: "kab", description: langDescription{Original: "Taqbaylit", English: "Kabyle"}, assign: func(l *languages, lang Lang) { l.LangKab = lang }},
	{code: "kam", description: langDescription{Original: "Kikamba", English: "Kamba"}, assign: func(l *languages, lang Lang) { l.LangKam = lang }},
	{code: "kde", description: langDescription{Original: "Chimakonde", English: "Makonde"}, assign: func(l *languages, lang Lang) { l.LangKde = lang }},
	{code: "kgp", description: langDescription{Original: "kanhg\u00e1g", English: "Kaingang"}, assign: func(l *languages, lang Lang) { l.LangKgp = lang }},
	{code: "khq", description: langDescription{Original: "Koyra ciini", English: "Koyra Chiini"}, assign: func(l *languages, lang Lang) { l.LangKhq = lang }},
	{code: "ki", description: langDescription{Original: "Gikuyu", English: "Kikuyu"}, assign: func(l *languages, lang Lang) { l.LangKi = lang }},
	{code: "kk", description: langDescription{Original: "\u049b\u0430\u0437\u0430\u049b \u0442\u0456\u043b\u0456", English: "Kazakh"}, assign: func(l *languages, lang Lang) { l.LangKk = lang }},
	{code: "kl", description: langDescription{Original: "kalaallisut", English: "Kalaallisut"}, assign: func(l *languages, lang Lang) { l.LangKl = lang }},
	{code: "kln", description: langDescription{Original: "Kalenjin", English: "Kalenjin"}, assign: func(l *languages, lang Lang) { l.LangKln = lang }},
	{code: "ks", description: langDescription{Original: "\u06a9\u0672\u0634\u064f\u0631", English: "Kashmiri"}, assign: func(l *languages, lang Lang) { l.LangKs = lang }},
	{code: "ksb", description: langDescription{Original: "Kishambaa", English: "Shambala"}, assign: func(l *languages, lang Lang) { l.LangKsb = lang }},
	{code: "ksh", description: langDescription{Original: "K\u00f6lsch", English: "Colognian"}, assign: func(l *languages, lang Lang) { l.LangKsh = lang }},
	{code: "ku", description: langDescription{Original: "kurd\u00ee (kurmanc\u00ee)", English: "Kurdish"}, assign: func(l *languages, lang Lang) { l.LangKu = lang }},
	{code: "kw", description: langDescription{Original: "kernewek", English: "Cornish"}, assign: func(l *languages, lang Lang) { l.LangKw = lang }},
	{code: "ky", description: langDescription{Original: "\u043a\u044b\u0440\u0433\u044b\u0437\u0447\u0430", English: "Kyrgyz"}, assign: func(l *languages, lang Lang) { l.LangKy = lang }},
	{code: "lag", description: langDescription{Original: "K\u0268laangi", English: "Langi"}, assign: func(l *languages, lang Lang) { l.LangLag = lang }},
	{code: "lb", description: langDescription{Original: "L\u00ebtzebuergesch", English: "Luxembourgish"}, assign: func(l *languages, lang Lang) { l.LangLb = lang }},
	{code: "lij", description: langDescription{Original: "ligure", English: "Ligurian"}, assign: func(l *languages, lang Lang) { l.LangLij = lang }},
	{code: "lld", description: langDescription{Original: "ladin", English: "Ladin"}, assign: func(l *languages, lang Lang) { l.LangLld = lang }},
	{code: "lmo", description: langDescription{Original: "Lombard", English: "Lombard"}, assign: func(l *languages, lang Lang) { l.LangLmo = lang }},
	{code: "lo", description: langDescription{Original: "\u0ea5\u0eb2\u0ea7", English: "Lao"}, assign: func(l *languages, lang Lang) { l.LangLo = lang }},
	{code: "lrc", description: langDescription{Original: "\u0644\u06ca\u0631\u06cc \u0634\u0648\u0645\u0627\u0644\u06cc", English: "Northern Luri"}, assign: func(l *languages, lang Lang) { l.LangLrc = lang }},
	{code: "lt", description: langDescription{Original: "lietuvi\u0173", English: "Lithuanian"}, assign: func(l *languages, lang Lang) { l.LangLt = lang }},
	{code: "ltg", description: langDescription{Original: "Latgalian", English: "Latgalian"}, assign: func(l *languages, lang Lang) { l.LangLtg = lang }},
	{code: "luo", description: langDescription{Original: "Dholuo", English: "Luo"}, assign: func(l *languages, lang Lang) { l.LangLuo = lang }},
	{code: "luy", description: langDescription{Original: "Luluhia", English: "Luyia"}, assign: func(l *languages, lang Lang) { l.LangLuy = lang }},
	{code: "lv", description: langDescription{Original: "latvie\u0161u", English: "Latvian"}, assign: func(l *languages, lang Lang) { l.LangLv = lang }},
	{code: "mdf", description: langDescription{Original: "\u043c\u043e\u043a\u0448\u0435\u043d\u044c \u043a\u044f\u043b\u044c", English: "Moksha"}, assign: func(l *languages, lang Lang) { l.LangMdf = lang }},
	{code: "mer", description: langDescription{Original: "K\u0129m\u0129r\u0169", English: "Meru"}, assign: func(l *languages, lang Lang) { l.LangMer = lang }},
	{code: "mfe", description: langDescription{Original: "kreol morisien", English: "Morisyen"}, assign: func(l *languages, lang Lang) { l.LangMfe = lang }},
	{code: "mg", description: langDescription{Original: "Malagasy", English: "Malagasy"}, assign: func(l *languages, lang Lang) { l.LangMg = lang }},
	{code: "mgh", description: langDescription{Original: "Makua", English: "Makhuwa-Meetto"}, assign: func(l *languages, lang Lang) { l.LangMgh = lang }},
	{code: "mhn", description: langDescription{Original: "M\u00f2cheno", English: "M\u00f2cheno"}, assign: func(l *languages, lang Lang) { l.LangMhn = lang }},
	{code: "mic", description: langDescription{Original: "L\u02bcnui\u02bcsuti", English: "Mi'kmaw"}, assign: func(l *languages, lang Lang) { l.LangMic = lang }},
	{code: "mk", description: langDescription{Original: "\u043c\u0430\u043a\u0435\u0434\u043e\u043d\u0441\u043a\u0438", English: "Macedonian"}, assign: func(l *languages, lang Lang) { l.LangMk = lang }},
	{code: "mn", description: langDescription{Original: "\u043c\u043e\u043d\u0433\u043e\u043b", English: "Mongolian"}, assign: func(l *languages, lang Lang) { l.LangMn = lang }},
	{code: "ms", description: langDescription{Original: "Melayu", English: "Malay"}, assign: func(l *languages, lang Lang) { l.LangMs = lang }},
	{code: "mua", description: langDescription{Original: "MUNDA\u014a", English: "Mundang"}, assign: func(l *languages, lang Lang) { l.LangMua = lang }},
	{code: "mus", description: langDescription{Original: "Mvskoke", English: "Muscogee"}, assign: func(l *languages, lang Lang) { l.LangMus = lang }},
	{code: "my", description: langDescription{Original: "\u1019\u103c\u1014\u103a\u1019\u102c", English: "Burmese"}, assign: func(l *languages, lang Lang) { l.LangMy = lang }},
	{code: "myv", description: langDescription{Original: "\u044d\u0440\u0437\u044f\u043d\u044c \u043a\u0435\u043b\u044c", English: "Erzya"}, assign: func(l *languages, lang Lang) { l.LangMyv = lang }},
	{code: "mzn", description: langDescription{Original: "\u0645\u0627\u0632\u0631\u0648\u0646\u06cc", English: "Mazanderani"}, assign: func(l *languages, lang Lang) { l.LangMzn = lang }},
	{code: "naq", description: langDescription{Original: "Khoekhoegowab", English: "Nama"}, assign: func(l *languages, lang Lang) { l.LangNaq = lang }},
	{code: "nb", description: langDescription{Original: "norsk bokm\u00e5l", English: "Norwegian Bokm\u00e5l"}, assign: func(l *languages, lang Lang) { l.LangNb = lang }},
	{code: "nd", description: langDescription{Original: "isiNdebele", English: "North Ndebele"}, assign: func(l *languages, lang Lang) { l.LangNd = lang }},
	{code: "nds", description: langDescription{Original: "Neddersass\u2019sch", English: "Low German"}, assign: func(l *languages, lang Lang) { l.LangNds = lang }},
	{code: "nn", description: langDescription{Original: "norsk nynorsk", English: "Norwegian Nynorsk"}, assign: func(l *languages, lang Lang) { l.LangNn = lang }},
	{code: "no", description: langDescription{Original: "norsk", English: "Norwegian"}, assign: func(l *languages, lang Lang) { l.LangNo = lang }},
	{code: "nqo", description: langDescription{Original: "\u07d2\u07de\u07cf", English: "N\u2019Ko"}, assign: func(l *languages, lang Lang) { l.LangNqo = lang }},
	{code: "nr", description: langDescription{Original: "South Ndebele", English: "South Ndebele"}, assign: func(l *languages, lang Lang) { l.LangNr = lang }},
	{code: "nso", description: langDescription{Original: "Sesotho sa Leboa", English: "Northern Sotho"}, assign: func(l *languages, lang Lang) { l.LangNso = lang }},
	{code: "ny", description: langDescription{Original: "Nyanja", English: "Nyanja"}, assign: func(l *languages, lang Lang) { l.LangNy = lang }},
	{code: "nyn", description: langDescription{Original: "Runyankore", English: "Nyankole"}, assign: func(l *languages, lang Lang) { l.LangNyn = lang }},
	{code: "oc", description: langDescription{Original: "occitan", English: "Occitan"}, assign: func(l *languages, lang Lang) { l.LangOc = lang }},
	{code: "om", description: langDescription{Original: "Oromoo", English: "Oromo"}, assign: func(l *languages, lang Lang) { l.LangOm = lang }},
	{code: "pap", description: langDescription{Original: "Papiamentu", English: "Papiamento"}, assign: func(l *languages, lang Lang) { l.LangPap = lang }},
	{code: "pi", description: langDescription{Original: "Pali", English: "Pali"}, assign: func(l *languages, lang Lang) { l.LangPi = lang }},
	{code: "pis", description: langDescription{Original: "Pijin", English: "Pijin"}, assign: func(l *languages, lang Lang) { l.LangPis = lang }},
	{code: "pl", description: langDescription{Original: "polski", English: "Polish"}, assign: func(l *languages, lang Lang) { l.LangPl = lang }},
	{code: "prg", description: langDescription{Original: "pr\u016bsiskan", English: "Prussian"}, assign: func(l *languages, lang Lang) { l.LangPrg = lang }},
	{code: "ps", description: langDescription{Original: "\u067e\u069a\u062a\u0648", English: "Pashto"}, assign: func(l *languages, lang Lang) { l.LangPs = lang }},
	{code: "pt", description: langDescription{Original: "portugu\u00eas", English: "Portuguese"}, assign: func(l *languages, lang Lang) { l.LangPt = lang }},
	{code: "raj", description: langDescription{Original: "\u0930\u093e\u091c\u0938\u094d\u0925\u093e\u0928\u0940", English: "Rajasthani"}, assign: func(l *languages, lang Lang) { l.LangRaj = lang }},
	{code: "rhg", description: langDescription{Original: "\U00010d0c\U00010d17\U00010d25\U00010d1d\U00010d19\U00010d1a\U00010d12\U00010d19\U00010d1d", English: "Rohingya"}, assign: func(l *languages, lang Lang) { l.LangRhg = lang }},
	{code: "rif", description: langDescription{Original: "Tarifit", English: "Riffian"}, assign: func(l *languages, lang Lang) { l.LangRif = lang }},
	{code: "rm", description: langDescription{Original: "rumantsch", English: "Romansh"}, assign: func(l *languages, lang Lang) { l.LangRm = lang }},
	{code: "rn", description: langDescription{Original: "Ikirundi", English: "Rundi"}, assign: func(l *languages, lang Lang) { l.LangRn = lang }},
	{code: "ro", description: langDescription{Original: "rom\u00e2n\u0103", English: "Romanian"}, assign: func(l *languages, lang Lang) { l.LangRo = lang }},
	{code: "rof", description: langDescription{Original: "Kihorombo", English: "Rombo"}, assign: func(l *languages, lang Lang) { l.LangRof = lang }},
	{code: "ru", description: langDescription{Original: "\u0440\u0443\u0441\u0441\u043a\u0438\u0439", English: "Russian"}, assign: func(l *languages, lang Lang) { l.LangRu = lang }},
	{code: "rw", description: langDescription{Original: "Ikinyarwanda", English: "Kinyarwanda"}, assign: func(l *languages, lang Lang) { l.LangRw = lang }},
	{code: "rwk", description: langDescription{Original: "Kiruwa", English: "Rwa"}, assign: func(l *languages, lang Lang) { l.LangRwk = lang }},
	{code: "saq", description: langDescription{Original: "Kisampur", English: "Samburu"}, assign: func(l *languages, lang Lang) { l.LangSaq = lang }},
	{code: "sat", description: langDescription{Original: "\u1c65\u1c5f\u1c71\u1c5b\u1c5f\u1c72\u1c64", English: "Santali"}, assign: func(l *languages, lang Lang) { l.LangSat = lang }},
	{code: "sbp", description: langDescription{Original: "Ishisangu", English: "Sangu"}, assign: func(l *languages, lang Lang) { l.LangSbp = lang }},
	{code: "sc", description: langDescription{Original: "sardu", English: "Sardinian"}, assign: func(l *languages, lang Lang) { l.LangSc = lang }},
	{code: "scn", description: langDescription{Original: "sicilianu", English: "Sicilian"}, assign: func(l *languages, lang Lang) { l.LangScn = lang }},
	{code: "sdh", description: langDescription{Original: "\u06a9\u0648\u0631\u062f\u06cc \u062e\u0648\u0627\u0631\u06af", English: "Southern Kurdish"}, assign: func(l *languages, lang Lang) { l.LangSdh = lang }},
	{code: "se", description: langDescription{Original: "davvis\u00e1megiella", English: "Northern Sami"}, assign: func(l *languages, lang Lang) { l.LangSe = lang }},
	{code: "seh", description: langDescription{Original: "sena", English: "Sena"}, assign: func(l *languages, lang Lang) { l.LangSeh = lang }},
	{code: "ses", description: langDescription{Original: "Koyraboro senni", English: "Koyraboro Senni"}, assign: func(l *languages, lang Lang) { l.LangSes = lang }},
	{code: "sg", description: langDescription{Original: "S\u00e4ng\u00f6", English: "Sango"}, assign: func(l *languages, lang Lang) { l.LangSg = lang }},
	{code: "shn", description: langDescription{Original: "\u1010\u1086\u1038", English: "Shan"}, assign: func(l *languages, lang Lang) { l.LangShn = lang }},
	{code: "skr", description: langDescription{Original: "\u0633\u0631\u0627\u0626\u06cc\u06a9\u06cc", English: "Saraiki"}, assign: func(l *languages, lang Lang) { l.LangSkr = lang }},
	{code: "sl", description: langDescription{Original: "sloven\u0161\u010dina", English: "Slovenian"}, assign: func(l *languages, lang Lang) { l.LangSl = lang }},
	{code: "sma", description: langDescription{Original: "\u00c5arjelsaemien g\u00efele", English: "Southern Sami"}, assign: func(l *languages, lang Lang) { l.LangSma = lang }},
	{code: "smj", description: langDescription{Original: "julevs\u00e1megiella", English: "Lule Sami"}, assign: func(l *languages, lang Lang) { l.LangSmj = lang }},
	{code: "smn", description: langDescription{Original: "anar\u00e2\u0161kiel\u00e2", English: "Inari Sami"}, assign: func(l *languages, lang Lang) { l.LangSmn = lang }},
	{code: "sms", description: langDescription{Original: "s\u00e4\u00e4\u02b9m\u01e9i\u00f5ll", English: "Skolt Sami"}, assign: func(l *languages, lang Lang) { l.LangSms = lang }},
	{code: "sn", description: langDescription{Original: "chiShona", English: "Shona"}, assign: func(l *languages, lang Lang) { l.LangSn = lang }},
	{code: "so", description: langDescription{Original: "Soomaali", English: "Somali"}, assign: func(l *languages, lang Lang) { l.LangSo = lang }},
	{code: "sr", description: langDescription{Original: "\u0441\u0440\u043f\u0441\u043a\u0438", English: "Serbian"}, assign: func(l *languages, lang Lang) { l.LangSr = lang }},
	{code: "ss", description: langDescription{Original: "siSwati", English: "Swati"}, assign: func(l *languages, lang Lang) { l.LangSs = lang }},
	{code: "ssy", description: langDescription{Original: "Saho", English: "Saho"}, assign: func(l *languages, lang Lang) { l.LangSsy = lang }},
	{code: "st", description: langDescription{Original: "Sesotho", English: "Southern Sotho"}, assign: func(l *languages, lang Lang) { l.LangSt = lang }},
	{code: "su", description: langDescription{Original: "Basa Sunda", English: "Sundanese"}, assign: func(l *languages, lang Lang) { l.LangSu = lang }},
	{code: "sv", description: langDescription{Original: "svenska", English: "Swedish"}, assign: func(l *languages, lang Lang) { l.LangSv = lang }},
	{code: "szl", description: langDescription{Original: "\u015bl\u014dnski", English: "Silesian"}, assign: func(l *languages, lang Lang) { l.LangSzl = lang }},
	{code: "ta", description: langDescription{Original: "\u0ba4\u0bae\u0bbf\u0bb4\u0bcd", English: "Tamil"}, assign: func(l *languages, lang Lang) { l.LangTa = lang }},
	{code: "teo", description: langDescription{Original: "Kiteso", English: "Teso"}, assign: func(l *languages, lang Lang) { l.LangTeo = lang }},
	{code: "tg", description: langDescription{Original: "\u0442\u043e\u04b7\u0438\u043a\u04e3", English: "Tajik"}, assign: func(l *languages, lang Lang) { l.LangTg = lang }},
	{code: "tk", description: langDescription{Original: "t\u00fcrkmen dili", English: "Turkmen"}, assign: func(l *languages, lang Lang) { l.LangTk = lang }},
	{code: "tn", description: langDescription{Original: "Setswana", English: "Tswana"}, assign: func(l *languages, lang Lang) { l.LangTn = lang }},
	{code: "tok", description: langDescription{Original: "toki pona", English: "Toki Pona"}, assign: func(l *languages, lang Lang) { l.LangTok = lang }},
	{code: "tpi", description: langDescription{Original: "Tok Pisin", English: "Tok Pisin"}, assign: func(l *languages, lang Lang) { l.LangTpi = lang }},
	{code: "tr", description: langDescription{Original: "T\u00fcrk\u00e7e", English: "Turkish"}, assign: func(l *languages, lang Lang) { l.LangTr = lang }},
	{code: "ts", description: langDescription{Original: "Tsonga", English: "Tsonga"}, assign: func(l *languages, lang Lang) { l.LangTs = lang }},
	{code: "tt", description: langDescription{Original: "\u0442\u0430\u0442\u0430\u0440", English: "Tatar"}, assign: func(l *languages, lang Lang) { l.LangTt = lang }},
	{code: "twq", description: langDescription{Original: "Tasawaq senni", English: "Tasawaq"}, assign: func(l *languages, lang Lang) { l.LangTwq = lang }},
	{code: "tyv", description: langDescription{Original: "\u0422\u044b\u0432\u0430", English: "Tuvinian"}, assign: func(l *languages, lang Lang) { l.LangTyv = lang }},
	{code: "uk", description: langDescription{Original: "\u0443\u043a\u0440\u0430\u0457\u043d\u0441\u044c\u043a\u0430", English: "Ukrainian"}, assign: func(l *languages, lang Lang) { l.LangUk = lang }},
	{code: "ur", description: langDescription{Original: "\u0627\u0631\u062f\u0648", English: "Urdu"}, assign: func(l *languages, lang Lang) { l.LangUr = lang }},
	{code: "ve", description: langDescription{Original: "Venda", English: "Venda"}, assign: func(l *languages, lang Lang) { l.LangVe = lang }},
	{code: "vec", description: langDescription{Original: "veneto", English: "Venetian"}, assign: func(l *languages, lang Lang) { l.LangVec = lang }},
	{code: "vo", description: langDescription{Original: "Volap\u00fck", English: "Volap\u00fck"}, assign: func(l *languages, lang Lang) { l.LangVo = lang }},
	{code: "vun", description: langDescription{Original: "Kyivunjo", English: "Vunjo"}, assign: func(l *languages, lang Lang) { l.LangVun = lang }},
	{code: "wa", description: langDescription{Original: "walon", English: "Walloon"}, assign: func(l *languages, lang Lang) { l.LangWa = lang }},
	{code: "wae", description: langDescription{Original: "Walser", English: "Walser"}, assign: func(l *languages, lang Lang) { l.LangWae = lang }},
	{code: "wbp", description: langDescription{Original: "Warlpiri", English: "Warlpiri"}, assign: func(l *languages, lang Lang) { l.LangWbp = lang }},
	{code: "wo", description: langDescription{Original: "Wolof", English: "Wolof"}, assign: func(l *languages, lang Lang) { l.LangWo = lang }},
	{code: "xh", description: langDescription{Original: "IsiXhosa", English: "Xhosa"}, assign: func(l *languages, lang Lang) { l.LangXh = lang }},
	{code: "xog", description: langDescription{Original: "Olusoga", English: "Soga"}, assign: func(l *languages, lang Lang) { l.LangXog = lang }},
	{code: "yrl", description: langDescription{Original: "nhe\u1ebdgatu", English: "Nheengatu"}, assign: func(l *languages, lang Lang) { l.LangYrl = lang }},
	{code: "za", description: langDescription{Original: "Vahcuengh", English: "Zhuang"}, assign: func(l *languages, lang Lang) { l.LangZa = lang }},
}

func init() {
	Langs = &languages{LangUnknown: "unknown"}
	langByCode = make(map[string]Lang, len(languageDefinitions))
	langDescriptions = make(map[Lang]langDescription, len(languageDefinitions)+1)
	supportedLangs = make([]Lang, 0, len(languageDefinitions))

	for _, definition := range languageDefinitions {
		lang := Lang(definition.code)
		definition.assign(Langs, lang)
		langByCode[definition.code] = lang
		langDescriptions[lang] = definition.description
		supportedLangs = append(supportedLangs, lang)
	}
	langDescriptions[Langs.LangUnknown] = langDescription{Original: "Unknown", English: "Unknown"}
	embeddedCache = loadEmbeddedCache(loadEmbedded)
}

// SupportedLangs returns the embedded languages supported by this package.
func SupportedLangs() []Lang {
	result := make([]Lang, len(supportedLangs))
	copy(result, supportedLangs)
	return result
}

func loadEmbeddedCache(loader func(Lang) (Indexer, error)) map[Lang]Indexer {
	cache := make(map[Lang]Indexer, len(supportedLangs))
	for _, lang := range supportedLangs {
		result, err := loader(lang)
		if nil != err {
			panic(err) // An embedded alphabet was removed or renamed.
		}
		cache[lang] = result
	}
	return cache
}
