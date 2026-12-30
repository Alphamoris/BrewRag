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

package config

import "brewrag/internal/common"

type Config struct {
	serverNames             map[string]string
	general                 GeneralConfig
	generalStorageEngineSet bool
	database                DatabaseConfig
	docEngine               DocEngineConfig
	storageEngine           StorageConfig
	cacheEngine             CacheEngineConfig
	queueEngine             QueueEngineConfig
	analyticEngine          AnalyticEngineConfig
	oTel                    OpenTelemetryConfig

	admin     AdminConfig
	apiServer APIServerConfig
	syncer    SyncerConfig
	ingestor  IngestorConfig
	deepdoc   DeepDocConfig
	memory    MemoryConfig

	log  LogConfig
	smtp common.SMTPConfig

	// From environments
	environments Environments

	// For EE
	defaultModels DefaultModelsConfig
	billing       BillingConfig
	oAuth         OAuthConfig
	audit         AuditConfig
	ingestLog     IngestLogConfig
}

func (c *Config) InitDefaults() {
	c.serverNames["admin"] = "brewrag-admin"
	c.serverNames["api"] = "brewrag-api"
	c.serverNames["ingestor"] = "brewrag-ingestor"
	c.serverNames["syncer"] = "brewrag-syncer"
	c.serverNames["chatter"] = "brewrag-chatter"
	c.serverNames["deepdoc"] = "brewrag-deepdoc"
}
