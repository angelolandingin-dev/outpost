package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEnsureOMProfileDirReusesLatestExistingProfile(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())

	root := filepath.Join(appData, "Output Messenger")
	oldDir := filepath.Join(root, "FEAAA")
	latestDir := filepath.Join(root, "IHAAA")
	for _, dir := range []string{oldDir, latestDir} {
		if err := os.MkdirAll(filepath.Join(dir, "Log"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "Log", "OMLog.db3"), []byte("existing"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	oldTime := time.Now().Add(-time.Hour)
	_ = os.Chtimes(filepath.Join(oldDir, "Log", "OMLog.db3"), oldTime, oldTime)

	if got := ensureOMProfileDir("", "any_user"); got != latestDir {
		t.Fatalf("ensureOMProfileDir = %q, want latest %q", got, latestDir)
	}
}

func TestApplyLoginSettingsCapturesAccountIdentity(t *testing.T) {
	c := &XMPPClient{username: "angelo_landingin"}
	c.applyLoginSettings("1^87^87@a^angelo_landingin^Mark Angelo Landingin^Developer^^^^")

	if got := c.AccountUserID(); got != 87 {
		t.Fatalf("AccountUserID() = %d, want 87", got)
	}
	if got := c.SelfDisplayName(); got != "Mark Angelo Landingin" {
		t.Fatalf("SelfDisplayName() = %q", got)
	}

	jidOnly := &XMPPClient{username: "eulysis", myJID: "9@a/om"}
	if got := jidOnly.AccountUserID(); got != 9 {
		t.Fatalf("fallback AccountUserID() = %d, want 9", got)
	}
}

func TestExtractSuccessDetailPrefersAttribute(t *testing.T) {
	raw := `<success xmlns="urn:ietf:params:xml:ns:xmpp-sasl" Detail="1^87^87@a^angelo_landingin^Mark >K>Angelo^">text fallback</success>`
	dec := xml.NewDecoder(strings.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		t.Fatal(err)
	}
	se, ok := tok.(xml.StartElement)
	if !ok {
		t.Fatalf("first token is %T, want xml.StartElement", tok)
	}
	c := &XMPPClient{}
	c.applyLoginSettings(extractSuccessDetail(dec, se))
	if c.AccountUserID() != 87 || c.SelfDisplayName() != "Mark ^Angelo" {
		t.Fatalf("identity = (%d, %q), want (87, %q)", c.AccountUserID(), c.SelfDisplayName(), "Mark ^Angelo")
	}
}
