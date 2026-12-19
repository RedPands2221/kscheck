package errdb

import (
	"strings"
	"testing"
)

func TestAnalyzeSignaturesAndDecoders(t *testing.T) {
	cases := []struct {
		input      string
		wantPrefix string
		wantAction string
	}{
		{"Application load error V:0000065432", "steam_load_error", "validate_game"},
		{"DXGI error 0x887A0005 device removed", "hr_0x887a0005", "clean_shaders"},
		{"Unhandled exception 0xc000007b", "nt_0xc000007b", "validate_228980"},
		{"HRESULT failed with 0x80071234", "hex_0x80071234", "validate_game"},
		{"Vulkan failed: VK_ERROR_DEVICE_LOST", "vk_vk_error_device_lost", "clean_shaders"},
		{"Steam EResult: 84", "eresult_84", ""},
		{"Process exited with code 137", "sig_137", ""},
		{"esync: open failed EMFILE", "errno_emfile", "priv:nofile_limit"},
		{"err:module:import_dll Library MSVCP140.dll not found", "dll_vcredist", "validate_228980"},
		{"error while loading shared libraries: libvulkan.so.1: cannot open shared object file", "so_libvulkan.so.1", "repair_runtimes"},
		{"bwrap: creating new namespace failed", "proton_bwrap_userns", "priv:userns_clone"},
		{"HTTP status 503 from CDN", "http_503", ""},
	}
	for _, tc := range cases {
		matches := AnalyzeLine(tc.input, "test.log")
		if len(matches) == 0 {
			t.Fatalf("expected match for %q, got none", tc.input)
		}
		found := false
		for _, m := range matches {
			if m.RuleID == tc.wantPrefix || strings.HasPrefix(m.RuleID, tc.wantPrefix) {
				found = true
				if tc.wantAction != "" && m.FixActionID != tc.wantAction {
					t.Errorf("input %q: got action %q, want %q", tc.input, m.FixActionID, tc.wantAction)
				}
				break
			}
		}
		if !found {
			t.Errorf("input %q: rule %q not found in %+v", tc.input, tc.wantPrefix, matches)
		}
	}
}

func TestSanitizeAndNoFalseErrno(t *testing.T) {
	m := AnalyzeLine("password=supersecret EResult: 5", "auth.log")
	if len(m) == 0 {
		t.Fatal("expected match for EResult 5")
	}
	if strings.Contains(m[0].Snippet, "supersecret") {
		t.Fatalf("secret leaked in snippet: %q", m[0].Snippet)
	}
	// Word containing EIO inside another token must NOT match errno EIO
	for _, x := range AnalyzeLine("Opening FILEIO_HANDLER ok", "ok.log") {
		if x.RuleID == "errno_eio" {
			t.Fatalf("false positive errno_eio on FILEIO_HANDLER: %+v", x)
		}
	}
	// Memory fault address must NOT spam generic HRESULT
	for _, x := range AnalyzeLine("page fault on read access to 0x80071234", "crash.log") {
		if x.RuleID == "hex_0x80071234" {
			t.Fatalf("false positive hex_0x80071234 on memory address: %+v", x)
		}
	}
	// Normal SteamLinuxRuntime & Loaded DLL log lines must NOT trigger false errors
	for _, healthy := range []string{
		"Launching AppID 730 with SteamLinuxRuntime_sniper",
		"trace:loaddll:build_module Loaded L\"C:\\\\windows\\\\system32\\\\vcruntime140.dll\"",
		"trace:loaddll:build_module Loaded L\"C:\\\\windows\\\\system32\\\\UnityPlayer.dll\"",
	} {
		if got := AnalyzeLine(healthy, "compat_log.txt"); len(got) > 0 {
			t.Fatalf("false positive on healthy line %q: %+v", healthy, got)
		}
	}
	// Bare pasted DLL name SHOULD still match
	if got := AnalyzeLine("MSVCP140.dll", "cli"); len(got) == 0 || got[0].RuleID != "dll_vcredist" {
		t.Fatalf("expected bare MSVCP140.dll to match dll_vcredist, got %+v", got)
	}
}

func TestExactVariantTitle(t *testing.T) {
	m := AnalyzeLine("Application load error V:0000065432", "steam-997010.log")
	if len(m) == 0 || !strings.Contains(m[0].Title, "V:0000065432") {
		t.Fatalf("expected exact variant in title, got %+v", m)
	}
	if m[0].AppID != "997010" {
		t.Fatalf("expected AppID 997010 extracted from filename, got %q", m[0].AppID)
	}
}
