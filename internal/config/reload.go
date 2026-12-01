package config

import "strings"

// ReloadClass determines when a validated setting can replace its running value.
type ReloadClass uint8

// Reload timing classes from the app/UI configuration contract.
const (
	ReloadLive ReloadClass = iota + 1
	ReloadIdle
	ReloadRestart
)

// Explicit membership makes newly added schema keys require a reload decision.
var reloadClasses = map[string]ReloadClass{
	"update.check":                ReloadRestart,
	"update.channel":              ReloadRestart,
	"api.base_url":                ReloadRestart,
	"api.timeout":                 ReloadRestart,
	"api.rate_limit":              ReloadRestart,
	"api.max_retries":             ReloadRestart,
	"download.dir":                ReloadRestart,
	"download.concurrency":        ReloadIdle,
	"download.max_attempts":       ReloadIdle,
	"download.not_found_retries":  ReloadIdle,
	"download.first_byte_timeout": ReloadIdle,
	"download.idle_timeout":       ReloadIdle,
	"download.on_exists":          ReloadIdle,
	"download.max_file_size":      ReloadIdle,
	"download.verify":             ReloadIdle,
	"download.boxart":             ReloadLive,
	"download.allowed_hosts":      ReloadRestart,
	"download.prefer.languages":   ReloadLive,
	"download.prefer.formats":     ReloadLive,
	"download.prefer.sources":     ReloadLive,
	"download.prefer.size":        ReloadLive,
	"cache.enabled":               ReloadRestart,
	"cache.max_size_mb":           ReloadRestart,
	"cache.ttl.search":            ReloadRestart,
	"cache.ttl.entry":             ReloadRestart,
	"cache.ttl.meta":              ReloadRestart,
	"cache.ttl.info":              ReloadRestart,
	"cache.ttl.covers":            ReloadRestart,
	"paths.temp":                  ReloadRestart,
	"paths.data":                  ReloadRestart,
	"paths.logs":                  ReloadRestart,
	"interface.language":          ReloadLive,
	"interface.color":             ReloadLive,
	"interface.confirm_downloads": ReloadLive,
	"interface.page_size":         ReloadLive,
	"profile.id":                  ReloadRestart,
	"profile.rom_root":            ReloadRestart,
	"profile.retrobat_path":       ReloadRestart,
	"profile.refresh":             ReloadRestart,
	"log.level":                   ReloadRestart,
	"log.file":                    ReloadRestart,
	"log.console":                 ReloadRestart,
	"log.max_size_mb":             ReloadRestart,
	"log.max_files":               ReloadRestart,
	"log.session_level":           ReloadRestart,
	"log.sessions_keep":           ReloadRestart,
	"gui.confirm_button":          ReloadLive,
	"gui.text_size":               ReloadLive,
	"gui.safe_area":               ReloadLive,
}

// ReloadClassFor classifies schema keys, including dynamic profile folder overrides.
func ReloadClassFor(key string) (ReloadClass, bool) {
	if c, ok := reloadClasses[key]; ok {
		return c, true
	}
	if _, ok := lookup(key); ok && strings.HasPrefix(key, folderPrefix) {
		return ReloadRestart, true
	}
	return 0, false
}
