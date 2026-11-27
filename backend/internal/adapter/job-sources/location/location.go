// Package location names the cities a job search can be limited to. Each
// job-source adapter maps a City to its own site's code (slug, numeric ID...).
package location

import (
	"strings"

	"notification-job-mb/internal/adapter/job-sources/htmltext"
)

// City is a searchable city. The zero value means "the adapter's default"
// (Ha Noi, unless the adapter was configured otherwise).
type City string

const (
	HaNoi     City = "ha-noi"
	HoChiMinh City = "ho-chi-minh"
)

// All lists the supported cities in the order they are offered to users.
var All = []City{HaNoi, HoChiMinh}

// Name is the Vietnamese display name ("Hà Nội", "TP. Hồ Chí Minh").
func (c City) Name() string {
	switch c {
	case HaNoi:
		return "Hà Nội"
	case HoChiMinh:
		return "TP. Hồ Chí Minh"
	default:
		return string(c)
	}
}

// OrDefault returns c, or Ha Noi for the zero value.
func (c City) OrDefault() City {
	if c == "" {
		return HaNoi
	}
	return c
}

var aliases = map[string]City{
	"ha-noi": HaNoi, "hanoi": HaNoi, "hn": HaNoi, "tp-ha-noi": HaNoi, "thanh-pho-ha-noi": HaNoi,
	"ho-chi-minh": HoChiMinh, "hochiminh": HoChiMinh, "hcm": HoChiMinh, "tp-hcm": HoChiMinh, "tphcm": HoChiMinh,
	"tp-ho-chi-minh": HoChiMinh, "thanh-pho-ho-chi-minh": HoChiMinh, "ho-chi-minh-city": HoChiMinh,
	"sai-gon": HoChiMinh, "saigon": HoChiMinh, "sg": HoChiMinh,
}

// Parse reads a city typed by a person or sent by a client: "Hà Nội", "HN",
// "TP. Hồ Chí Minh", "TP.HCM", "Sài Gòn"... ok is false for anything else.
func Parse(s string) (City, bool) {
	key := htmltext.Slugify(strings.ReplaceAll(s, ".", " "))
	c, ok := aliases[key]
	return c, ok
}
