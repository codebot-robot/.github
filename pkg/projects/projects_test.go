// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package projects

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSyncPaginationFilteringAndArchived(t *testing.T) {
	var requests []string
	var authHeaders []string

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.RequestURI())
		authHeaders = append(authHeaders, r.Header.Get("Authorization"))

		w.Header().Set("Content-Type", "application/json")
		page := r.URL.Query().Get("page")
		var repos []githubRepo
		switch page {
		case "", "1":
			w.Header().Set("Link", `<`+srv.URL+`/orgs/gke-labs/repos?type=public&per_page=100&sort=full_name&page=2>; rel="next", <`+srv.URL+`/orgs/gke-labs/repos?page=2>; rel="last"`)
			repos = []githubRepo{
				{
					Name:        ".github",
					FullName:    "gke-labs/.github",
					HTMLURL:     "https://github.com/gke-labs/.github",
					Visibility:  "public",
					Description: "Org repo that must be excluded",
				},
				{
					Name:       "secret-repo",
					FullName:   "gke-labs/secret-repo",
					HTMLURL:    "https://github.com/gke-labs/secret-repo",
					Private:    true,
					Visibility: "private",
				},
				{
					Name:       "internal-repo",
					FullName:   "gke-labs/internal-repo",
					HTMLURL:    "https://github.com/gke-labs/internal-repo",
					Visibility: "internal",
				},
				{
					Name:            "kube-agents",
					FullName:        "gke-labs/kube-agents",
					HTMLURL:         "https://github.com/gke-labs/kube-agents",
					Description:     "Kubernetes AI agents",
					Homepage:        "https://gke-labs.github.io/kube-agents/",
					Language:        "Go",
					Topics:          []string{"kubernetes", "ai", "gke"},
					StargazersCount: 175,
					Visibility:      "public",
				},
			}
		case "2":
			w.Header().Set("Link", `<`+srv.URL+`/orgs/gke-labs/repos?page=1>; rel="prev"`)
			repos = []githubRepo{
				{
					Name:       "legacy-tool",
					FullName:   "gke-labs/legacy-tool",
					HTMLURL:    "https://github.com/gke-labs/legacy-tool",
					Language:   "Python",
					Archived:   true,
					Visibility: "public",
				},
			}
		default:
			http.Error(w, "unexpected page", http.StatusNotFound)
			return
		}
		if err := json.NewEncoder(w).Encode(repos); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	outDir := filepath.Join(t.TempDir(), "projects")
	err := Sync(t.Context(), SyncOptions{
		Org:        "gke-labs",
		OutDir:     outDir,
		APIBaseURL: srv.URL,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("Sync() failed: %v", err)
	}

	if len(requests) != 2 {
		t.Fatalf("got %d requests (%v), want 2 paginated requests", len(requests), requests)
	}
	for i, auth := range authHeaders {
		if auth != "" {
			t.Errorf("request %d had Authorization %q, want empty for unauthenticated sync", i, auth)
		}
	}

	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", outDir, err)
	}
	var gotFiles []string
	for _, e := range entries {
		gotFiles = append(gotFiles, e.Name())
	}
	wantFiles := []string{"kube-agents.yaml", "legacy-tool.yaml"}
	if !slices.Equal(gotFiles, wantFiles) {
		t.Fatalf("generated files = %v, want %v", gotFiles, wantFiles)
	}

	active, err := LoadFile(filepath.Join(outDir, "kube-agents.yaml"))
	if err != nil {
		t.Fatalf("LoadFile(kube-agents.yaml): %v", err)
	}
	if active.Name != "kube-agents" || active.GitHub.FullName != "gke-labs/kube-agents" || active.GitHub.Stars != 175 || active.GitHub.Archived {
		t.Errorf("unexpected active project: %+v", active)
	}
	wantTopics := []string{"ai", "gke", "kubernetes"}
	if !slices.Equal(active.GitHub.Topics, wantTopics) {
		t.Errorf("topics = %v, want sorted %v", active.GitHub.Topics, wantTopics)
	}

	archived, err := LoadFile(filepath.Join(outDir, "legacy-tool.yaml"))
	if err != nil {
		t.Fatalf("LoadFile(legacy-tool.yaml): %v", err)
	}
	if !archived.GitHub.Archived || archived.GitHub.Stars != 0 {
		t.Errorf("legacy-tool archived=%v stars=%d, want archived=true stars=0", archived.GitHub.Archived, archived.GitHub.Stars)
	}

	// Verify deterministic formatting and key order.
	raw, err := os.ReadFile(filepath.Join(outDir, "kube-agents.yaml"))
	if err != nil {
		t.Fatalf("ReadFile(kube-agents.yaml): %v", err)
	}
	wantYAML := strings.Join([]string{
		"name: kube-agents",
		"github:",
		"  fullName: gke-labs/kube-agents",
		"  url: https://github.com/gke-labs/kube-agents",
		"  description: Kubernetes AI agents",
		"  homepage: https://gke-labs.github.io/kube-agents/",
		"  language: Go",
		"  topics:",
		"    - ai",
		"    - gke",
		"    - kubernetes",
		"  stars: 175",
		"  archived: false",
		"",
	}, "\n")
	if string(raw) != wantYAML {
		t.Errorf("YAML output mismatch:\ngot:\n%s\nwant:\n%s", string(raw), wantYAML)
	}
}

func TestSyncPreservesCuratedFieldsHeadersAndIdempotency(t *testing.T) {
	outDir := t.TempDir()
	existingPath := filepath.Join(outDir, "k8s-ai-bench.yaml")
	initialContent := strings.Join([]string{
		"# Copyright 2026 Google LLC",
		"#",
		"# Licensed under the Apache License, Version 2.0",
		"",
		"name: k8s-ai-bench",
		"title: K8s AI Bench",
		"category: Benchmarks & Evaluation",
		"description: Curated benchmark suite for evaluating LLMs on Kubernetes tasks.",
		"homepage: https://gke-labs.github.io/k8s-ai-bench/",
		"homepageLabel: Leaderboard",
		"github:",
		"  fullName: gke-labs/k8s-ai-bench",
		"  url: https://github.com/gke-labs/k8s-ai-bench",
		"  description: Old GitHub description",
		"  language: Python",
		"  archived: false",
		"",
	}, "\n")
	if err := os.WriteFile(existingPath, []byte(initialContent), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		repos := []githubRepo{
			{
				Name:            "k8s-ai-bench",
				FullName:        "gke-labs/k8s-ai-bench",
				HTMLURL:         "https://github.com/gke-labs/k8s-ai-bench",
				Description:     "", // Empty on GitHub; curated description must remain intact.
				Language:        "Go",
				Topics:          []string{"benchmarks", "ai"},
				StargazersCount: 22,
				Archived:        false,
				Visibility:      "public",
			},
			{
				Name:       "new-repo",
				FullName:   "gke-labs/new-repo",
				HTMLURL:    "https://github.com/gke-labs/new-repo",
				Visibility: "public",
			},
		}
		if err := json.NewEncoder(w).Encode(repos); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	opts := SyncOptions{
		Org:        "gke-labs",
		OutDir:     outDir,
		APIBaseURL: srv.URL,
		Token:      "test-secret-token",
		HTTPClient: srv.Client(),
	}
	if err := Sync(t.Context(), opts); err != nil {
		t.Fatalf("first Sync() failed: %v", err)
	}

	if gotAuth != "Bearer test-secret-token" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test-secret-token")
	}

	firstRun, err := os.ReadFile(existingPath)
	if err != nil {
		t.Fatalf("ReadFile after first sync: %v", err)
	}
	wantAfterSync := strings.Join([]string{
		"# Copyright 2026 Google LLC",
		"#",
		"# Licensed under the Apache License, Version 2.0",
		"",
		"name: k8s-ai-bench",
		"title: K8s AI Bench",
		"category: Benchmarks & Evaluation",
		"description: Curated benchmark suite for evaluating LLMs on Kubernetes tasks.",
		"homepage: https://gke-labs.github.io/k8s-ai-bench/",
		"homepageLabel: Leaderboard",
		"github:",
		"  fullName: gke-labs/k8s-ai-bench",
		"  url: https://github.com/gke-labs/k8s-ai-bench",
		"  language: Go",
		"  topics:",
		"    - ai",
		"    - benchmarks",
		"  stars: 22",
		"  archived: false",
		"",
	}, "\n")
	if string(firstRun) != wantAfterSync {
		t.Errorf("synced YAML mismatch:\ngot:\n%s\nwant:\n%s", string(firstRun), wantAfterSync)
	}

	// Re-run to verify idempotency and creation of newly discovered repos.
	if err := Sync(t.Context(), opts); err != nil {
		t.Fatalf("second Sync() failed: %v", err)
	}
	secondRun, err := os.ReadFile(existingPath)
	if err != nil {
		t.Fatalf("ReadFile after second sync: %v", err)
	}
	if string(secondRun) != string(firstRun) {
		t.Errorf("second sync was not idempotent:\nfirst:\n%s\nsecond:\n%s", string(firstRun), string(secondRun))
	}

	newProject, err := LoadFile(filepath.Join(outDir, "new-repo.yaml"))
	if err != nil {
		t.Fatalf("LoadFile(new-repo.yaml): %v", err)
	}
	if newProject.Name != "new-repo" || newProject.GitHub.URL != "https://github.com/gke-labs/new-repo" {
		t.Errorf("unexpected new-repo project: %+v", newProject)
	}
}

func TestSyncGitHubPages(t *testing.T) {
	outDir := t.TempDir()
	genAIPath := filepath.Join(outDir, "generation-ai.yaml")
	initialContent := strings.Join([]string{
		"# Copyright 2026 Google LLC",
		"#",
		"# Licensed under the Apache License, Version 2.0",
		"",
		"name: generation-ai",
		"title: Generation AI",
		"category: AI Agents & Operations",
		"description: Curated description.",
		"homepage: https://example.com/generation-ai",
		"homepageLabel: Docs",
		"github:",
		"  fullName: gke-labs/generation-ai",
		"  url: https://github.com/gke-labs/generation-ai",
		"  language: Go",
		"  stars: 0",
		"  archived: false",
		"",
	}, "\n")
	if err := os.WriteFile(genAIPath, []byte(initialContent), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	genAIHasPages := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		repos := []githubRepo{
			{
				Name:       "generation-ai",
				FullName:   "gke-labs/generation-ai",
				HTMLURL:    "https://github.com/gke-labs/generation-ai",
				HasPages:   genAIHasPages,
				Language:   "Go",
				Visibility: "public",
			},
			{
				Name:       "kubectl-ai",
				FullName:   "gke-labs/kubectl-ai",
				HTMLURL:    "https://github.com/gke-labs/kubectl-ai",
				HasPages:   false,
				Language:   "Go",
				Visibility: "public",
			},
			{
				Name:       "gke-labs.github.io",
				FullName:   "gke-labs/gke-labs.github.io",
				HTMLURL:    "https://github.com/gke-labs/gke-labs.github.io",
				HasPages:   true,
				Visibility: "public",
			},
		}
		if err := json.NewEncoder(w).Encode(repos); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	opts := SyncOptions{
		Org:        "gke-labs",
		OutDir:     outDir,
		APIBaseURL: srv.URL,
		HTTPClient: srv.Client(),
	}
	if err := Sync(t.Context(), opts); err != nil {
		t.Fatalf("first Sync() failed: %v", err)
	}

	gotWithPages, err := os.ReadFile(genAIPath)
	if err != nil {
		t.Fatalf("ReadFile(generation-ai.yaml): %v", err)
	}
	wantWithPages := strings.Join([]string{
		"# Copyright 2026 Google LLC",
		"#",
		"# Licensed under the Apache License, Version 2.0",
		"",
		"name: generation-ai",
		"title: Generation AI",
		"category: AI Agents & Operations",
		"description: Curated description.",
		"homepage: https://example.com/generation-ai",
		"homepageLabel: Docs",
		"github:",
		"  fullName: gke-labs/generation-ai",
		"  url: https://github.com/gke-labs/generation-ai",
		"  pagesURL: https://gke-labs.github.io/generation-ai/",
		"  language: Go",
		"  stars: 0",
		"  archived: false",
		"",
	}, "\n")
	if string(gotWithPages) != wantWithPages {
		t.Errorf("generation-ai.yaml mismatch:\ngot:\n%s\nwant:\n%s", string(gotWithPages), wantWithPages)
	}

	// Re-sync with identical data must be idempotent.
	if err := Sync(t.Context(), opts); err != nil {
		t.Fatalf("second Sync() failed: %v", err)
	}
	gotSecond, err := os.ReadFile(genAIPath)
	if err != nil {
		t.Fatalf("ReadFile after second sync: %v", err)
	}
	if string(gotSecond) != wantWithPages {
		t.Errorf("second sync was not idempotent:\ngot:\n%s\nwant:\n%s", string(gotSecond), wantWithPages)
	}

	// Repo with has_pages=false must omit pagesURL.
	noPagesRaw, err := os.ReadFile(filepath.Join(outDir, "kubectl-ai.yaml"))
	if err != nil {
		t.Fatalf("ReadFile(kubectl-ai.yaml): %v", err)
	}
	if strings.Contains(string(noPagesRaw), "pagesURL") {
		t.Errorf("kubectl-ai.yaml unexpectedly contained pagesURL:\n%s", string(noPagesRaw))
	}

	// Org root Pages repo resolves to https://<org>.github.io/.
	orgRoot, err := LoadFile(filepath.Join(outDir, "gke-labs.github.io.yaml"))
	if err != nil {
		t.Fatalf("LoadFile(gke-labs.github.io.yaml): %v", err)
	}
	if orgRoot.GitHub.PagesURL != "https://gke-labs.github.io/" {
		t.Errorf("org root pagesURL = %q, want %q", orgRoot.GitHub.PagesURL, "https://gke-labs.github.io/")
	}

	// Disabling GitHub Pages removes pagesURL while preserving curated fields and header.
	genAIHasPages = false
	if err := Sync(t.Context(), opts); err != nil {
		t.Fatalf("Sync() after disabling Pages failed: %v", err)
	}
	gotWithoutPages, err := os.ReadFile(genAIPath)
	if err != nil {
		t.Fatalf("ReadFile after disabling Pages: %v", err)
	}
	if string(gotWithoutPages) != initialContent {
		t.Errorf("generation-ai.yaml after disabling Pages mismatch:\ngot:\n%s\nwant:\n%s", string(gotWithoutPages), initialContent)
	}
}

func TestSyncStarCounts(t *testing.T) {
	outDir := t.TempDir()
	kubectlPath := filepath.Join(outDir, "kubectl-ai.yaml")
	initialContent := strings.Join([]string{
		"# Copyright 2026 Google LLC",
		"#",
		"# Licensed under the Apache License, Version 2.0",
		"",
		"name: kubectl-ai",
		"title: kubectl-ai",
		"category: AI Agents & Operations",
		"description: Curated kubectl-ai description.",
		"homepage: https://example.com/kubectl-ai",
		"homepageLabel: Docs",
		"github:",
		"  fullName: gke-labs/kubectl-ai",
		"  url: https://github.com/gke-labs/kubectl-ai",
		"  language: Go",
		"  archived: false",
		"",
	}, "\n")
	if err := os.WriteFile(kubectlPath, []byte(initialContent), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	kubectlStars := 7614
	var reqCount int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reqCount++
		w.Header().Set("Content-Type", "application/json")
		repos := []githubRepo{
			{
				Name:            "kubectl-ai",
				FullName:        "gke-labs/kubectl-ai",
				HTMLURL:         "https://github.com/gke-labs/kubectl-ai",
				Language:        "Go",
				StargazersCount: kubectlStars,
				Visibility:      "public",
			},
			{
				Name:            "rl-blocks",
				FullName:        "gke-labs/rl-blocks",
				HTMLURL:         "https://github.com/gke-labs/rl-blocks",
				Language:        "Go",
				StargazersCount: 0,
				Visibility:      "public",
			},
		}
		if err := json.NewEncoder(w).Encode(repos); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	opts := SyncOptions{
		Org:        "gke-labs",
		OutDir:     outDir,
		APIBaseURL: srv.URL,
		HTTPClient: srv.Client(),
	}
	if err := Sync(t.Context(), opts); err != nil {
		t.Fatalf("first Sync() failed: %v", err)
	}
	if reqCount != 1 {
		t.Errorf("got %d API requests, want 1 (no extra per-repo calls)", reqCount)
	}

	wantYAML := func(stars string) string {
		return strings.Join([]string{
			"# Copyright 2026 Google LLC",
			"#",
			"# Licensed under the Apache License, Version 2.0",
			"",
			"name: kubectl-ai",
			"title: kubectl-ai",
			"category: AI Agents & Operations",
			"description: Curated kubectl-ai description.",
			"homepage: https://example.com/kubectl-ai",
			"homepageLabel: Docs",
			"github:",
			"  fullName: gke-labs/kubectl-ai",
			"  url: https://github.com/gke-labs/kubectl-ai",
			"  language: Go",
			"  stars: " + stars,
			"  archived: false",
			"",
		}, "\n")
	}

	got, err := os.ReadFile(kubectlPath)
	if err != nil {
		t.Fatalf("ReadFile(kubectl-ai.yaml): %v", err)
	}
	if string(got) != wantYAML("7614") {
		t.Errorf("kubectl-ai.yaml after first sync mismatch:\ngot:\n%s\nwant:\n%s", string(got), wantYAML("7614"))
	}

	// Zero-star repo explicitly records stars: 0.
	rlBlocks, err := LoadFile(filepath.Join(outDir, "rl-blocks.yaml"))
	if err != nil {
		t.Fatalf("LoadFile(rl-blocks.yaml): %v", err)
	}
	if rlBlocks.GitHub.Stars != 0 {
		t.Errorf("rl-blocks stars = %d, want 0", rlBlocks.GitHub.Stars)
	}
	rlBlocksRaw, err := os.ReadFile(filepath.Join(outDir, "rl-blocks.yaml"))
	if err != nil {
		t.Fatalf("ReadFile(rl-blocks.yaml): %v", err)
	}
	if !strings.Contains(string(rlBlocksRaw), "  stars: 0\n") {
		t.Errorf("rl-blocks.yaml missing explicit stars: 0:\n%s", string(rlBlocksRaw))
	}

	// Re-sync with updated star count refreshes stars while preserving curated fields and header.
	kubectlStars = 7620
	if err := Sync(t.Context(), opts); err != nil {
		t.Fatalf("second Sync() failed: %v", err)
	}
	gotUpdated, err := os.ReadFile(kubectlPath)
	if err != nil {
		t.Fatalf("ReadFile after star count update: %v", err)
	}
	if string(gotUpdated) != wantYAML("7620") {
		t.Errorf("kubectl-ai.yaml after update mismatch:\ngot:\n%s\nwant:\n%s", string(gotUpdated), wantYAML("7620"))
	}

	// Re-sync with identical star count is idempotent.
	if err := Sync(t.Context(), opts); err != nil {
		t.Fatalf("third Sync() failed: %v", err)
	}
	gotIdempotent, err := os.ReadFile(kubectlPath)
	if err != nil {
		t.Fatalf("ReadFile after idempotent sync: %v", err)
	}
	if string(gotIdempotent) != string(gotUpdated) {
		t.Errorf("third sync was not idempotent:\ngot:\n%s\nwant:\n%s", string(gotIdempotent), string(gotUpdated))
	}
}

func TestSyncHandlesAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"rate limit exceeded"}`, http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)

	err := Sync(t.Context(), SyncOptions{
		Org:        "gke-labs",
		OutDir:     t.TempDir(),
		APIBaseURL: srv.URL,
		HTTPClient: srv.Client(),
	})
	if err == nil {
		t.Fatal("Sync() succeeded on HTTP 403, want error")
	}
	if !strings.Contains(err.Error(), "403") {
		t.Errorf("error = %q, want it to mention status 403", err.Error())
	}
}

func TestSyncRejectsInvalidRepoName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode([]githubRepo{{Name: "../escape", Visibility: "public"}}); err != nil {
			t.Errorf("encoding response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	err := Sync(t.Context(), SyncOptions{
		Org:        "gke-labs",
		OutDir:     t.TempDir(),
		APIBaseURL: srv.URL,
		HTTPClient: srv.Client(),
	})
	if err == nil || !strings.Contains(err.Error(), "invalid repository name") {
		t.Fatalf("Sync() error = %v, want invalid repository name error", err)
	}
}
