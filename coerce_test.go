package goconf

import (
	"flag"
	"reflect"
	"testing"
)

func TestCoerceUnsignedIntegers(t *testing.T) {
	tests := []struct {
		name   string
		value  interface{}
		target interface{}
		want   interface{}
	}{
		{"uint", "42", uint(0), uint(42)},
		{"uint8 maximum", "255", uint8(0), uint8(255)},
		{"uint16 maximum", "65535", uint16(0), uint16(65535)},
		{"uint32 maximum", "4294967295", uint32(0), uint32(4294967295)},
		{"uint64 maximum", "18446744073709551615", uint64(0), uint64(18446744073709551615)},
		{"uintptr", "42", uintptr(0), uintptr(42)},
		{"non-negative signed integer", int64(42), uint64(0), uint64(42)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := coerce(tt.value, tt.target, "")
			if err != nil {
				t.Fatalf("coerce(%v, %T) returned an error: %v", tt.value, tt.target, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("coerce(%v, %T) = %#v, want %#v", tt.value, tt.target, got, tt.want)
			}
		})
	}
}

func TestCoerceUnsignedIntegersRejectInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		value  interface{}
		target interface{}
	}{
		{"negative string", "-1", uint64(0)},
		{"negative integer", int64(-1), uint64(0)},
		{"uint8 overflow", "256", uint8(0)},
		{"uint16 overflow", "65536", uint16(0)},
		{"uint32 overflow", "4294967296", uint32(0)},
		{"uint64 overflow", "18446744073709551616", uint64(0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := coerce(tt.value, tt.target, ""); err == nil {
				t.Errorf("coerce(%v, %T) unexpectedly succeeded", tt.value, tt.target)
			}
		})
	}
}

func TestCoerceUnsignedIntegerFlag(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	if err := coerceAutoSet(uint32(0), uint32(0), fs, "value"); err != nil {
		t.Fatalf("coerceAutoSet returned an error: %v", err)
	}
	if err := fs.Set("value", "4294967295"); err != nil {
		t.Fatalf("setting uint32 maximum returned an error: %v", err)
	}

	got, err := coerce(fs.Lookup("value").Value.String(), uint32(0), "")
	if err != nil {
		t.Fatalf("coerce returned an error: %v", err)
	}
	if got != uint32(4294967295) {
		t.Errorf("coerce flag value = %v, want %v", got, uint32(4294967295))
	}
}
