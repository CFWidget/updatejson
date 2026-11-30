package cache_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/cfwidget/updatejson/cache"
)

func TestGetKey(t *testing.T) {
	tests := []struct {
		c    *url.URL
		want string
	}{
		{
			c:    mustParse("https://curseupdate.com/32274/journeymap?ml=forge"),
			want: "curseupdate.com/32274/journeymap?ml=forge",
		},
		{
			c:    mustParse("https://curseupdate.com/32274/journeymap/expire?ml=forge"),
			want: "curseupdate.com/32274/journeymap?ml=forge",
		},
		{
			c:    mustParse("https://curseupdate.com/32274/journeymap"),
			want: "curseupdate.com/32274/journeymap",
		},
		{
			c:    mustParse("https://curseupdate.com/32274/journeymap/expire"),
			want: "curseupdate.com/32274/journeymap",
		},
		{
			c:    mustParse("https://forge.curseupdate.com/32274/journeymap"),
			want: "forge.curseupdate.com/32274/journeymap",
		},
		{
			c:    mustParse("https://forge.curseupdate.com/32274/journeymap/expire"),
			want: "forge.curseupdate.com/32274/journeymap",
		},
	}
	for _, tt := range tests {
		name := strings.ReplaceAll(tt.c.String(), "/", "_")
		name = strings.ReplaceAll(name, ":", "")
		t.Run(name, func(t *testing.T) {
			got := cache.GetKey(tt.c)
			if got != tt.want {
				t.Errorf("GetKey() = %v, want %v", got, tt.want)
			}
		})
	}
}

func mustParse(s string) *url.URL {
	u, e := url.Parse(s)
	if e != nil {
		panic(e)
	}
	return u
}
