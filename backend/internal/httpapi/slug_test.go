package httpapi

import "testing"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Шаурма у метро подорожала на 40% за квартал": "shaurma-u-metro-podorozhala-na-40-za-kvartal",
		"Данил пропустил пару":                        "danil-propustil-paru",
		"  Ёжик, ёлка и щи  ":                         "ezhik-elka-i-schi",
		"Съезд подъездов":                             "sezd-podezdov",
		"Уже-в-виде-адреса":                           "uzhe-v-vide-adresa",
		"Hello World 2026":                            "hello-world-2026",
		"???":                                         "",
		"":                                            "",
	}

	for input, want := range cases {
		if got := slugify(input); got != want {
			t.Errorf("slugify(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestSlugifyIsBounded(t *testing.T) {
	long := ""
	for range 100 {
		long += "заголовок "
	}
	if got := len(slugify(long)); got > maxSlugLen {
		t.Errorf("длина адреса %d, потолок %d", got, maxSlugLen)
	}
}
