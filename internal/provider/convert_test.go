package provider

import (
	"encoding/json"
	"testing"

	"github.com/Limentin/iac/internal/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestJSONComesBackAsItWas(t *testing.T) {
	value := map[string]any{
		"text": "a", "yes": true, "number": json.Number("1.5"), "large": json.Number("9007199254740993"),
		"list": []any{"a", map[string]any{"b": json.Number("2")}}, "empty": map[string]any{},
	}
	there, err := toTerraform(value, tftypes.DynamicPseudoType)
	if err != nil {
		t.Fatal(err)
	}
	back, err := fromTerraform(there)
	if err != nil || !isSame(value, back) {
		t.Errorf("%v instead of %v: %v", back, value, err)
	}
}

func TestWhatIsNotSetIsLeftOut(t *testing.T) {
	kind := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"path": tftypes.String, "seconds": tftypes.Number,
	}}
	there, err := toTerraform(map[string]any{"path": "/"}, kind)
	if err != nil {
		t.Fatal(err)
	}
	back, err := fromTerraform(there)
	if err != nil || !isSame(back, map[string]any{"path": "/"}) {
		t.Errorf("%v: %v", back, err)
	}
}

func TestAnotherTypeThanExpectedIsAnErrorAndNoPanic(t *testing.T) {
	for _, one := range []struct {
		value  any
		wanted tftypes.Type
	}{
		{"a", tftypes.Number},
		{json.Number("1"), tftypes.String},
		{[]any{"a"}, tftypes.String},
		{[]any{true}, tftypes.List{ElementType: tftypes.String}},
		{map[string]any{"a": "b"}, tftypes.Bool},
	} {
		if there, err := toTerraform(one.value, one.wanted); err == nil {
			t.Errorf("%v became %v", one.value, there)
		}
	}
}

func TestNumbersAreComparedByValue(t *testing.T) {
	if !isSame(json.Number("5"), json.Number("5.0")) || isSame(json.Number("5"), json.Number("5.1")) {
		t.Error("5 is 5.0 and not 5.1")
	}
	if isSame([]any{"a"}, []any{"a", "b"}) || isSame(map[string]any{"a": nil}, map[string]any{}) {
		t.Error("the lengths differ")
	}
}

func TestASecretIsNotPrinted(t *testing.T) {
	settings, err := schema.Settings()
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range settings {
		if one.Name != "quic" {
			continue
		}
		all := attributes(one.Shape.Real())
		if !all["server_id_key"].IsSensitive() || all["server_id"].IsSensitive() {
			t.Fatal("only the key is a secret")
		}
		return
	}
	t.Fatal("there is no quic")
}
