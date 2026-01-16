package url

import "testing"

func TestURL(t *testing.T) {
	url := New("http://www.example.org/test")
	if url.Scheme != "http" {
		t.Errorf("Expected scheme http but got %s", url.Scheme)
	}
	if url.Host != "www.example.org" {
		t.Errorf("Expected Host www.example.org but got %s", url.Host)
	}
	if url.Path != "/test" {
		t.Errorf("Expected Path test but got %s", url.Path)
	}
}
