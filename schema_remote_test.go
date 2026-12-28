package decodo

import (
	"encoding/json"
	"testing"
)

func TestBuildRemoteSchema_MarksAsyncOnlyTargets(t *testing.T) {
	var ir remoteIR
	raw := `{
		"version": "2.17.0",
		"apis": {"webScrapingApi": {"parameters": {}, "targets": {
			"bing_ai_mode": {
				"group": "AI Tools",
				"response_format": "json",
				"async_only": true,
				"parameter_schema": {"type": "object", "properties": {"target": {"const": "bing_ai_mode"}, "prompt": {"type": "string"}}}
			},
			"gemini": {
				"group": "AI Tools",
				"response_format": "json",
				"parameter_schema": {"type": "object", "properties": {"target": {"const": "gemini"}, "prompt": {"type": "string"}}}
			}
		}}}
	}`
	if err := json.Unmarshal([]byte(raw), &ir); err != nil {
		t.Fatalf("unmarshal IR: %v", err)
	}

	schema, err := buildRemoteSchema(&ir)
	if err != nil {
		t.Fatalf("buildRemoteSchema error: %v", err)
	}

	if meta := schema.GetTargetMeta("bing_ai_mode"); meta == nil || !meta.AsyncOnly {
		t.Fatalf("bing_ai_mode meta = %+v, want AsyncOnly", meta)
	}
	if meta := schema.GetTargetMeta("gemini"); meta == nil || meta.AsyncOnly {
		t.Fatalf("gemini meta = %+v, want AsyncOnly false", meta)
	}
}

func TestTargetMetaMap_MarksBingAiModeAsyncOnly(t *testing.T) {
	if meta := TargetMetaMap[TargetBingAiMode]; meta == nil || !meta.AsyncOnly {
		t.Fatalf("TargetMetaMap[TargetBingAiMode] = %+v, want AsyncOnly", meta)
	}
	if meta := TargetMetaMap[TargetGemini]; meta == nil || meta.AsyncOnly {
		t.Fatalf("TargetMetaMap[TargetGemini] = %+v, want AsyncOnly false", meta)
	}
}
