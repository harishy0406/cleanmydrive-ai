package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"cleanmydrive-ai/backend/analyzer"
	"cleanmydrive-ai/backend/database"
	"cleanmydrive-ai/backend/footprints"
	"cleanmydrive-ai/backend/memory"
	"cleanmydrive-ai/backend/platform"
	"cleanmydrive-ai/backend/rules"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubProvider struct{}

func (s *stubProvider) ListDrives() ([]platform.DriveInfo, error) {
	return []platform.DriveInfo{
		{DrivePath: `C:\`, VolumeLabel: "OS", TotalCapacity: 500_000_000_000, UsedBytes: 400_000_000_000, AvailableBytes: 100_000_000_000, UsedPercent: 80},
	}, nil
}

func (s *stubProvider) LatestDetection() *analyzer.DetectionReport {
	return &analyzer.DetectionReport{
		TotalCleanable: 4_000_000_000,
		RuleMatches: []rules.RuleMatch{
			{
				RuleID:      "chrome-browser-cache",
				RuleName:    "Google Chrome Cache",
				AppName:     "Google Chrome",
				Path:        `C:\Users\Test\AppData\Local\Google\Chrome\Cache`,
				SizeBytes:   4_000_000_000,
				RiskTier:    rules.RiskReview,
				Regenerable: true,
			},
		},
		AppFootprints: []footprints.AppFootprint{
			{AppName: "Google Chrome", TotalBytes: 8_000_000_000, CleanableBytes: 4_000_000_000},
		},
	}
}

func (s *stubProvider) MemorySummary(int) (memory.Summary, error) {
	return memory.Summary{TotalReclaimedBytes: 2_000_000_000, TotalRejectedCount: 1}, nil
}

func TestValidateCitedPathsFlagsUngroundedClaims(t *testing.T) {
	known := []string{`C:\Users\Test\AppData\Local\Google\Chrome\Cache`, `C:\`}
	text := `Largest cache is C:\Users\Test\AppData\Local\Google\Chrome\Cache and hallucinated D:\Fake\Folder.`
	check := ValidateCitedPaths(text, known)

	assert.Contains(t, check.VerifiedPaths, `C:\Users\Test\AppData\Local\Google\Chrome\Cache`)
	assert.Contains(t, check.UngroundedPaths, `D:\Fake\Folder`)
}

func TestSanitizeAndParseInvestigationJSON(t *testing.T) {
	raw := "```json\n{\"probable_purpose\":\"Browser cache\",\"confidence\":\"medium\",\"investigation_steps\":[\"Check parent\"],\"safety_note\":\"Review first\"}\n```"
	inv, err := ParseInvestigationJSON(raw, `C:\Some\Cache`)
	require.NoError(t, err)
	assert.Equal(t, "medium", inv.Confidence)
	assert.Equal(t, "Browser cache", inv.ProbablePurpose)
}

func TestModelManagerCatalogAndDelete(t *testing.T) {
	dir := t.TempDir()
	mgr, err := NewModelManager(dir)
	require.NoError(t, err)

	cat := mgr.ListCatalog()
	require.NotEmpty(t, cat)
	assert.False(t, cat[0].Installed)

	fakeModel := filepath.Join(dir, cat[0].FileName)
	require.NoError(t, os.WriteFile(fakeModel, []byte("GGUF"), 0o600))

	spec, ok := mgr.FindModel(cat[0].ID)
	require.True(t, ok)
	assert.True(t, spec.Installed)

	require.NoError(t, mgr.DeleteModel(cat[0].ID))
	specAfter, _ := mgr.FindModel(cat[0].ID)
	assert.False(t, specAfter.Installed)
}

func TestAssistantOfflineFallbackAndMockLlamaServer(t *testing.T) {
	base := t.TempDir()
	db, err := database.Open(filepath.Join(base, "ai.db"))
	require.NoError(t, err)
	defer db.Close()

	models, err := NewModelManager(filepath.Join(base, "models"))
	require.NoError(t, err)
	rt := NewRuntimeManager(filepath.Join(base, "rt"), models, nil)
	svc := NewService(db, models, rt, &stubProvider{}, nil)

	// 1. Offline fallback mode (no llama-server running).
	reply, err := svc.Ask(context.Background(), "", "Which application is consuming the most storage?")
	require.NoError(t, err)
	assert.Equal(t, "deterministic_offline", reply.Mode)
	assert.Contains(t, reply.Message.Content, "Google Chrome")

	// 2. Mock local llama-server endpoint.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{
					"message": map[string]string{
						"content": `Check C:\Users\Test\AppData\Local\Google\Chrome\Cache (verified) vs D:\NoSuchDir.`,
					},
				},
			},
		})
	}))
	defer ts.Close()
	rt.SetCustomEndpoint(ts.URL)

	llmReply, err := svc.Ask(context.Background(), reply.ConversationID, "Why is C full?")
	require.NoError(t, err)
	assert.Equal(t, "local_llm", llmReply.Mode)
	assert.Contains(t, llmReply.VerifiedPaths, `C:\Users\Test\AppData\Local\Google\Chrome\Cache`)
	assert.Contains(t, llmReply.UngroundedPaths, `D:\NoSuchDir`)

	// Conversation persistence check.
	convs, err := svc.ListConversations()
	require.NoError(t, err)
	require.Len(t, convs, 1)

	msgs, err := svc.GetMessages(convs[0].ConversationID)
	require.NoError(t, err)
	assert.Len(t, msgs, 4)

	inv := svc.InvestigateUnknownFolder(context.Background(), `C:\Unknown\ShaderCache`, 1024*1024, 5, map[string]int64{".bin": 1024 * 1024})
	assert.NotEmpty(t, inv.ProbablePurpose)
	assert.NotEmpty(t, inv.InvestigationSteps)

	require.NoError(t, svc.ClearConversations())
	empty, err := svc.ListConversations()
	require.NoError(t, err)
	assert.Empty(t, empty)
}
