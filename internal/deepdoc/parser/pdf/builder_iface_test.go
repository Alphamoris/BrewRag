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

package pdf

import (
	"brewrag/internal/deepdoc/parser/pdf/table"
	pdf "brewrag/internal/deepdoc/parser/pdf/type"
)

// Compile-time guarantees that the pdf-package TableBuilder fakes (and the
// production DeepDocTableBuilder reachable from here) satisfy the
// interface after the FinalizeGrid / AttachSpanInfo extension. Missing a
// method on any implementer fails the build (RED). The cgo&&manual fake
// PythonIntermediateTableBuilder is covered by the same extension in
// replay_analyzer_test.go but is not compiled in the default build.
var (
	_ pdf.TableBuilder = (*staticTableBuilder)(nil)
	_ pdf.TableBuilder = (*table.DeepDocTableBuilder)(nil)
)
