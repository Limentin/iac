package provider

import (
	"encoding/json"
	"fmt"
	"math/big"
	"reflect"

	"github.com/Limentin/iac/internal/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// fromTerraform turns a value of Terraform into JSON. What isn't set is nil, and is left out of
// tables, because the gateway knows no null.
func fromTerraform(value tftypes.Value) (any, error) {
	if !value.IsKnown() {
		return schema.Unknown{}, nil
	}
	if value.IsNull() {
		return nil, nil
	}
	switch kind := value.Type(); {
	case kind.Is(tftypes.String):
		var text string
		err := value.As(&text)
		return text, err
	case kind.Is(tftypes.Bool):
		var is bool
		err := value.As(&is)
		return is, err
	case kind.Is(tftypes.Number):
		number := new(big.Float)
		err := value.As(&number)
		return numberOf(number), err
	case kind.Is(tftypes.Object{}), kind.Is(tftypes.Map{}):
		var table map[string]tftypes.Value
		if err := value.As(&table); err != nil {
			return nil, err
		}
		return tableFrom(table)
	default:
		var list []tftypes.Value
		if err := value.As(&list); err != nil {
			return nil, err
		}
		values := make([]any, 0, len(list))
		for _, one := range list {
			inside, err := fromTerraform(one)
			if err != nil {
				return nil, err
			}
			values = append(values, inside)
		}
		return values, nil
	}
}

func tableFrom(table map[string]tftypes.Value) (map[string]any, error) {
	values := make(map[string]any, len(table))
	for name, one := range table {
		inside, err := fromTerraform(one)
		if err != nil {
			return nil, err
		}
		if inside != nil {
			values[name] = inside
		}
	}
	return values, nil
}

func numberOf(number *big.Float) json.Number {
	if number.IsInt() {
		return json.Number(number.Text('f', 0))
	}
	return json.Number(number.Text('g', -1))
}

// toTerraform turns JSON into a value of the wanted type.
func toTerraform(value any, wanted tftypes.Type) (tftypes.Value, error) {
	if value == nil {
		return tftypes.NewValue(wanted, nil), nil
	}
	if wanted.Is(tftypes.DynamicPseudoType) {
		wanted = typeOf(value)
	}
	switch value := value.(type) {
	case string:
		return checked(wanted, tftypes.String, value)
	case bool:
		return checked(wanted, tftypes.Bool, value)
	case json.Number:
		number, _, err := big.ParseFloat(value.String(), 10, 512, big.ToNearestEven)
		if err != nil {
			return tftypes.Value{}, err
		}
		return checked(wanted, tftypes.Number, number)
	case []any:
		values := make([]tftypes.Value, 0, len(value))
		for index, one := range value {
			inside, err := toTerraform(one, elementOf(wanted, index))
			if err != nil {
				return tftypes.Value{}, err
			}
			values = append(values, inside)
		}
		return checked(wanted, nil, values)
	case map[string]any:
		return tableTo(value, wanted)
	default:
		return tftypes.Value{}, fmt.Errorf("%T is no JSON", value)
	}
}

func tableTo(table map[string]any, wanted tftypes.Type) (tftypes.Value, error) {
	values := map[string]tftypes.Value{}
	object, isObject := wanted.(tftypes.Object)
	names := make(map[string]tftypes.Type, len(table))
	if isObject {
		names = object.AttributeTypes
	} else if all, ok := wanted.(tftypes.Map); ok {
		for name := range table {
			names[name] = all.ElementType
		}
	}
	for name, kind := range names {
		inside, err := toTerraform(table[name], kind)
		if err != nil {
			return tftypes.Value{}, fmt.Errorf("%s: %w", name, err)
		}
		values[name] = inside
	}
	return checked(wanted, nil, values)
}

// checked never panics, unlike tftypes.NewValue: the config may hold what this provider is too old
// for.
func checked(wanted, kind tftypes.Type, value any) (tftypes.Value, error) {
	if kind != nil && !wanted.Is(kind) {
		return tftypes.Value{}, fmt.Errorf("the gateway has %s where %s was expected", kind, wanted)
	}
	if err := tftypes.ValidateValue(wanted, value); err != nil {
		return tftypes.Value{}, err
	}
	return tftypes.NewValue(wanted, value), nil
}

func elementOf(wanted tftypes.Type, index int) tftypes.Type {
	switch wanted := wanted.(type) {
	case tftypes.List:
		return wanted.ElementType
	case tftypes.Tuple:
		if index < len(wanted.ElementTypes) {
			return wanted.ElementTypes[index]
		}
	}
	return tftypes.DynamicPseudoType
}

// typeOf is the type that Terraform itself gives to such a value when somebody writes it down.
func typeOf(value any) tftypes.Type {
	switch value := value.(type) {
	case string:
		return tftypes.String
	case bool:
		return tftypes.Bool
	case json.Number:
		return tftypes.Number
	case []any:
		types := make([]tftypes.Type, 0, len(value))
		for _, one := range value {
			types = append(types, typeOf(one))
		}
		return tftypes.Tuple{ElementTypes: types}
	case map[string]any:
		types := make(map[string]tftypes.Type, len(value))
		for name, one := range value {
			types[name] = typeOf(one)
		}
		return tftypes.Object{AttributeTypes: types}
	default:
		return tftypes.DynamicPseudoType
	}
}

// isSame compares JSON. 5 and 5.0 are the same number.
func isSame(one, other any) bool {
	switch one := one.(type) {
	case json.Number:
		other, ok := other.(json.Number)
		if !ok {
			return false
		}
		first, _, err := big.ParseFloat(one.String(), 10, 512, big.ToNearestEven)
		second, _, wrong := big.ParseFloat(other.String(), 10, 512, big.ToNearestEven)
		return err == nil && wrong == nil && first.Cmp(second) == 0
	case []any:
		other, ok := other.([]any)
		if !ok || len(one) != len(other) {
			return false
		}
		for index := range one {
			if !isSame(one[index], other[index]) {
				return false
			}
		}
		return true
	case map[string]any:
		other, ok := other.(map[string]any)
		if !ok || len(one) != len(other) {
			return false
		}
		for name := range one {
			if inside, ok := other[name]; !ok || !isSame(one[name], inside) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(one, other)
	}
}
