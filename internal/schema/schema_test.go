package schema

import (
	"encoding/json"
	"strings"
	"testing"
)

func setting(t *testing.T, name string) Setting {
	t.Helper()
	settings, err := Settings()
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range settings {
		if one.Name == name {
			return one
		}
	}
	t.Fatalf("there is no %s", name)
	return Setting{}
}

func read(t *testing.T, text string) any {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestSettingsKnowWhatTheirEntriesAreCalledBy(t *testing.T) {
	for name, key := range map[string]string{
		"pools": "name", "listeners": "address", "limits": "", "access_logs": "", "trusted_proxies": "",
	} {
		if got := setting(t, name).Key; got != key {
			t.Errorf("%s: %q instead of %q", name, got, key)
		}
	}
	if first := setting(t, "pools").Shape.Properties[0].Name; first != "name" {
		t.Errorf("the options should keep their order, but %s is first", first)
	}
}

func TestCheckFindsMistakesAndSaysWhere(t *testing.T) {
	for _, one := range []struct{ setting, value, wrong string }{
		{"pools", `{"name": "a", "servers": ["a:1", {"address": "b:1", "weight": 2}]}`, ""},
		{"pools", `{"name": "a"}`, "servers is missing"},
		{"pools", `{"name": "a", "servers": [{"address": "b:1", "wieght": 2}]}`,
			`servers[0]: there is no option "wieght"`},
		{"pools", `{"name": "a", "servers": [1]}`, "servers[0]: this has to be a text or a table"},
		{"pools", `{"name": "a", "servers": [], "balance": "fair"}`, `balance: "fair" is none of`},
		{"pools", `{"name": "a", "servers": [{"address": "b:1", "weight": 1.5}]}`,
			"servers[0].weight: this has to be a whole number"},
		{"tables", `{"name": "a", "by": "${path}", "entries": {"/a": 1}}`,
			"entries./a: this has to be a text"},
		{"trusted_proxies", `["10.0.0.0/8"]`, ""},
		{"virtual_servers", `{"name": "a", "listen": "a:1", "routes": [{"path": "/", "rules":
			[{"when": "status == 1", "answer": {"status": 503}}]}]}`, ""},
	} {
		err := setting(t, one.setting).Shape.Check(read(t, one.value))
		if one.wrong == "" && err != nil || one.wrong != "" &&
			(err == nil || !strings.Contains(err.Error(), one.wrong)) {
			t.Errorf("%s %s: %v", one.setting, one.value, err)
		}
	}
}

func TestCheckWaitsForWhatIsNotKnownYet(t *testing.T) {
	pool := map[string]any{"name": "a", "servers": []any{Unknown{}}}
	if err := setting(t, "pools").Shape.Check(pool); err != nil {
		t.Error(err)
	}
}
