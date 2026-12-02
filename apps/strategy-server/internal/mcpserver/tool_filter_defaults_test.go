package mcpserver

import "testing"

func TestParseDefaultCategoriesUnsetIsCoreOnly(t *testing.T) {
	got := parseDefaultCategories("")
	if len(got) != 1 || !got[CategoryCore] {
		t.Fatalf("unset env: want {core}, got %v", got)
	}
}

func TestParseDefaultCategoriesAll(t *testing.T) {
	got := parseDefaultCategories("all")
	for _, c := range CategoryOrder {
		if !got[c] {
			t.Fatalf("all: missing %q", c)
		}
	}
}

func TestParseDefaultCategoriesListSkipsUnknown(t *testing.T) {
	got := parseDefaultCategories(" Authoring, admin ,nope,")
	if !got[CategoryCore] || !got[CategoryAuthoring] || !got[CategoryAdmin] {
		t.Fatalf("list: want core+authoring+admin, got %v", got)
	}
	if got["nope"] || len(got) != 3 {
		t.Fatalf("list: unknown name must be skipped, got %v", got)
	}
}

func TestNewSessionGetsDefaults(t *testing.T) {
	t.Setenv(DefaultToolCategoriesEnv, "authoring")
	s := newToolFilterState()
	act := s.activeCategories("fresh-session")
	if !act[CategoryCore] || !act[CategoryAuthoring] || act[CategoryAdmin] {
		t.Fatalf("fresh session: want core+authoring, got %v", act)
	}
	// set_tool_filter still replaces the set, keeping core.
	s.setCategories("fresh-session", []string{CategoryAdmin})
	act = s.activeCategories("fresh-session")
	if act[CategoryAuthoring] || !act[CategoryAdmin] || !act[CategoryCore] {
		t.Fatalf("after setCategories: want core+admin, got %v", act)
	}
	// activate on an unseen session starts from the defaults.
	if !s.activate("other", CategoryAdmin) {
		t.Fatal("activate should report a change")
	}
	act = s.activeCategories("other")
	if !act[CategoryAuthoring] || !act[CategoryAdmin] {
		t.Fatalf("activate on new session: want defaults+admin, got %v", act)
	}
}

func TestDefaultIsCoreOnlyWhenEnvUnset(t *testing.T) {
	t.Setenv(DefaultToolCategoriesEnv, "")
	s := newToolFilterState()
	act := s.activeCategories("x")
	if len(act) != 1 || !act[CategoryCore] {
		t.Fatalf("env unset: want {core}, got %v", act)
	}
}
