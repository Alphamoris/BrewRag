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

import "testing"

func TestCandidateMountRootAllPlatforms(t *testing.T) {
	cases := []struct {
		goos string
		path string
		want string
	}{
		{"darwin", "/Volumes/ExtDisk/brewrag", "/Volumes/ExtDisk"},
		{"darwin", "/Users/alice/.brewrag", ""},
		{"darwin", "/Volumes", ""},
		{"linux", "/run/media/alice/USB32/brewrag", "/run/media/alice/USB32"},
		{"linux", "/media/alice/USB32/brewrag", "/media/alice/USB32"},
		{"linux", "/mnt/nas/brewrag", "/mnt/nas"},
		{"linux", "/home/alice/.brewrag", ""},
		{"windows", `D:\brewrag\data`, `D:\`},
		{"windows", "D:/brewrag/data", `D:\`},
		{"windows", `C:\Users\alice\.brewrag`, ""},
		{"windows", `c:\BREWRAG`, ""},
		{"windows", `\\nasbox\share\brewrag`, `\\nasbox\share`},
	}
	for _, tc := range cases {
		if got := candidateMountRoot(tc.goos, tc.path); got != tc.want {
			t.Errorf("candidateMountRoot(%s, %q) = %q, want %q", tc.goos, tc.path, got, tc.want)
		}
	}
}
