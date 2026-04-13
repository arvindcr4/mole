package clean

func collectDevToolCache() []CleanItem {
	paths := []string{
		// npm
		"~/.npm/_cacache",
		"~/.npm/_logs",
		"~/.npm/_npx",
		// pnpm
		"~/.local/share/pnpm/store",
		// yarn
		"~/.cache/yarn",
		"~/.yarn/cache",
		// bun
		"~/.bun/install/cache",
		// pip
		"~/.cache/pip",
		// Python misc
		"~/.cache/uv",
		"~/.cache/ruff",
		"~/.cache/mypy",
		"~/.cache/poetry",
		"~/.cache/huggingface",
		"~/.cache/torch",
		"~/.cache/wandb",
		"~/.pyenv/cache",
		// Cargo / Rust
		"~/.cargo/registry/cache",
		"~/.cargo/git/checkouts",
		"~/.rustup/downloads",
		// Go
		"~/.cache/go-build",
		// Gradle
		"~/.gradle/caches",
		"~/.gradle/daemon",
		"~/.gradle/wrapper/dists",
		// Maven
		"~/.m2/repository",
		// Ruby
		"~/.gem/cache",
		"~/.bundle/cache",
		// Composer
		"~/.cache/composer",
		"~/.composer/cache",
		// NuGet
		"~/.nuget/packages",
		"~/.local/share/NuGet",
		// VS Code
		"~/.config/Code/Cache",
		"~/.config/Code/CachedData",
		"~/.config/Code/CachedExtensionVSIXs",
		"~/.config/Code/logs",
		"~/.config/Code - Insiders/Cache",
		"~/.config/Code - Insiders/CachedData",
		// JetBrains
		"~/.cache/JetBrains",
		// Bazel
		"~/.cache/bazel",
		// Deno
		"~/.cache/deno",
		// Zig
		"~/.cache/zig",
		// Docker/Podman build cache (user-level)
		"~/.local/share/containers/cache",
		// Terraform
		"~/.terraform.d/plugin-cache",
		// Kubernetes
		"~/.kube/cache",
		"~/.kube/http-cache",
		// AWS CLI
		"~/.aws/cli/cache",
		// GCloud
		"~/.config/gcloud/logs",

		// Windows dev tool paths
		"~/AppData/Local/pip/Cache",
		"~/AppData/Roaming/npm-cache",
		"~/AppData/Local/NuGet/Cache",
		"~/AppData/Local/go-build",
		"~/.gradle/caches",
		"~/AppData/Roaming/Code/Cache",
		"~/AppData/Roaming/Code/CachedData",
		"~/AppData/Roaming/Code/logs",
	}

	return collectPaths(paths, "")
}
