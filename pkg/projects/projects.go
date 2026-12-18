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

// Package projects manages per-repository catalog YAML files synced from GitHub.
package projects

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

const (
	// DefaultOrg is the default GitHub organization to sync.
	DefaultOrg = "gke-labs"
	// DefaultAPIBaseURL is the default GitHub REST API base URL.
	DefaultAPIBaseURL = "https://api.github.com"
)

// Project represents a repository entry in the GKE Labs catalog.
// Top-level fields other than Name are human-curated and preserved across syncs;
// fields under GitHub are refreshed from the GitHub REST API.
type Project struct {
	Name          string         `yaml:"name"`
	Title         string         `yaml:"title,omitempty"`
	Category      string         `yaml:"category,omitempty"`
	Description   string         `yaml:"description,omitempty"`
	Homepage      string         `yaml:"homepage,omitempty"`
	HomepageLabel string         `yaml:"homepageLabel,omitempty"`
	GitHub        GitHubMetadata `yaml:"github"`
}

// GitHubMetadata holds repository metadata fetched from the GitHub REST API.
type GitHubMetadata struct {
	FullName    string   `yaml:"fullName"`
	URL         string   `yaml:"url"`
	Description string   `yaml:"description,omitempty"`
	Homepage    string   `yaml:"homepage,omitempty"`
	PagesURL    string   `yaml:"pagesURL,omitempty"`
	Language    string   `yaml:"language,omitempty"`
	Topics      []string `yaml:"topics,omitempty"`
	Stars       int      `yaml:"stars"`
	Archived    bool     `yaml:"archived"`
}

// SyncOptions configures a catalog sync run.
type SyncOptions struct {
	Org        string
	OutDir     string
	APIBaseURL string
	Token      string
	HTTPClient *http.Client
}

type githubRepo struct {
	Name            string   `json:"name"`
	FullName        string   `json:"full_name"`
	HTMLURL         string   `json:"html_url"`
	Description     string   `json:"description"`
	Homepage        string   `json:"homepage"`
	HasPages        bool     `json:"has_pages"`
	Language        string   `json:"language"`
	Topics          []string `json:"topics"`
	StargazersCount int      `json:"stargazers_count"`
	Archived        bool     `json:"archived"`
	Private         bool     `json:"private"`
	Visibility      string   `json:"visibility"`
}

// LoadFile reads and decodes a Project YAML file.
func LoadFile(path string) (Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Project{}, err
	}
	var p Project
	if err := yaml.Unmarshal(data, &p); err != nil {
		return Project{}, fmt.Errorf("unmarshaling %s: %w", path, err)
	}
	return p, nil
}

// Sync fetches public repositories for opts.Org (excluding private repos and
// ".github") and writes deterministic per-repo YAML files to opts.OutDir while
// preserving human-curated fields and leading comment headers on existing files.
func Sync(ctx context.Context, opts SyncOptions) error {
	if opts.Org == "" {
		opts.Org = DefaultOrg
	}
	if opts.OutDir == "" {
		return errors.New("output directory must be specified")
	}
	if opts.APIBaseURL == "" {
		opts.APIBaseURL = DefaultAPIBaseURL
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}

	repos, err := listPublicRepos(ctx, opts)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return fmt.Errorf("creating output directory %s: %w", opts.OutDir, err)
	}

	slices.SortFunc(repos, func(a, b githubRepo) int { return strings.Compare(a.Name, b.Name) })
	for _, repo := range repos {
		if err := syncRepoFile(opts.OutDir, opts.Org, repo); err != nil {
			return err
		}
	}
	return nil
}

func listPublicRepos(ctx context.Context, opts SyncOptions) ([]githubRepo, error) {
	base := strings.TrimRight(opts.APIBaseURL, "/")
	nextURL := fmt.Sprintf("%s/orgs/%s/repos?type=public&per_page=100&sort=full_name", base, url.PathEscape(opts.Org))

	var all []githubRepo
	for nextURL != "" {
		page, next, err := fetchRepoPage(ctx, opts.HTTPClient, nextURL, opts.Token)
		if err != nil {
			return nil, err
		}
		for _, r := range page {
			if r.Private || (r.Visibility != "" && r.Visibility != "public") || r.Name == ".github" {
				continue
			}
			all = append(all, r)
		}
		nextURL = next
	}
	return all, nil
}

func fetchRepoPage(ctx context.Context, client *http.Client, reqURL, token string) (repos []githubRepo, nextURL string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("creating request for %s: %w", reqURL, err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "gke-labs-sync-projects")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("requesting %s: %w", reqURL, err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("closing response body for %s: %w", reqURL, closeErr))
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if readErr != nil {
			return nil, "", fmt.Errorf("github API %s returned %s (reading error body: %w)", reqURL, resp.Status, readErr)
		}
		return nil, "", fmt.Errorf("github API %s returned %s: %s", reqURL, resp.Status, strings.TrimSpace(string(body)))
	}

	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, "", fmt.Errorf("decoding response from %s: %w", reqURL, err)
	}
	return repos, parseNextLink(resp.Header.Get("Link")), nil
}

func parseNextLink(header string) string {
	for part := range strings.SplitSeq(header, ",") {
		segments := strings.Split(strings.TrimSpace(part), ";")
		if len(segments) < 2 {
			continue
		}
		link := strings.TrimSpace(segments[0])
		if !strings.HasPrefix(link, "<") || !strings.HasSuffix(link, ">") {
			continue
		}
		for _, param := range segments[1:] {
			if strings.TrimSpace(param) == `rel="next"` {
				return link[1 : len(link)-1]
			}
		}
	}
	return ""
}

func syncRepoFile(outDir, org string, repo githubRepo) error {
	if repo.Name == "" || repo.Name == "." || repo.Name == ".." || strings.ContainsAny(repo.Name, `/\`) {
		return fmt.Errorf("invalid repository name %q", repo.Name)
	}

	path := filepath.Join(outDir, repo.Name+".yaml")
	var project Project
	var existing, header []byte

	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	if err == nil {
		existing = data
		header = leadingCommentHeader(data)
		if err := yaml.Unmarshal(data, &project); err != nil {
			return fmt.Errorf("unmarshaling %s: %w", path, err)
		}
	}

	topics := slices.Clone(repo.Topics)
	slices.Sort(topics)
	project.Name = repo.Name
	project.GitHub = GitHubMetadata{
		FullName:    repo.FullName,
		URL:         repo.HTMLURL,
		Description: repo.Description,
		Homepage:    repo.Homepage,
		PagesURL:    githubPagesURL(org, repo),
		Language:    repo.Language,
		Topics:      topics,
		Stars:       repo.StargazersCount,
		Archived:    repo.Archived,
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&project); err != nil {
		return fmt.Errorf("encoding project %q: %w", project.Name, err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("closing yaml encoder for %q: %w", project.Name, err)
	}

	out := append(header, buf.Bytes()...)
	if bytes.Equal(existing, out) {
		return nil
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

func githubPagesURL(org string, repo githubRepo) string {
	if !repo.HasPages {
		return ""
	}
	owner := org
	if o, _, ok := strings.Cut(repo.FullName, "/"); ok && o != "" {
		owner = o
	}
	host := strings.ToLower(owner) + ".github.io"
	if strings.EqualFold(repo.Name, host) {
		return "https://" + host + "/"
	}
	return fmt.Sprintf("https://%s/%s/", host, url.PathEscape(repo.Name))
}

func leadingCommentHeader(data []byte) []byte {
	i := 0
	for i < len(data) && data[i] == '#' {
		nl := bytes.IndexByte(data[i:], '\n')
		if nl < 0 {
			return append(slices.Clone(data), '\n', '\n')
		}
		i += nl + 1
	}
	if i == 0 {
		return nil
	}
	return append(slices.Clone(data[:i]), '\n')
}
