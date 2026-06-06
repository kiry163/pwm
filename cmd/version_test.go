package cmd

import "testing"

func TestVersionString(t *testing.T) {
	got := versionString("v1.2.3")
	want := "pwm v1.2.3"
	if got != want {
		t.Fatalf("versionString() = %q, want %q", got, want)
	}
}
