package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProfileFolderCodeMatchesOutputMessenger(t *testing.T) {
	cases := []struct {
		userID int64
		want   string
	}{
		{87, "IHAAA"},
		{101, "BABAAA"},
		{54, "FEAAA"},
		{9, "JAAA"},
		{0, ""},
	}
	for _, tc := range cases {
		if got := profileFolderCode(tc.userID); got != tc.want {
			t.Fatalf("profileFolderCode(%d) = %q, want %q", tc.userID, got, tc.want)
		}
	}
}

func TestAccountSwitchUsesServerUserProfileDirectory(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())

	for _, code := range []string{"IHAAA", "JAAA"} {
		if readOutputMessengerSetting("FOLDERPATH"+code) != "" {
			t.Skipf("Output Messenger registry redirects FOLDERPATH%s", code)
		}
	}

	root := filepath.Join(appData, "Output Messenger")
	markDir := filepath.Join(root, "IHAAA")
	if err := os.MkdirAll(filepath.Join(markDir, "Log"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(markDir, "Log", "OMLog.db3"), []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Logging in as server user 9 (Eulysis) must use Output Messenger's JAAA
	// profile folder, not reuse the existing IHAAA profile from user 87.
	eulysisDir := resolveLoginProfileDir("", 9)
	wantEulysis := filepath.Join(root, "JAAA")
	if eulysisDir != wantEulysis {
		t.Fatalf("resolveLoginProfileDir(user 9) = %q, want %q", eulysisDir, wantEulysis)
	}
	if !hasOMLogDB(wantEulysis) {
		t.Fatalf("new account profile missing Log/OMLog.db3 at %q", wantEulysis)
	}

	if got := resolveLoginProfileDir("", 87); got != markDir {
		t.Fatalf("resolveLoginProfileDir(user 87) = %q, want existing %q", got, markDir)
	}

	if got := resolveStartupProfileDir("", 9); got != wantEulysis {
		t.Fatalf("resolveStartupProfileDir(saved user 9) = %q, want %q", got, wantEulysis)
	}
}

func TestStartupProfileLegacyFallbackOnlyWithoutUserID(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())

	for _, code := range []string{"IHAAA", "FEAAA"} {
		if readOutputMessengerSetting("FOLDERPATH"+code) != "" {
			t.Skipf("Output Messenger registry redirects FOLDERPATH%s", code)
		}
	}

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

	if got := resolveStartupProfileDir("", 0); got != latestDir {
		t.Fatalf("legacy startup fallback = %q, want latest %q", got, latestDir)
	}
	if got := resolveStartupProfileDir("", 87); got != latestDir {
		t.Fatalf("startup for saved user 87 = %q, want %q", got, latestDir)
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
