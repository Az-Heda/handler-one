package model

import "testing"

func TestValidateNormalizes(t *testing.T) {
	c := Connection{Name: " web ", Host: " h ", User: " u "}
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if c.Name != "web" || c.Host != "h" || c.User != "u" {
		t.Errorf("fields not trimmed: %+v", c)
	}
	if c.Port != DefaultPort || c.AuthMethod != AuthPassword {
		t.Errorf("defaults not set: %+v", c)
	}
}

func TestValidateKey(t *testing.T) {
	c := Connection{Name: "n", Host: "h", User: "u", AuthMethod: AuthKey, KeyPath: "/k"}
	if err := c.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
	// An empty key path is valid: the client uses the ssh-agent and the default keys.
	c.KeyPath = " "
	if err := c.Validate(); err != nil || c.KeyPath != "" {
		t.Errorf("empty key path: error %v, path %q", err, c.KeyPath)
	}
}
