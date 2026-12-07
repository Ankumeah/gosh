package lexer

var keywords = map[string]Token{
	"const": Token{Typ: KeywordTokenType, Data: "const"},
	"var":   Token{Typ: KeywordTokenType, Data: "var"},
}

var oprators = map[string]Token{
	"+": Token{Typ: OprationTokenType, Data: "+"},
	"-": Token{Typ: OprationTokenType, Data: "-"},
	"*": Token{Typ: OprationTokenType, Data: "*"},
	"/": Token{Typ: OprationTokenType, Data: "/"},
}
