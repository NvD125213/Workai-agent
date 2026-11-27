package indeed

import (
	"strings"
	"testing"

	"notification-job-mb/internal/adapter/job-sources/location"
)

func TestSearchURLInHoChiMinh(t *testing.T) {
	c := NewClient(nil, "")
	got, err := c.SearchURLIn(location.HoChiMinh, "golang", 1), error(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"&l=Th%C3%A0nh+ph%E1%BB%91+H%E1%BB%93+Ch%C3%AD+Minh"} {
		if !strings.Contains(got, want) {
			t.Errorf("SearchURLIn(HoChiMinh) = %s, want it to contain %s", got, want)
		}
	}
	if hn, _ := c.SearchURLIn(location.HaNoi, "golang", 1), error(nil); hn == got {
		t.Errorf("Ha Noi and Ho Chi Minh City give the same URL %s", got)
	}
}
