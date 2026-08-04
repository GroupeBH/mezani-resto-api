package restaurants

import (
	"reflect"
	"testing"
)

func TestStringArrayRoundTrip(t *testing.T) {
	want := stringArray{"restaurant.manage", `permission,"quoted"`}
	databaseValue, err := want.Value()
	if err != nil {
		t.Fatalf("encode array: %v", err)
	}

	var got stringArray
	if err := got.Scan(databaseValue); err != nil {
		t.Fatalf("decode array: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestStringArrayScansEmptyArray(t *testing.T) {
	var got stringArray
	if err := got.Scan("{}"); err != nil {
		t.Fatalf("decode empty array: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("expected a non-nil empty array, got %#v", got)
	}
}
