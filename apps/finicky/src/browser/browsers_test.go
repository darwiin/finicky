package browser

import (
	"encoding/json"
	"testing"
)

// Checks that the embedded browsers.json declares Brave Origin with the expected values.
//   - Without this entry, resolveBrowserProfileArgs ignores the profile at launch and
//     GetProfilesForBrowser returns an empty list (no profile selector in the UI).
//   - Each identifier those functions match on (ID, AppName) must resolve to exactly one
//     entry: a collision would hide the expected one.
//   - The real calls to both functions are not tested: the home directory comes from
//     NSHomeDirectory (cgo) and cannot be substituted without changing application code.
func TestBraveOriginDeclaredInBrowsersJson(t *testing.T) {
	var browsers []browserInfo
	if err := json.Unmarshal(browsersJsonData, &browsers); err != nil {
		t.Fatalf("embedded browsers.json is not valid: %v", err)
	}

	const (
		wantID      = "com.brave.Browser.origin"
		wantAppName = "Brave Origin"
	)

	for _, identifier := range []string{wantID, wantAppName} {
		var matches []browserInfo
		for _, b := range browsers {
			if b.ID == identifier || b.AppName == identifier {
				matches = append(matches, b)
			}
		}

		if len(matches) != 1 {
			t.Fatalf("identifier %q: expected exactly 1 matching entry in browsers.json, got %d", identifier, len(matches))
		}

		got := matches[0]
		if got.ID != wantID {
			t.Errorf("identifier %q: id = %q, want %q", identifier, got.ID, wantID)
		}
		if got.AppName != wantAppName {
			t.Errorf("identifier %q: app_name = %q, want %q", identifier, got.AppName, wantAppName)
		}
		if got.Type != "Chromium" {
			t.Errorf("identifier %q: type = %q, want %q", identifier, got.Type, "Chromium")
		}
		if got.ConfigDirRelative != "BraveSoftware/Brave-Origin" {
			t.Errorf("identifier %q: config_dir_relative = %q, want %q", identifier, got.ConfigDirRelative, "BraveSoftware/Brave-Origin")
		}
	}
}
