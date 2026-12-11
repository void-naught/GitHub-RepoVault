package main

import "testing"

func TestValidFullName(t *testing.T) {
	valid := []string{"owner/repo", "Void-Naught/RepoVault", "org.name/repo_name"}
	for _, value := range valid {
		if !validFullName(value) {
			t.Errorf("validFullName(%q) = false, want true", value)
		}
	}
	invalid := []string{"", "owner", "/repo", "owner/", "owner/repo/extra", "../repo", "owner/..", "owner/re po", "owner\\repo", "owner/ repo"}
	for _, value := range invalid {
		if validFullName(value) {
			t.Errorf("validFullName(%q) = true, want false", value)
		}
	}
}
