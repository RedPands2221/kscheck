package vdf

import (
	"errors"
	"os"
	"strings"
	"unicode"
)

// Node reprezentuje obiekt lub wartosc w formacie Valve KeyValues (VDF/ACF).
type Node struct {
	Map map[string]any
}

func tokenize(text string) []string {
	tokens := make([]string, 0, 64)
	n := len(text)
	i := 0
	for i < n {
		ch := text[i]
		if unicode.IsSpace(rune(ch)) {
			i++
			continue
		}
		if ch == '/' && i+1 < n && text[i+1] == '/' {
			nl := strings.IndexByte(text[i+2:], '\n')
			if nl == -1 {
				break
			}
			i += 2 + nl + 1
			continue
		}
		if ch == '{' || ch == '}' {
			tokens = append(tokens, string(ch))
			i++
			continue
		}
		if ch == '"' {
			i++
			var b strings.Builder
			for i < n {
				c := text[i]
				if c == '\\' && i+1 < n {
					nxt := text[i+1]
					switch nxt {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					default:
						b.WriteByte(nxt)
					}
					i += 2
					continue
				}
				if c == '"' {
					i++
					break
				}
				b.WriteByte(c)
				i++
			}
			tokens = append(tokens, b.String())
			continue
		}
		start := i
		for i < n && !unicode.IsSpace(rune(text[i])) && text[i] != '{' && text[i] != '}' && text[i] != '"' {
			i++
		}
		tokens = append(tokens, text[start:i])
	}
	return tokens
}

// Parse parsuje tresc VDF/ACF na zagniezdzona mape.
func Parse(text string) map[string]any {
	tokens := tokenize(text)
	pos := 0
	var parseBlock func() map[string]any
	parseBlock = func() map[string]any {
		out := make(map[string]any)
		for pos < len(tokens) {
			tok := tokens[pos]
			if tok == "}" {
				pos++
				break
			}
			if tok == "{" {
				pos++
				continue
			}
			key := tok
			pos++
			if pos >= len(tokens) {
				break
			}
			valTok := tokens[pos]
			if valTok == "{" {
				pos++
				child := parseBlock()
				if prev, ok := out[key].(map[string]any); ok {
					for ck, cv := range child {
						prev[ck] = cv
					}
				} else {
					out[key] = child
				}
			} else if valTok == "}" {
				continue
			} else {
				out[key] = valTok
				pos++
			}
		}
		return out
	}
	return parseBlock()
}

// ReadFile bezpiecznie odczytuje i parsuje plik VDF/ACF.
func ReadFile(path string) (map[string]any, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() == 0 {
		return nil, errors.New("pusty plik")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	parsed := Parse(string(raw))
	if len(parsed) == 0 {
		return nil, errors.New("brak poprawnych wpisow VDF")
	}
	return parsed, nil
}

// GetMap zwraca zagniezdzona mape bez wzgledu na wielkosc liter klucza.
func GetMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	lk := strings.ToLower(key)
	for k, v := range m {
		if strings.ToLower(k) == lk {
			if cm, ok := v.(map[string]any); ok {
				return cm
			}
		}
	}
	return nil
}

// GetString zwraca lancuch tekstowy bez wzgledu na wielkosc liter klucza.
func GetString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	lk := strings.ToLower(key)
	for k, v := range m {
		if strings.ToLower(k) == lk {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}
