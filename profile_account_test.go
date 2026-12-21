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

func TestLegacyUsernameProfileMigratesOnDirectUpgrade(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if readOutputMessengerSetting("FOLDERPATHCEAAA") != "" {
		t.Skip("Output Messenger registry redirects FOLDERPATHCEAAA")
	}

	legacyDir := filepath.Join(appData, "Output Messenger", "JOSHUA_LOREZCO")
	ensureOMProfileDir(legacyDir)
	upsertOMLogMessage(legacyDir, "joshua_lorezco", Message{
		MessageID: "OLD-NOV-1",
		Date:      "2026-11-15",
		Time:      "10:00:00",
		From:      "Alice",
		To:        "Joshua",
		Message:   "November history",
	})
	upsertOMLogMessage(legacyDir, "joshua_lorezco", Message{
		MessageID: "OLD-DEC-1",
		Date:      "2026-12-18",
		Time:      "14:30:00",
		From:      "Bob",
		To:        "Joshua",
		Message:   "December history",
	})

	dir, migrated := resolveLoginProfileDirForUser("", 24, "joshua_lorezco")
	wantDir := filepath.Join(appData, "Output Messenger", "CEAAA")
	if dir != wantDir {
		t.Fatalf("resolveLoginProfileDirForUser = %q, want %q", dir, wantDir)
	}
	if !migrated {
		t.Fatal("expected migrated=true on first upgrade from legacy username profile")
	}

	_, _, msgs, err := fetchMonthsMessages(dir, newMetadataCache(), 2)
	if err != nil {
		t.Fatalf("fetchMonthsMessages: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("loaded %d messages after migration, want 2", len(msgs))
	}

	// Second login must be idempotent (migrated=false).
	_, migratedAgain := resolveLoginProfileDirForUser("", 24, "joshua_lorezco")
	if migratedAgain {
		t.Fatal("expected migrated=false on repeat login")
	}
}

func TestLegacyUsernameProfileMergesIntoExistingSplitProfile(t *testing.T) {
	appData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if readOutputMessengerSetting("FOLDERPATHCEAAA") != "" {
		t.Skip("Output Messenger registry redirects FOLDERPATHCEAAA")
	}

	// Legacy pre-v0.13.22 profile with full history.
	legacyDir := filepath.Join(appData, "Output Messenger", "JOSHUA_LOREZCO")
	ensureOMProfileDir(legacyDir)
	upsertOMLogMessage(legacyDir, "joshua_lorezco", Message{
		MessageID: "OLD-1",
		Date:      "2026-12-10",
		Time:      "09:00:00",
		From:      "Alice",
		To:        "Joshua",
		Message:   "Old DM",
	})
	upsertOMLogMessage(legacyDir, "joshua_lorezco", Message{
		MessageID: "DUP-1",
		Date:      "2026-12-21",
		Time:      "08:30:00",
		From:      "Bob",
		To:        "Joshua",
		Message:   "Duplicate message",
	})

	// Simulate user already having run v0.13.23 which created CEAAA with today's messages.
	targetDir := filepath.Join(appData, "Output Messenger", "CEAAA")
	ensureOMProfileDir(targetDir)
	upsertOMLogMessage(targetDir, "joshua_lorezco", Message{
		MessageID: "DUP-1",
		Date:      "2026-12-21",
		Time:      "08:30:00",
		From:      "Bob",
		To:        "Joshua",
		Message:   "Duplicate message",
	})
	upsertOMLogMessage(targetDir, "joshua_lorezco", Message{
		MessageID: "NEW-TODAY-1",
		Date:      "2026-12-21",
		Time:      "08:45:00",
		From:      "Charlie",
		To:        "Joshua",
		Message:   "New message after v0.13.23",
	})

	dir, migrated := resolveLoginProfileDirForUser("", 24, "joshua_lorezco")
	if dir != targetDir {
		t.Fatalf("dir = %q, want %q", dir, targetDir)
	}
	if !migrated {
		t.Fatal("expected migrated=true when merging legacy rows into split profile")
	}

	_, _, msgs, err := fetchMonthsMessages(dir, newMetadataCache(), 2)
	if err != nil {
		t.Fatalf("fetchMonthsMessages: %v", err)
	}
	if len(msgs) != 3 {
		t.Fatalf("loaded %d messages after merge, want 3 (OLD-1, DUP-1, NEW-TODAY-1)", len(msgs))
	}
	if msgs[0].MessageID != "OLD-1" || msgs[1].MessageID != "DUP-1" || msgs[2].MessageID != "NEW-TODAY-1" {
		t.Fatalf("unexpected merged order/ids: [%s, %s, %s]", msgs[0].MessageID, msgs[1].MessageID, msgs[2].MessageID)
	}
}

func TestOfficialProfileDirFindsLocalAppDataExistingCode(t *testing.T) {
	appData := t.TempDir()
	localAppData := t.TempDir()
	t.Setenv("APPDATA", appData)
	t.Setenv("LOCALAPPDATA", localAppData)
	if readOutputMessengerSetting("FOLDERPATHCEAAA") != "" {
		t.Skip("Output Messenger registry redirects FOLDERPATHCEAAA")
	}

	localProfile := filepath.Join(localAppData, "Output Messenger", "CEAAA")
	ensureOMProfileDir(localProfile)

	if got := officialOMProfileDir(24); got != localProfile {
		t.Fatalf("officialOMProfileDir(24) = %q, want %q", got, localProfile)
	}
}
