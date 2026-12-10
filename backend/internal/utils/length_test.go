package utils

import "testing"

func TestLengthUnicodeBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		min, max    int
		message     string
	}{
		{"Cyrillic boundary", "ЯЯ", 1, 2, ""},
		{"emoji boundary", "😀", 1, 1, ""},
		{"optional empty", "", 0, 100, ""},
		{"required empty", "", 1, 100, "обязательное поле"},
		{"Unicode too long", "Я😀Я", 0, 2, "превышена допустимая длина"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Length("name", tc.value, tc.min, tc.max)
			if tc.message == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || err.Field != "name" || err.Message != tc.message {
				t.Fatalf("unexpected error: %+v", err)
			}
		})
	}
}
