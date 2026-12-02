/*
 * Copyright 2026 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// @ts-check
import { defineConfig } from 'astro/config';
import { unified } from '@astrojs/markdown-remark';
import starlight from '@astrojs/starlight';
import { remarkPrependBase } from './src/plugins/remark-prepend-base.mjs';

// GitHub Pages serves the `.github` repository as a project site under `/.github`.
// If moved to `gke-labs/gke-labs.github.io` or given a custom domain, update
// `site` and set `BASE = ''` — content links use `remarkPrependBase` so they
// stay base-independent.
const BASE = '/.github';

export default defineConfig({
  site: 'https://gke-labs.github.io',
  base: BASE,
  // Keeps Starlight pre-0.43 zero-specificity scoping so theme.css overrides win.
  scopedStyleStrategy: 'where',
  markdown: {
    processor: unified({ remarkPlugins: [remarkPrependBase(BASE)] }),
  },
  integrations: [
    starlight({
      title: 'GKE Labs',
      description:
        'Open-source experiments, controllers, agents, and benchmarks for Kubernetes and GKE.',
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/gke-labs',
        },
      ],
      editLink: {
        baseUrl:
          'https://github.com/gke-labs/.github/edit/main/docs/site/',
      },
      head: [
        {
          tag: 'script',
          attrs: { 'is:inline': true },
          content: "document.documentElement.dataset.theme = 'light';",
        },
      ],
      customCss: ['./src/styles/theme.css'],
      components: {
        ThemeSelect: './src/components/ThemeSelect.astro',
        ThemeProvider: './src/components/ThemeProvider.astro',
        Hero: './src/components/Hero.astro',
      },
      sidebar: [
        {
          label: 'GKE Labs',
          items: [
            { label: 'Projects', link: '/' },
            { label: 'Contributing', link: '/contributing/' },
          ],
        },
        {
          label: 'Categories',
          items: [
            { label: 'AI Agents & Operations', link: '/#ai-agents-and-operations' },
            { label: 'Scheduling & Workloads', link: '/#scheduling-scaling-and-workloads' },
            { label: 'Networking, Observability & Storage', link: '/#networking-observability-and-storage' },
            { label: 'Sandboxes & Dev Environments', link: '/#sandboxes-and-dev-environments' },
            { label: 'Benchmarks & Evaluation', link: '/#benchmarks-and-evaluation' },
            { label: 'Tooling & Infrastructure', link: '/#tooling-and-infrastructure' },
          ],
        },
      ],
    }),
  ],
});
