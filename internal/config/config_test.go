package config

import (
	"testing"
)

func setEnv(t *testing.T, pairs map[string]string) {
	t.Helper()
	for key, value := range pairs {
		t.Setenv(key, value)
	}
}

func TestParsePairs(t *testing.T) {
	setEnv(t, map[string]string{
		"FOLDER_PAIR_MAIN":  "/data/src:/data/dest",
		"FOLDER_PAIR_MINI":  "/mini/src:/mini/dest",
		"FOLDER_PAIR_OTHER": "/other/src:/other/dest",
	})

	config := GetServerConfigs()

	wantNames := []string{"main", "mini", "other"}
	if len(config.Pairs) != len(wantNames) {
		t.Fatalf("expected %d pairs, got %d: %+v", len(wantNames), len(config.Pairs), config.Pairs)
	}
	for i, name := range wantNames {
		if config.Pairs[i].Name != name {
			t.Fatalf("expected pair %d to be %q, got %q", i, name, config.Pairs[i].Name)
		}
	}
	if config.Pairs[0].SrcFolder != "/data/src" || config.Pairs[0].DestFolder != "/data/dest" {
		t.Fatalf("unexpected paths: %+v", config.Pairs[0])
	}
}

func TestParsePairsNameCaseInsensitive(t *testing.T) {
	setEnv(t, map[string]string{
		"FOLDER_PAIR_Movies": "/src:/dest",
	})

	config := GetServerConfigs()
	if len(config.Pairs) != 1 || config.Pairs[0].Name != "movies" {
		t.Fatalf("unexpected pairs: %+v", config.Pairs)
	}
}

func TestParsePairsMissing(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic without pairs")
		}
	}()
	GetServerConfigs()
}

func TestParsePairsInvalidFormat(t *testing.T) {
	for _, value := range []string{"no-separator", ":/dest", "/src:"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected panic for %q", value)
				}
			}()
			setEnv(t, map[string]string{"FOLDER_PAIR_MAIN": value})
			GetServerConfigs()
		}()
	}
}

func TestParsePairsInvalidName(t *testing.T) {
	for _, name := range []string{"FOLDER_PAIR_2BAD", "FOLDER_PAIR_HAS-HYPHEN", "FOLDER_PAIR_HAS.DOT"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("expected panic for %q", name)
				}
			}()
			setEnv(t, map[string]string{name: "/src:/dest"})
			GetServerConfigs()
		}()
	}
}

func TestParsePairsDuplicate(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for duplicate pair names")
		}
	}()
	setEnv(t, map[string]string{
		"FOLDER_PAIR_MAIN": "/src:/dest",
		"FOLDER_PAIR_main": "/src2:/dest2",
	})
	GetServerConfigs()
}
