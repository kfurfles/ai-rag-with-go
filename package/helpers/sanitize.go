package helpers

import (
	"regexp"
	"strconv"
	"strings"
)

func SanitizeLLMJSON(s string) string {
	// Remove blocos Markdown tipo ```json ... ```
	re := regexp.MustCompile("(?s)```json(.*?)```")
	if matches := re.FindStringSubmatch(s); len(matches) > 1 {
		s = matches[1]
	}

	// Remove qualquer outro bloco ```...```
	re = regexp.MustCompile("(?s)```(.*?)```")
	if matches := re.FindStringSubmatch(s); len(matches) > 1 {
		s = matches[1]
	}

	// Remove prefixos como "json\n" ou "\n\n"
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "json")
	s = strings.TrimSpace(s)

	// Se a string toda está escapada (começa e termina com aspas), faz unquote
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		if unquoted, err := strconv.Unquote(s); err == nil {
			return unquoted
		}
	}

	// Caso específico: se a API retornou com escapes literais na estrutura
	// Tenta converter APENAS os escapes na estrutura (não nos valores)
	if strings.HasPrefix(s, "{\\n") || strings.HasPrefix(s, "[\\n") {
		// Adiciona aspas e tenta unquote
		quoted := `"` + s + `"`
		if unquoted, err := strconv.Unquote(quoted); err == nil {
			s = unquoted
		}
	}

	return strings.TrimSpace(s)
}
