package services

import (
	"strings"
	"testing"
)

func TestSanitizeCodeDiffRemovesHunkHeaders(t *testing.T) {
	raw := "--- VULNERABLE\n+++ SECURE\n@@ -8,2 +8,5 @@\n <input type=\"password\">\n+\n+<?php wp_nonce_field('a', 'b'); ?>\n <p class=\"submit\">"
	got := sanitizeCodeDiff(raw, "", "")
	if strings.Contains(got, "@@") {
		t.Fatalf("expected hunk header stripped, got: %q", got)
	}
	if !strings.Contains(got, "--- SEBELUM (RENTAN)") || !strings.Contains(got, "+++ SESUDAH (AMAN)") {
		t.Fatalf("expected normalized headers, got: %q", got)
	}
	if !strings.Contains(got, "wp_nonce_field") {
		t.Fatalf("expected patch code preserved, got: %q", got)
	}
}
