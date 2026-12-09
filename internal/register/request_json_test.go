package register

import (
	"reflect"
	"strings"
	"testing"
)

type testBody struct {
	Count int32 `json:"count"`
}

func TestConvertJSONValueToTypeReportsErrors(t *testing.T) {
	tests := []struct {
		name    string
		value   interface{}
		target  reflect.Type
		wantErr string
	}{
		{"struct with a field of the wrong type", map[string]interface{}{"count": "three"}, reflect.TypeOf(testBody{}), "cannot unmarshal"},
		{"number expected", "three", reflect.TypeOf(int32(0)), "expected a number"},
		{"bool expected", "yes", reflect.TypeOf(false), "expected true or false"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := convertJSONValueToType(tt.value, tt.target)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected an error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestConvertJSONValueToTypeValidValues(t *testing.T) {
	got, err := convertJSONValueToType(map[string]interface{}{"count": float64(3)}, reflect.TypeOf(testBody{}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Interface().(testBody).Count != 3 {
		t.Errorf("expected Count 3, got %+v", got.Interface())
	}

	got, err = convertJSONValueToType(float64(5), reflect.TypeOf(int32(0)))
	if err != nil || got.Interface().(int32) != 5 {
		t.Errorf("expected 5 with no error, got %v, %v", got, err)
	}
}
