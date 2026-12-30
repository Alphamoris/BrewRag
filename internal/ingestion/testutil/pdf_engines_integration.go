//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

// Modified for BrewRag on 2026-12-30; see MODIFICATIONS.md.

//go:build integration

package testutil

import (
	"context"
	"os"
	"testing"
	"time"

	"brewrag/internal/common"
	"brewrag/internal/engine"
	"brewrag/internal/engine/elasticsearch"
	"brewrag/internal/engine/infinity"
	"brewrag/internal/engine/opensearch"
	"brewrag/internal/server/config"
)

// RunPDFEngines isolates each configured search engine in a disposable tenant.
func RunPDFEngines(t *testing.T, datasetID string, test func(*testing.T, context.Context, engine.DocEngine, string)) {
	t.Helper()
	for _, backend := range []struct{ name, env string }{
		{"elasticsearch", "BREWRAG_PDF_IMAGE_TEST_ES"},
		{"opensearch", "BREWRAG_PDF_IMAGE_TEST_OS"},
		{"infinity", "BREWRAG_INFINITY_URI"},
	} {
		t.Run(backend.name, func(t *testing.T) {
			host := os.Getenv(backend.env)
			if host == "" {
				t.Skipf("%s is not set", backend.env)
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			var eng engine.DocEngine
			var err error
			switch backend.name {
			case "elasticsearch":
				eng, err = elasticsearch.NewEngine(ctx, config.ElasticsearchConfig{
					Hosts: host, Username: common.GetEnv(common.EnvESUsername), Password: common.GetEnv(common.EnvESPassword),
				})
			case "opensearch":
				eng, err = opensearch.NewEngine(ctx, config.OpenSearchConfig{
					Hosts: host, Username: os.Getenv("OS_USERNAME"), Password: os.Getenv("OS_PASSWORD"),
				})
			case "infinity":
				eng, err = infinity.NewEngine(ctx, config.InfinityConfig{URI: host, DBName: "default_db"})
			}
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = eng.Close() })
			tenant := common.GenerateUUID()
			t.Cleanup(func() {
				cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
				defer cancel()
				if err := eng.DropChunkStore(cleanupCtx, "brewrag_"+tenant, datasetID); err != nil {
					t.Error(err)
				}
			})
			test(t, ctx, eng, tenant)
		})
	}
}
