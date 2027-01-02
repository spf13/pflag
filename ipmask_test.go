package pflag

import (
	"net"
	"reflect"
	"testing"
)

func TestParseIPv4Mask(t *testing.T) {
	for _, input := range []string{"255.255.255.0", "ffffff00", "FfFfFf00", "::ffff:255.255.255.0"} {
		if got := ParseIPv4Mask(input); !reflect.DeepEqual(got, net.IPv4Mask(255, 255, 255, 0)) {
			t.Errorf("ParseIPv4Mask(%q) = %v, want ffffff00", input, got)
		}
	}
	for _, input := range []string{"::", "2001:db8::1", "ffff_ff0", "ffffff_0", "fffffff", "ffffffgg"} {
		if got := ParseIPv4Mask(input); got != nil {
			t.Errorf("ParseIPv4Mask(%q) = %v, want nil", input, got)
		}
	}
}

func TestIPMaskRejectsIPv6(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)
	mask := f.IPMask("mask", net.IPv4Mask(255, 255, 255, 0), "IPv4 mask")
	if err := f.Set("mask", "2001:db8::1"); err == nil {
		t.Fatal("expected an error for an IPv6 mask")
	}
	if !reflect.DeepEqual(*mask, net.IPv4Mask(255, 255, 255, 0)) {
		t.Fatalf("invalid input changed the mask to %v", *mask)
	}
}

func TestGetIPv4MaskNilDefault(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)
	f.IPMask("mask", nil, "optional IPv4 mask")
	if err := f.Parse(nil); err != nil {
		t.Fatal(err)
	}
	got, err := f.GetIPv4Mask("mask")
	if err != nil || got != nil {
		t.Fatalf("GetIPv4Mask with nil default = (%v, %v), want (nil, nil)", got, err)
	}

	if err := f.Set("mask", "<nil>"); err == nil {
		t.Fatal("expected an error for a literal <nil> argument")
	}
	if err := f.Set("mask", "0.0.0.0"); err != nil {
		t.Fatal(err)
	}
	got, err = f.GetIPv4Mask("mask")
	if err != nil || !reflect.DeepEqual(got, net.IPv4Mask(0, 0, 0, 0)) {
		t.Fatalf("GetIPv4Mask with explicit zero mask = (%v, %v), want (00000000, nil)", got, err)
	}
}
