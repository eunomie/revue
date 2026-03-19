package highlight

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/eunomie/revue/internal/models"
)

// Tokenize splits a line of code into syntax tokens for the given filename.
func Tokenize(filename, line string) []models.Token {
	lexer := lexers.Match(filename)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	iter, err := lexer.Tokenise(nil, line)
	if err != nil {
		return []models.Token{{Value: line}}
	}

	var tokens []models.Token
	for _, tok := range iter.Tokens() {
		val := tok.Value
		// Skip trailing newlines from tokenizer
		val = strings.TrimRight(val, "\n")
		if val == "" {
			continue
		}
		tokens = append(tokens, models.Token{
			Type:  tokenClass(tok.Type),
			Value: val,
		})
	}
	if len(tokens) == 0 {
		return []models.Token{{Value: line}}
	}
	return tokens
}

// tokenClass maps Chroma token types to short CSS class names.
func tokenClass(t chroma.TokenType) string {
	switch {
	case t == chroma.NameDecorator:
		return "syn-dec"
	case t == chroma.NameFunction || t == chroma.NameFunctionMagic:
		return "syn-fn"
	case t == chroma.NameBuiltinPseudo || t == chroma.NameConstant:
		return "syn-const"
	case t == chroma.Keyword || t >= chroma.KeywordConstant && t <= chroma.KeywordType:
		return "syn-kw"
	case t == chroma.String || t >= chroma.StringAffix && t <= chroma.StringSymbol:
		return "syn-str"
	case t == chroma.Comment || t >= chroma.CommentHashbang && t <= chroma.CommentSpecial:
		return "syn-cmt"
	case t == chroma.Name || t == chroma.NameBuiltin || t == chroma.NameFunction || t == chroma.NameClass || t == chroma.NameNamespace:
		return "syn-name"
	case t == chroma.LiteralNumber || t >= chroma.LiteralNumberBin && t <= chroma.LiteralNumberOct:
		return "syn-num"
	case t == chroma.Operator || t == chroma.OperatorWord:
		return "syn-op"
	case t == chroma.Punctuation:
		return "syn-punc"
	default:
		return ""
	}
}
