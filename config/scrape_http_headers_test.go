// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/prometheus/common/config"
	"github.com/prometheus/common/promslog"
	"github.com/stretchr/testify/require"
)

func TestGlobalScrapeHTTPHeaders(t *testing.T) {
	const in = `
global:
  scrape_http_headers:
    X-Foo-Bar:
      values: [global]
    X-Other:
      values: [other]
scrape_configs:
  - job_name: inherited
    static_configs:
      - targets: ["localhost:9090"]
  - job_name: merged
    http_headers:
      X-Local:
        values: [local]
    static_configs:
      - targets: ["localhost:9091"]
  - job_name: overridden
    http_headers:
      x-foo-bar:
        values: [local]
    static_configs:
      - targets: ["localhost:9092"]
  - job_name: removed
    http_headers:
      X-Foo-Bar: {}
    static_configs:
      - targets: ["localhost:9093"]
  - job_name: empty
    http_headers: {}
    static_configs:
      - targets: ["localhost:9094"]
`
	cfg, err := Load(in, promslog.NewNopLogger())
	require.NoError(t, err)

	headers := func(i int) map[string]config.Header {
		return cfg.ScrapeConfigs[i].HTTPClientConfig.HTTPHeaders.Headers
	}
	global := map[string]config.Header{
		"X-Foo-Bar": {Values: []string{"global"}},
		"X-Other":   {Values: []string{"other"}},
	}

	require.Equal(t, global, headers(0))
	require.Equal(t, map[string]config.Header{
		"X-Foo-Bar": {Values: []string{"global"}},
		"X-Other":   {Values: []string{"other"}},
		"X-Local":   {Values: []string{"local"}},
	}, headers(1))
	require.Equal(t, map[string]config.Header{
		"x-foo-bar": {Values: []string{"local"}},
		"X-Other":   {Values: []string{"other"}},
	}, headers(2))
	require.Equal(t, map[string]config.Header{
		"X-Foo-Bar": {},
		"X-Other":   {Values: []string{"other"}},
	}, headers(3))
	require.Equal(t, global, headers(4))
}

func TestGlobalScrapeHTTPHeadersSetDirectory(t *testing.T) {
	const in = `
global:
  scrape_http_headers:
    X-Token:
      files: [secrets/token]
scrape_configs:
  - job_name: first
    static_configs:
      - targets: ["localhost:9090"]
  - job_name: second
    static_configs:
      - targets: ["localhost:9091"]
`
	cfg, err := Load(in, promslog.NewNopLogger())
	require.NoError(t, err)

	cfg.SetDirectory("conf")

	for _, scfg := range cfg.ScrapeConfigs {
		require.Equal(t, []string{"conf/secrets/token"}, scfg.HTTPClientConfig.HTTPHeaders.Headers["X-Token"].Files)
	}
	require.Equal(t, []string{"conf/secrets/token"}, cfg.GlobalConfig.ScrapeHTTPHeaders.Headers["X-Token"].Files)
}

func TestGlobalScrapeHTTPHeadersIncludedConfigPaths(t *testing.T) {
	dir := t.TempDir()
	jobsDir := filepath.Join(dir, "jobs")
	require.NoError(t, os.MkdirAll(jobsDir, 0o755))

	cwd, err := os.Getwd()
	require.NoError(t, err)
	relativeDir, err := filepath.Rel(cwd, dir)
	require.NoError(t, err)
	mainFile := filepath.Join(relativeDir, "prometheus.yml")

	require.NoError(t, os.WriteFile(mainFile, []byte(`
global:
  scrape_http_headers:
    X-Token:
      files: [secrets/token]
scrape_config_files:
  - jobs/*.yml
`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(jobsDir, "included.yml"), []byte(`
scrape_configs:
  - job_name: included
    static_configs:
      - targets: ["localhost:9090"]
`), 0o600))

	cfg, err := LoadFile(mainFile, false, promslog.NewNopLogger())
	require.NoError(t, err)
	jobs, err := cfg.GetScrapeConfigs()
	require.NoError(t, err)
	require.Len(t, jobs, 1)

	require.Equal(t, []string{filepath.Join(relativeDir, "secrets", "token")}, jobs[0].HTTPClientConfig.HTTPHeaders.Headers["X-Token"].Files)
}
