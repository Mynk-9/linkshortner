package config

import (
	"os"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	os.Clearenv()
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	c := Get()
	if c == nil {
		t.Fatal("Get() returned nil")
	}
	if c.Server.Port != "8080" {
		t.Errorf("Server.Port: got %q", c.Server.Port)
	}
	if c.Store.DBPath != "./data/links.db" {
		t.Errorf("Store.DBPath: got %q", c.Store.DBPath)
	}
	if c.Shortener.MinCustomShortLength != 5 {
		t.Errorf("Shortener.MinCustomShortLength: got %d", c.Shortener.MinCustomShortLength)
	}
	if len(c.Shortener.BlockedWords) == 0 {
		t.Error("Shortener.BlockedWords empty")
	}
}

func TestLoad_FromEnv(t *testing.T) {
	os.Clearenv()
	os.Setenv("SERVER_PORT", "9090")
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	c := Get()
	if c.Server.Port != "9090" {
		t.Errorf("Server.Port: got %q", c.Server.Port)
	}
}

func TestSetForTest(t *testing.T) {
	os.Clearenv()
	Load()
	orig := Get()
	c := &Config{}
	c.Server.Port = "9999"
	restore := SetForTest(c)
	if Get().Server.Port != "9999" {
		t.Errorf("Get().Server.Port: got %q", Get().Server.Port)
	}
	restore()
	if Get() != orig {
		t.Error("restore did not restore original config")
	}
}
