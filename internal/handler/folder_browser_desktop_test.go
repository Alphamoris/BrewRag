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

package handler

import (
	"os"
	"path/filepath"
	"testing"
)

// Choosing a working directory must be able to reach ~/.brewrag, which is a
// dot-directory; the dataset browser still hides them by default.
func TestReadFolderHiddenDirectoriesAreOptional(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"visible", ".brewrag"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
	}

	_, _, hidden, err := readFolder(root, false)
	if err != nil {
		t.Fatalf("readFolder without hidden: %v", err)
	}
	if len(hidden) != 1 || hidden[0].Name != "visible" {
		t.Fatalf("default listing = %+v, want only visible", hidden)
	}

	_, _, all, err := readFolder(root, true)
	if err != nil {
		t.Fatalf("readFolder with hidden: %v", err)
	}
	if len(all) != 2 || all[0].Name != ".brewrag" || all[1].Name != "visible" {
		t.Fatalf("include-hidden listing = %+v, want .brewrag and visible", all)
	}
}
