package vietnamworks

import (
	"encoding/json"
	"strings"
	"testing"

	"notification-job-mb/internal/adapter/job-sources/location"
)

func TestSearchPayloadCity(t *testing.T) {
	for city, want := range map[location.City]string{
		location.HoChiMinh: `"value":"29"`, location.HaNoi: `"value":"24"`, "": `"value":"24"`,
	} {
		b, err := json.Marshal(newSearchPayload(city, "go", 0, 50))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("city %q: payload %s lacks %s", city, b, want)
		}
	}
}
