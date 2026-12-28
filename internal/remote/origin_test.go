package remote

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSourceOrigin(t *testing.T) {
	idx := fixture()
	item := &idx.Items[0]
	item.Origin = &Origin{Repository: "example/termkit", Commit: strings.Repeat("a", 40), Path: "community/widget/component.go", Login: "developer", UserID: 42}
	check := func(valid bool) {
		data, _ := json.Marshal(idx)
		if _, err := Parse(data); (err == nil) != valid {
			t.Fatalf("valid=%v err=%v", valid, err)
		}
	}
	check(true)
	item.Origin.Path = "components/other/component.go"
	check(false)
	item.Origin.Path = "components/widget/component.go"
	item.Origin.Login = "bad\n"
	check(false)
	item.Origin = nil
	check(true)
	item.Source = "package widget\nimport \"net/http\"\nfunc New() int{return 1}"
	item.SHA256 = Hash([]byte(item.Source))
	check(false)
}
