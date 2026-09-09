package httpapi

import (
	"strings"
	"unicode"
)

// Транслитерация под адреса материалов. Схема простая и читаемая:
// «Шаурма подорожала» → «shaurma-podorozhala». Красота важнее строгого
// соответствия ГОСТу — адрес читают люди.
var translit = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e",
	'ж': "zh", 'з': "z", 'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m",
	'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "c", 'ч': "ch", 'ш': "sh", 'щ': "sch",
	'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

const maxSlugLen = 80

// slugify делает адрес из заголовка. Пустой результат означает, что
// в заголовке не нашлось ни одной пригодной буквы, — тогда адрес
// придётся задать руками.
func slugify(s string) string {
	var b strings.Builder
	lastDash := true // не начинаем с дефиса

	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case translit[r] != "":
			b.WriteString(translit[r])
			lastDash = false
		case r == 'ъ' || r == 'ь':
			// Выпадают молча: «съезд» → «sezd».
		case unicode.IsSpace(r), r == '-', r == '_', r == '/':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
		if b.Len() >= maxSlugLen {
			break
		}
	}

	return strings.Trim(b.String(), "-")
}
