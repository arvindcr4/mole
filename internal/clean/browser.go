package clean

func collectBrowserCache() []CleanItem {
	paths := []string{
		// Chrome
		"~/.cache/google-chrome/Default/Cache",
		"~/.cache/google-chrome/Default/Code Cache",
		"~/.cache/google-chrome/Default/Service Worker/CacheStorage",
		"~/.cache/google-chrome/ShaderCache",
		// Chromium
		"~/.cache/chromium/Default/Cache",
		"~/.cache/chromium/Default/Code Cache",
		// Firefox
		"~/.cache/mozilla/firefox/*/cache2",
		"~/.cache/mozilla/firefox/*/startupCache",
		// Brave
		"~/.cache/BraveSoftware/Brave-Browser/Default/Cache",
		"~/.cache/BraveSoftware/Brave-Browser/Default/Code Cache",
		// Edge
		"~/.cache/microsoft-edge/Default/Cache",
		"~/.cache/microsoft-edge/Default/Code Cache",
		// Vivaldi
		"~/.cache/vivaldi/Default/Cache",
		// Opera
		"~/.cache/opera/Cache",

		// Windows browser paths
		"~/AppData/Local/Google/Chrome/User Data/Default/Cache",
		"~/AppData/Local/Google/Chrome/User Data/Default/Code Cache",
		"~/AppData/Local/Google/Chrome/User Data/ShaderCache",
		"~/AppData/Local/BraveSoftware/Brave-Browser/User Data/Default/Cache",
		"~/AppData/Local/Microsoft/Edge/User Data/Default/Cache",
		"~/AppData/Local/Mozilla/Firefox/Profiles/*/cache2",
	}

	return collectPaths(paths, "")
}
