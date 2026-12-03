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

// Command build-site generates the static GKE Labs catalog website from
// per-repository YAML files.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gke-labs/.github/pkg/site"
)

func main() {
	projectsDir := flag.String("projects", "projects", "directory containing per-repo YAML files")
	outDir := flag.String("out", "dist", "output directory for the generated static site")
	baseURL := flag.String("base-url", site.DefaultBaseURL, "base URL path prefix (e.g. /.github or /)")
	flag.Parse()

	opts := site.Options{
		ProjectsDir: *projectsDir,
		OutDir:      *outDir,
		BaseURL:     *baseURL,
	}
	if err := site.Generate(opts); err != nil {
		fmt.Fprintln(os.Stderr, "build-site:", err)
		os.Exit(1)
	}
}
