package publicapi

import "testing"

func TestBaseURLMediaResolverJoinsEscapedStoragePath(t *testing.T) {
	resolver, err := NewBaseURLMediaResolver("https://cdn.example.test/public/")
	if err != nil {
		t.Fatal(err)
	}
	got, err := resolver.Resolve("poi/shenzhen cover.webp")
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://cdn.example.test/public/poi/shenzhen%20cover.webp" {
		t.Fatalf("url = %q", got)
	}
}

func TestBaseURLMediaResolverRejectsUnsafeBaseURLs(t *testing.T) {
	for _, raw := range []string{
		"", "ftp://cdn.example.test/public/", "https://user:pass@cdn.example.test/public/",
		"https://cdn.example.test/public/?token=secret", "https://cdn.example.test/public/#anchor",
		"https://cdn.example.test/public/?",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, err := NewBaseURLMediaResolver(raw); err == nil {
				t.Fatalf("NewBaseURLMediaResolver(%q) succeeded", raw)
			}
		})
	}
}

func TestBaseURLMediaResolverRejectsUnsafeStorageKeys(t *testing.T) {
	resolver, err := NewBaseURLMediaResolver("https://cdn.example.test/public/")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"", "/absolute.webp", "poi/../escape.webp", "poi/./cover.webp", "poi\\cover.webp"} {
		t.Run(key, func(t *testing.T) {
			if _, err := resolver.Resolve(key); err == nil {
				t.Fatalf("Resolve(%q) succeeded", key)
			}
		})
	}
}
