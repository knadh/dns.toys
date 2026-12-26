package timezones

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knadh/dns.toys/internal/geo"
)

func TestTimeSeparator(t *testing.T) {
	mumbai := [19]string{2: "Mumbai", 8: "IN", 17: "Asia/Kolkata"}
	paris := [19]string{2: "Paris", 8: "FR", 17: "Europe/Paris"}
	data := strings.Join(mumbai[:], "\t") + "\n" + strings.Join(paris[:], "\t")
	path := filepath.Join(t.TempDir(), "cities.txt")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	g, err := geo.New(path)
	if err != nil {
		t.Fatal(err)
	}

	tz := New(Opt{}, g)
	for _, q := range []string{"2023-05-28T14:00-mumbai-paris/fr", "2023-05-28t14:00-mumbai-paris/fr"} {
		got, err := tz.Query(q)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		if len(got) != 1 || !strings.Contains(got[0], "10:30:00 +0200") {
			t.Errorf("%s: unexpected conversion: %v", q, got)
		}
	}
}
