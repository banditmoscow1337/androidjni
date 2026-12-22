package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSplitABIs(t *testing.T) {
	got := splitABIs("arm64-v8a, armeabi-v7a x86_64,arm64-v8a")
	want := []string{"arm64-v8a", "armeabi-v7a", "x86_64"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitABIs = %v, want %v", got, want)
	}
}

func TestNormalizeSOName(t *testing.T) {
	cases := map[string]string{
		"timegrid":            "libtimegrid.so",
		"libtimegrid":         "libtimegrid.so",
		"timegrid.so":         "libtimegrid.so",
		"libnativeforms_demo": "libnativeforms_demo.so",
	}
	for in, want := range cases {
		if got := normalizeSOName(in); got != want {
			t.Errorf("normalizeSOName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCompareVersionStrings(t *testing.T) {
	if compareVersionStrings("27.2.12479018", "28.0.12433566") >= 0 {
		t.Fatal("expected 27.2 < 28.0")
	}
	if compareVersionStrings("26.1.10909125", "26.1.10909125") != 0 {
		t.Fatal("expected equal versions")
	}
	if compareVersionStrings("29.0.0", "28.9.9") <= 0 {
		t.Fatal("expected 29.0.0 > 28.9.9")
	}
}

func TestBuildEnvPage16K(t *testing.T) {
	env := buildEnv([]string{"PATH=/usr/bin", "CGO_LDFLAGS=-L/tmp"}, supportedABIs["arm64-v8a"], "/ndk/clang", true)
	joined := strings.Join(env, "\n")
	for _, want := range []string{
		"GOOS=android",
		"GOARCH=arm64",
		"CGO_ENABLED=1",
		"CC=/ndk/clang",
		"CGO_LDFLAGS=-L/tmp -Wl,-z,max-page-size=16384",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in env:\n%s", want, joined)
		}
	}
}
