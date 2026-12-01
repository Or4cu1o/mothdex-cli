package config

import "testing"

func TestReloadClassCoversEverySettingExactlyOnce(t *testing.T) {
	seen := make(map[string]bool)
	for _, spec := range Specs() {
		class, ok := ReloadClassFor(spec.Key)
		if !ok || class != ReloadLive && class != ReloadIdle && class != ReloadRestart {
			t.Errorf("unclassified key %s", spec.Key)
		}
		seen[spec.Key] = true
	}
	for key := range reloadClasses {
		if !seen[key] {
			t.Errorf("reload class for unknown key %s", key)
		}
	}
	if class, ok := ReloadClassFor("profile.folders.snes"); !ok || class != ReloadRestart {
		t.Fatal("folder overrides must restart")
	}
	if _, ok := ReloadClassFor("download.new_unknown_key"); ok {
		t.Fatal("new keys need an explicit class")
	}
}
