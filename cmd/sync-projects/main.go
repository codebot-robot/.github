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

// Command sync-projects fetches public GitHub repositories for an organization
// and writes per-repository catalog YAML files.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/gke-labs/.github/pkg/projects"
)

func main() {
	org := flag.String("org", projects.DefaultOrg, "GitHub organization to sync")
	outDir := flag.String("out", "projects", "output directory for per-repo YAML files")
	apiURL := flag.String("api-url", projects.DefaultAPIBaseURL, "GitHub REST API base URL")
	flag.Parse()

	opts := projects.SyncOptions{
		Org:        *org,
		OutDir:     *outDir,
		APIBaseURL: *apiURL,
		Token:      os.Getenv("GITHUB_TOKEN"),
	}
	if err := projects.Sync(context.Background(), opts); err != nil {
		fmt.Fprintln(os.Stderr, "sync-projects:", err)
		os.Exit(1)
	}
}
