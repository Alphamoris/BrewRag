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

package nats

import (
	"testing"

	"brewrag/internal/common"
)

// TestSubjectForTierDefaultIsCommunitySubject: the default tier subject must be
// the bare community/OSS subject "tasks.BREWRAG", so the open-source edition's
// single queue maps onto the default lane and one NATS server serves both
// editions.
func TestSubjectForTierDefaultIsCommunitySubject(t *testing.T) {
	got, err := common.SubjectForTier(common.TierDefault)
	if err != nil {
		t.Fatalf("SubjectForTier(TierDefault) returned error: %v", err)
	}
	if got != "tasks.BREWRAG" {
		t.Fatalf("SubjectForTier(TierDefault) = %q, want community subject tasks.BREWRAG", got)
	}
}

// TestDefaultTierReusesCommunityQueueNames: the default lane must reuse the
// community/OSS stream, subject and consumer names (BREWRAG_TASKS /
// tasks.BREWRAG / BREWRAG_CONSUMER) so an OSS split needs no rename and OSS and
// EE can share one NATS server.
func TestDefaultTierReusesCommunityQueueNames(t *testing.T) {
	spec := tierStreams[common.TierDefault]
	if spec.streamName != "BREWRAG_TASKS" {
		t.Fatalf("default tier stream = %q, want BREWRAG_TASKS (community queue name)", spec.streamName)
	}
	if len(spec.subjects) != 1 || spec.subjects[0] != "tasks.BREWRAG" {
		t.Fatalf("default tier subjects = %v, want [tasks.BREWRAG]", spec.subjects)
	}
	if spec.consumerName != "BREWRAG_CONSUMER" {
		t.Fatalf("default tier consumer = %q, want BREWRAG_CONSUMER", spec.consumerName)
	}
}
