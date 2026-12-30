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

//go:build integration && cgo

package component

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"os"
	"testing"
	"time"

	"brewrag/internal/agent/runtime"
	"brewrag/internal/engine/kvrocks"
	"brewrag/internal/ingestion/component/globals"
	"brewrag/internal/ingestion/mediacache"
	"brewrag/internal/parser/media"
	"brewrag/internal/parser/parser"
	"brewrag/internal/server"
	"brewrag/internal/storage"
)

// TestPDFFigureMediaLifecycle exercises rendering, the run cache and object
// storage without needing a layout model or a document database.
func TestPDFFigureMediaLifecycle(t *testing.T) {
	path := os.Getenv("BREWRAG_PDF_MEDIA_CONFIG")
	if path == "" {
		t.Skip("set BREWRAG_PDF_MEDIA_CONFIG to a test config with Kvrocks and MinIO")
	}
	if err := server.Init(path); err != nil {
		t.Fatal(err)
	}
	if err := kvrocks.Init(t.Context()); err != nil {
		t.Fatal(err)
	}
	kv := kvrocks.Get()
	store, err := storage.NewMinioStorage(server.GetConfig().GetMinioConfig())
	if err != nil {
		t.Fatal(err)
	}
	factory := storage.GetStorageFactory()
	previous := factory.GetStorage()
	factory.SetStorage(store)
	defer factory.SetStorage(previous)
	id := fmt.Sprintf("it-pdf-%d", time.Now().UnixNano())
	ctx := runtime.WithState(t.Context(), runtime.NewCanvasState("", ""))
	globals.SetTaskID(ctx, id)
	ctx = media.WithCache(ctx, mediacache.New(kv, id))
	defer mediacache.PurgeTask(ctx, kv, id)
	figure := cgoPositions()
	figure["doc_type_kwd"] = "image"
	figure["text"] = "diagram"
	result := parser.ParseResult{JSON: parser.MapsToItems([]map[string]any{figure})}
	item, data, ref := resolveCachedPDFFigure(t, ctx, makeTestPDF(1), &result)
	if ref.Scope != id {
		t.Fatalf("reference %v", ref)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	defer store.RemoveEmptyBucket(ctx, id)
	defer store.Remove(ctx, id, "figure")
	if _, err := DefaultImageUploader(ctx, id, "figure", data); err != nil {
		t.Fatal(err)
	}
	if err := mediacache.PurgeTask(ctx, kv, id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ResolveMediaRef(ctx, item); !errors.Is(err, media.ErrMediaNotFound) {
		t.Fatalf("after purge: %v", err)
	}
	got, err := store.Get(ctx, id, "figure")
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("persistent image after purge: bytes=%d, error=%v", len(got), err)
	}
}
