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

//go:build desktop

package desktop

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"brewrag/internal/server/bootstrap"
)

func TestCheckDataDirVolumeMountedRejectsUnmountedExternal(t *testing.T) {
	switch runtime.GOOS {
	case "darwin":
		err := checkDataDirVolumeMounted("/Volumes/brewrag-definitely-missing-volume-xyz/data")
		if err == nil {
			t.Fatal("expected error for unmounted /Volumes path")
		}
	case "linux":
		err := checkDataDirVolumeMounted("/mnt/brewrag-definitely-missing-volume-xyz/data")
		if err == nil {
			t.Fatal("expected error for unmounted /mnt path")
		}
	default:
		t.Skip("posix mount paths only")
	}
	// Default home directory is never rejected.
	home, _ := os.UserHomeDir()
	if err := checkDataDirVolumeMounted(filepath.Join(home, ".brewrag")); err != nil {
		t.Fatalf("home data dir must be allowed: %v", err)
	}
}

func TestWriteUIReadyFileAndStartupError(t *testing.T) {
	dir := t.TempDir()
	readyFile := filepath.Join(dir, "ui-ready.json")
	uiFlag := true
	args := &bootstrap.ServerArgs{
		UI:          &uiFlag,
		UIReadyFile: &readyFile,
	}
	ReportDesktopStartupError(args, context.DeadlineExceeded)
	raw, err := os.ReadFile(readyFile)
	if err != nil {
		t.Fatalf("read ready file: %v", err)
	}
	var parsed uiReady
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("parse ready file: %v", err)
	}
	if parsed.Error == "" || parsed.PID != os.Getpid() {
		t.Fatalf("unexpected ready payload: %+v", parsed)
	}
	info, err := os.Stat(readyFile)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("ready file mode = %o, want 600", info.Mode().Perm())
	}
}

func TestTriggerDesktopShutdownCancelsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	SetDesktopShutdownCancel(cancel)
	defer SetDesktopShutdownCancel(nil)

	if !TriggerDesktopShutdown() {
		t.Fatal("expected TriggerDesktopShutdown to return true")
	}
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("context was not cancelled after desktop shutdown trigger")
	}
}
