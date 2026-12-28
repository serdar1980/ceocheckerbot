package sheetname

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestK1LengthBounds(t *testing.T) {
	one := "a"
	if utf8.RuneCountInString(one) != 1 {
		t.Fatalf("фикстура имени из 1 знака: длина %d", utf8.RuneCountInString(one))
	}
	if err := Validate(one); err != nil {
		t.Fatalf("имя из 1 знака должно приниматься: %v", err)
	}

	name99 := strings.Repeat("n", 99)
	if utf8.RuneCountInString(name99) != 99 {
		t.Fatalf("фикстура имени из 99 знаков: длина %d", utf8.RuneCountInString(name99))
	}
	if err := Validate(name99); err != nil {
		t.Fatalf("имя из 99 знаков должно приниматься: %v", err)
	}

	if err := Validate(""); err == nil {
		t.Fatal("имя из 0 знаков должно отклоняться")
	}

	name100 := strings.Repeat("n", 100)
	if utf8.RuneCountInString(name100) != 100 {
		t.Fatalf("фикстура имени из 100 знаков: длина %d", utf8.RuneCountInString(name100))
	}
	if err := Validate(name100); err == nil {
		t.Fatal("имя из 100 знаков должно отклоняться")
	}
}

func TestK2ForbiddenRunes(t *testing.T) {
	forbidden := []string{":", `\`, "/", "?", "*", "[", "]"}
	if len(forbidden) != 7 {
		t.Fatalf("ожидалось 7 запрещённых знаков, в таблице %d", len(forbidden))
	}
	rejected := 0
	for _, mark := range forbidden {
		name := "list" + mark + "a"
		if err := Validate(name); err == nil {
			t.Errorf("имя %q со знаком %q должно отклоняться", name, mark)
			continue
		}
		rejected++
	}
	if rejected != 7 {
		t.Fatalf("ожидалось 7 отказов, получено %d", rejected)
	}
}

func TestK3ExampleName(t *testing.T) {
	name := "vse-poleznaya-informaciya"
	if utf8.RuneCountInString(name) != 25 {
		t.Fatalf("длина примера %d, ожидалось 25", utf8.RuneCountInString(name))
	}
	if err := Validate(name); err != nil {
		t.Fatalf("пример имени должен приниматься: %v", err)
	}
	if strings.HasPrefix(name, "seo-") || name != "vse-poleznaya-informaciya" {
		t.Fatalf("имя листа должно остаться без префикса: %q", name)
	}
}
