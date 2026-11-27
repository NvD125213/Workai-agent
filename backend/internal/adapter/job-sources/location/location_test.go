package location

import "testing"

func TestParse(t *testing.T) {
	for in, want := range map[string]City{
		"Hà Nội": HaNoi, "ha noi": HaNoi, "HN": HaNoi, "ha-noi": HaNoi,
		"TP. Hồ Chí Minh": HoChiMinh, "TP.HCM": HoChiMinh, "tphcm": HoChiMinh, "Hồ Chí Minh": HoChiMinh,
		"Sài Gòn": HoChiMinh, "saigon": HoChiMinh, "ho-chi-minh": HoChiMinh,
	} {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("Parse(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "Đà Nẵng", "hello"} {
		if got, ok := Parse(in); ok {
			t.Errorf("Parse(%q) = %q, want not ok", in, got)
		}
	}
	for _, c := range All {
		if got, ok := Parse(c.Name()); !ok || got != c {
			t.Errorf("Parse(%q) = %q, %v: a keyboard button must parse back", c.Name(), got, ok)
		}
	}
}
