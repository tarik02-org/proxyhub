package util

import (
	"testing"

	"github.com/gobwas/glob"
	"github.com/mitchellh/mapstructure"
)

func TestStringToGlobHookFunc(t *testing.T) {
	var config struct {
		Whitelist []*glob.Pattern
	}

	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook: StringToGlobHookFunc('.', ':'),
		Result:     &config,
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := decoder.Decode(map[string]any{
		"whitelist": []string{"{*.,}example.com:{80,443}"},
	}); err != nil {
		t.Fatal(err)
	}

	if len(config.Whitelist) != 1 {
		t.Fatalf("got %d patterns, want 1", len(config.Whitelist))
	}

	for target, want := range map[string]bool{
		"example.com:443":       true,
		"www.example.com:80":    true,
		"www.example.com:22":    false,
		"a.b.example.com:443":   false,
		"evilexample.com:443":   false,
		"example.com.evil:443":  false,
		"www.example.com":       false,
		"www.example.com:80:80": false,
	} {
		if got := config.Whitelist[0].Match(target); got != want {
			t.Errorf("Match(%q) = %v, want %v", target, got, want)
		}
	}
}
