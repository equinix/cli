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

// fakeBuilder mimics an SDK request builder with a single body setter.
type fakeBuilder struct {
	body *testBody
}

func (r fakeBuilder) Body(b testBody) fakeBuilder {
	r.body = &b
	return r
}

func (r fakeBuilder) Execute() (*testBody, error) { return r.body, nil }

// fakeTwoBodyBuilder has two struct setters, so an unwrapped body is ambiguous.
type fakeTwoBodyBuilder struct{}

func (r fakeTwoBodyBuilder) First(_ testBody) fakeTwoBodyBuilder  { return r }
func (r fakeTwoBodyBuilder) Second(_ testBody) fakeTwoBodyBuilder { return r }

func applyToFake(t *testing.T, data map[string]interface{}) (fakeBuilder, error) {
	t.Helper()
	got, err := applyJSONToRequestBuilder(reflect.ValueOf(fakeBuilder{}), data)
	if err != nil {
		return fakeBuilder{}, err
	}
	return got.Interface().(fakeBuilder), nil
}

func TestApplyJSONToRequestBuilderWrappedBody(t *testing.T) {
	got, err := applyToFake(t, map[string]interface{}{"body": map[string]interface{}{"count": float64(3)}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.body == nil || got.body.Count != 3 {
		t.Errorf("expected the wrapped body to be applied, got %+v", got.body)
	}
}

// The help text says --request takes "optional JSON payload fields", so the
// body's own fields must work without the setter-name wrapper.
func TestApplyJSONToRequestBuilderUnwrappedBody(t *testing.T) {
	got, err := applyToFake(t, map[string]interface{}{"count": float64(3)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.body == nil || got.body.Count != 3 {
		t.Errorf("expected the unwrapped body to be applied, got %+v", got.body)
	}
}

func TestApplyJSONToRequestBuilderUnknownKey(t *testing.T) {
	_, err := applyToFake(t, map[string]interface{}{
		"body":  map[string]interface{}{"count": float64(3)},
		"bogus": true,
	})
	if err == nil || !strings.Contains(err.Error(), `"bogus"`) || !strings.Contains(err.Error(), "body") {
		t.Errorf("expected an error naming the unknown key and the valid ones, got %v", err)
	}
}

func TestApplyJSONToRequestBuilderAmbiguousUnwrappedBody(t *testing.T) {
	_, err := applyJSONToRequestBuilder(reflect.ValueOf(fakeTwoBodyBuilder{}), map[string]interface{}{"count": float64(3)})
	if err == nil || !strings.Contains(err.Error(), "first") || !strings.Contains(err.Error(), "second") {
		t.Errorf("expected an error listing both setters, got %v", err)
	}
}
