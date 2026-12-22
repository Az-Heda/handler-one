package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvPickerCreateSwitchDelete(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	coll := h.node("API")
	h.key("ctrl+e")
	h.mustContain("Environment of API", "(no environment)", "New environment")
	h.clickText("New environment")
	h.mustContain("New environment")
	for i := 0; i < 10; i++ {
		h.key("backspace")
	}
	h.typeText("dev")
	h.key("enter")
	if got := h.m.activeEnvName(); got != "dev" {
		t.Fatalf("active = %q", got)
	}
	h.mustContain("env: dev")
	if _, err := os.Stat(filepath.Join(coll.Path, "environments", "dev.yaml")); err != nil {
		t.Errorf("env file: %v", err)
	}
	// Switch back with the keyboard.
	h.key("ctrl+e")
	h.key("up")
	h.key("up")
	h.key("enter")
	if got := h.m.activeEnvName(); got != "" {
		t.Errorf("active = %q after switch", got)
	}
	// Mouse: pick dev again from the status bar.
	h.clickZone("status:env")
	h.mustContain("Environment of API")
	h.clickText("  dev")
	if got := h.m.activeEnvName(); got != "dev" {
		t.Errorf("active = %q after click", got)
	}
	// Delete with a confirm. Cancel is the default.
	h.key("ctrl+e")
	h.clickText("Delete environment")
	h.mustContain("You cannot undo this")
	h.key("enter")
	if h.m.activeEnvName() != "dev" {
		t.Error("the default button must cancel")
	}
	h.key("ctrl+e")
	h.clickText("Delete environment")
	h.clickText("[ Delete ]")
	if h.m.activeEnvName() != "" {
		t.Error("env not deleted")
	}
}

func TestEnvVariablesOverlay(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	coll := h.node("API")
	h.key("ctrl+e")
	h.clickText("New environment")
	for i := 0; i < 10; i++ {
		h.key("backspace")
	}
	h.typeText("dev")
	h.key("enter")
	h.key("alt+e")
	if h.m.overlay == nil {
		t.Fatal("overlay is not open")
	}
	// Find the environment page and add a secret variable.
	for i, l := range h.m.overlay.tabs.Items {
		if strings.Contains(l.Label, "dev") {
			h.m.overlay.tabs.Active = i
		}
	}
	h.m.overlay.onTabs = false
	h.typeText("token")
	h.key("enter")
	h.typeText("s3cret")
	h.key("right")
	h.key("space") // secret
	h.key("ctrl+s")
	h.key("esc")
	if h.m.overlay != nil {
		t.Error("overlay still open")
	}
	env, err := h.ws.LoadEnv(coll.Path, "dev")
	if err != nil || len(env.Variables) != 1 || env.Variables[0].Value != "s3cret" || !env.Variables[0].Secret {
		t.Fatalf("env = %+v, %v", env, err)
	}
}

func TestSearchKeyboardAndMouse(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.key("ctrl+k")
	h.mustContain("Search requests", "health", "list", "create")
	h.typeText("crea")
	h.key("enter")
	if d := h.doc(); d.node.Name != "create" {
		t.Errorf("opened %q", d.node.Name)
	}
	// "/" opens the search when the focus is not on a text field.
	h.m.setFocus(fSidebar)
	h.key("/")
	h.mustContain("Search requests")
	h.typeText("list")
	h.clickText("API / Users")
	if d := h.doc(); d.node.Name != "list" {
		t.Errorf("opened %q", d.node.Name)
	}
	// Esc closes the search.
	h.key("ctrl+k")
	h.key("esc")
	h.mustNotContain("Search requests")
}

func TestMetaOverlayInheritance(t *testing.T) {
	srv, s := echoServer(t)
	h := newHarness(t)
	h.open("API", "health")
	h.setURL(srv.URL)
	h.m.setFocus(fSidebar)
	h.m.reveal(h.node("API").Path)
	h.key("m")
	h.clickText("Settings: headers, auth, variables")
	if h.m.overlay == nil {
		t.Fatal("overlay is not open")
	}
	h.m.overlay.tabs.Active = 0
	h.m.overlay.onTabs = false
	h.typeText("X-Team")
	h.key("enter")
	h.typeText("red")
	h.key("ctrl+s")
	h.key("esc")
	if got := h.node("API").Meta.Headers; len(got) != 1 || got[0].Value != "red" {
		t.Fatalf("meta headers = %+v", got)
	}
	h.m.reloadFromDisk()
	h.open("API", "health")
	h.send()
	if r, _ := s.get(); r == nil || r.Header.Get("X-Team") != "red" {
		t.Errorf("inherited header missing: %v", r)
	}
}

func TestSecretNotInPlainFile(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	coll := h.node("API")
	h.key("ctrl+e")
	h.clickText("New environment")
	for i := 0; i < 10; i++ {
		h.key("backspace")
	}
	h.typeText("dev")
	h.key("enter")
	h.key("alt+e")
	h.m.overlay.tabs.Active = 1
	h.m.overlay.onTabs = false
	h.typeText("pw")
	h.key("enter")
	h.typeText("topsecret")
	h.key("right")
	h.key("space")
	h.key("ctrl+s")
	raw, err := os.ReadFile(filepath.Join(coll.Path, "environments", "dev.yaml"))
	if err != nil || strings.Contains(string(raw), "topsecret") {
		t.Errorf("plain file: %q %v", raw, err)
	}
	sec, err := os.ReadFile(filepath.Join(coll.Path, "environments", "dev.secrets.yaml"))
	if err != nil || !strings.Contains(string(sec), "topsecret") {
		t.Errorf("secrets file: %q %v", sec, err)
	}
	h.mustNotContain("topsecret")
}
