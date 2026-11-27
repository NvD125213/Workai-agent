package careerlink

import (
	"strings"
	"testing"

	"notification-job-mb/internal/adapter/job-sources/location"
)

func TestSearchURLInHoChiMinh(t *testing.T) {
	c := NewClient(nil, "")
	got, err := c.SearchURLIn(location.HoChiMinh, "golang", 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/ho-chi-minh/HCM"} {
		if !strings.Contains(got, want) {
			t.Errorf("SearchURLIn(HoChiMinh) = %s, want it to contain %s", got, want)
		}
	}
	if hn, _ := c.SearchURLIn(location.HaNoi, "golang", 1); hn == got {
		t.Errorf("Ha Noi and Ho Chi Minh City give the same URL %s", got)
	}
}
