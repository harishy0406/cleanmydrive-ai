package ai

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cleanmydrive-ai/backend/database"
)

// Conversation represents a persisted Ask My Storage chat thread.
type Conversation struct {
	ConversationID string `json:"conversation_id"`
	Title          string `json:"title"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// Message represents a single user or assistant turn.
type Message struct {
	MessageID       string   `json:"message_id"`
	ConversationID  string   `json:"conversation_id"`
	Role            string   `json:"role"`
	Content         string   `json:"content"`
	ReferencedPaths []string `json:"referenced_paths"`
	CreatedAt       string   `json:"created_at"`
}

// AssistantReply is returned by AskMyStorage with grounding checks and execution mode.
type AssistantReply struct {
	ConversationID  string        `json:"conversation_id"`
	Message         Message       `json:"message"`
	Mode            string        `json:"mode"` // local_llm | deterministic_offline
	VerifiedPaths   []string      `json:"verified_paths"`
	UngroundedPaths []string      `json:"ungrounded_paths"`
}

// Service coordinates local llama.cpp inference, deterministic offline answers,
// unknown folder investigation, and conversation persistence.
type Service struct {
	db      *database.DB
	models  *ModelManager
	runtime *RuntimeManager
	ctxBld  *ContextBuilder
	log     *slog.Logger
	client  *http.Client
}

// NewService constructs the AI Intelligence Service.
func NewService(
	db *database.DB,
	models *ModelManager,
	runtime *RuntimeManager,
	provider StorageContextProvider,
	log *slog.Logger,
) *Service {
	return &Service{
		db:      db,
		models:  models,
		runtime: runtime,
		ctxBld:  NewContextBuilder(provider),
		log:     log,
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

// Shutdown stops any active llama-server subprocess cleanly.
func (s *Service) Shutdown() {
	if s.runtime != nil {
		s.runtime.Stop()
	}
}

// Ask processes a user question against real storage metadata, using local llama-server if ready
// or falling back cleanly to deterministic grounded analysis.
func (s *Service) Ask(ctx context.Context, conversationID, question string) (AssistantReply, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return AssistantReply{}, fmt.Errorf("question must not be empty")
	}

	if conversationID == "" {
		conv, err := s.createConversation(truncateTitle(question))
		if err != nil {
			return AssistantReply{}, err
		}
		conversationID = conv.ConversationID
	}

	if err := s.saveMessage(conversationID, "user", question, nil); err != nil {
		return AssistantReply{}, err
	}

	sc := s.ctxBld.Build()
	mode := "deterministic_offline"
	var answerText string

	if ep := s.runtime.Endpoint(); ep != "" {
		llmText, err := s.callChatCompletion(ctx, ep, question, sc)
		if err == nil && strings.TrimSpace(llmText) != "" {
			answerText = llmText
			mode = "local_llm"
		} else if s.log != nil && err != nil {
			s.log.Warn("local llm call failed, using deterministic fallback", "error", err)
		}
	}

	if answerText == "" {
		answerText = deterministicAnswer(question, sc)
	}

	check := ValidateCitedPaths(answerText, sc.KnownPaths)
	msg := Message{
		MessageID:       newID("msg"),
		ConversationID:  conversationID,
		Role:            "assistant",
		Content:         answerText,
		ReferencedPaths: check.VerifiedPaths,
		CreatedAt:       time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.saveMessageWithID(msg); err != nil {
		return AssistantReply{}, err
	}

	return AssistantReply{
		ConversationID:  conversationID,
		Message:         msg,
		Mode:            mode,
		VerifiedPaths:   check.VerifiedPaths,
		UngroundedPaths: check.UngroundedPaths,
	}, nil
}

// InvestigateUnknownFolder returns a structured analysis using permitted metadata only (FR-016).
func (s *Service) InvestigateUnknownFolder(
	ctx context.Context,
	folderPath string,
	sizeBytes int64,
	fileCount int64,
	extensions map[string]int64,
) UnknownFolderInvestigation {
	if ep := s.runtime.Endpoint(); ep != "" {
		metaJSON, _ := json.Marshal(map[string]any{
			"path":       folderPath,
			"size":       fmtBytes(sizeBytes),
			"file_count": fileCount,
			"extensions": extensions,
		})
		prompt := fmt.Sprintf(
			"Investigate this unidentified Windows folder using ONLY the metadata below. "+
				"Respond strictly with JSON matching {\"probable_purpose\":string,\"confidence\":\"high\"|\"medium\"|\"low\"|\"insufficient_information\",\"investigation_steps\":[string],\"safety_note\":string}. "+
				"Metadata: %s",
			string(metaJSON),
		)
		if raw, err := s.callRawCompletion(ctx, ep, prompt); err == nil {
			if parsed, pErr := ParseInvestigationJSON(raw, folderPath); pErr == nil {
				parsed.Mode = "local_llm"
				return parsed
			}
		}
	}

	return deterministicInvestigation(folderPath, sizeBytes, fileCount, extensions)
}

// ListConversations returns persisted Ask My Storage threads ordered newest-first.
func (s *Service) ListConversations() ([]Conversation, error) {
	if s.db == nil {
		return nil, nil
	}
	rows, err := s.db.SQL().Query(`
		SELECT conversation_id, title, created_at, updated_at
		FROM ai_conversations
		ORDER BY updated_at DESC
		LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Conversation
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ConversationID, &c.Title, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetMessages returns all messages belonging to conversationID.
func (s *Service) GetMessages(conversationID string) ([]Message, error) {
	if s.db == nil {
		return nil, nil
	}
	rows, err := s.db.SQL().Query(`
		SELECT message_id, conversation_id, role, content, referenced_paths_json, created_at
		FROM ai_messages
		WHERE conversation_id = ?
		ORDER BY created_at ASC
	`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Message
	for rows.Next() {
		var m Message
		var refsJSON string
		if err := rows.Scan(&m.MessageID, &m.ConversationID, &m.Role, &m.Content, &refsJSON, &m.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(refsJSON), &m.ReferencedPaths)
		out = append(out, m)
	}
	return out, rows.Err()
}

// ClearConversations removes all stored Ask My Storage threads and messages.
func (s *Service) ClearConversations() error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.SQL().Exec(`DELETE FROM ai_conversations`)
	return err
}

func (s *Service) callChatCompletion(ctx context.Context, endpoint, question string, sc StructuredContext) (string, error) {
	sysPrompt := "You are Ask My Storage inside CleanMyDrive AI on Windows. " +
		"Answer concisely using ONLY the structured metadata provided below. " +
		"Never invent file paths, sizes, or guarantees. Never advise deleting .git repositories, databases, or personal files. " +
		"You cannot execute deletions directly; always direct users to Preview & Clean.\n\n" +
		"METADATA:\n" + sc.ToPromptJSON()

	body := map[string]any{
		"messages": []map[string]string{
			{"role": "system", "content": sysPrompt},
			{"role": "user", "content": question},
		},
		"temperature": 0.2,
		"max_tokens":  512,
	}
	return s.postChat(ctx, endpoint, body)
}

func (s *Service) callRawCompletion(ctx context.Context, endpoint, prompt string) (string, error) {
	body := map[string]any{
		"messages": []map[string]string{
			{"role": "system", "content": "Return strictly valid JSON only."},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.1,
		"max_tokens":  384,
	}
	return s.postChat(ctx, endpoint, body)
}

func (s *Service) postChat(ctx context.Context, endpoint string, payload map[string]any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(endpoint, "/")+"/v1/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("llama-server HTTP %d", resp.StatusCode)
	}
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("empty completion choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

func deterministicAnswer(question string, sc StructuredContext) string {
	q := strings.ToLower(question)

	if strings.Contains(q, "app") || strings.Contains(q, "consuming") || strings.Contains(q, "secret") {
		if len(sc.TopAppFootprints) == 0 {
			return "No application footprints have been analyzed yet. Click Analyze Storage in Cleanup & Intelligence to build unified app breakdowns."
		}
		var b strings.Builder
		b.WriteString("Top applications by unified storage footprint (based on your latest analysis):\n")
		for i, fp := range sc.TopAppFootprints {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "- **%s**: %s total (%s cleanable cache)\n", fp.AppName, fmtBytes(fp.TotalBytes), fmtBytes(fp.CleanableBytes))
		}
		return strings.TrimSpace(b.String())
	}

	if strings.Contains(q, "recover") || strings.Contains(q, "safe") || strings.Contains(q, "clean") {
		if len(sc.TopRuleMatches) == 0 {
			return "No rule-detected cleanup candidates are loaded yet. Run **Analyze Storage** first so I can cite verified targets."
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Detected **%s** across %d verified rule matches:\n", fmtBytes(sc.TotalCleanableBytes), len(sc.TopRuleMatches))
		for i, m := range sc.TopRuleMatches {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "- **%s** (%s, %s): %s\n", m.Name, m.RiskTier, fmtBytes(m.SizeBytes), m.Path)
		}
		b.WriteString("\nUse **Simulate What-If** and **Preview & Clean** before deleting anything.")
		return b.String()
	}

	if strings.Contains(q, "memory") || strings.Contains(q, "reject") || strings.Contains(q, "before") || strings.Contains(q, "keep") {
		return fmt.Sprintf(
			"Over the last 30 days, CleanMyDrive AI recorded **%s** reclaimed across completed cleanups and **%d** user-rejected suggestion(s). Open Settings → Personal Storage Memory to review or reset history.",
			fmtBytes(sc.MemoryReclaimed30d),
			sc.MemoryRejectedCount,
		)
	}

	// Default: drive capacity & top bloat overview.
	var b strings.Builder
	if len(sc.Drives) > 0 {
		b.WriteString("Current drive usage summary:\n")
		for _, d := range sc.Drives {
			fmt.Fprintf(&b, "- **%s** (%s): %.1f%% used — %s free of %s\n",
				d.Path, d.Label, d.UsedPercent, fmtBytes(int64(d.FreeBytes)), fmtBytes(int64(d.TotalBytes)))
		}
	} else {
		b.WriteString("Drive metrics are not loaded yet.\n")
	}
	if sc.TotalCleanableBytes > 0 {
		fmt.Fprintf(&b, "\nPotentially cleanable bloat identified: **%s**.", fmtBytes(sc.TotalCleanableBytes))
		if len(sc.TopRuleMatches) > 0 {
			fmt.Fprintf(&b, " Largest candidate: **%s** (%s) at %s.", sc.TopRuleMatches[0].Name, fmtBytes(sc.TopRuleMatches[0].SizeBytes), sc.TopRuleMatches[0].Path)
		}
	}
	if len(sc.StaleProjects) > 0 {
		fmt.Fprintf(&b, "\nFound **%d** stale project(s) with regenerable build artifacts.", len(sc.StaleProjects))
	}
	if sc.AIModelTotalBytes > 0 {
		fmt.Fprintf(&b, "\nLocal AI models occupy **%s** (%d duplicate file(s)).", fmtBytes(sc.AIModelTotalBytes), sc.AIModelDuplicates)
	}
	return strings.TrimSpace(b.String())
}

func deterministicInvestigation(path string, sizeBytes, fileCount int64, extensions map[string]int64) UnknownFolderInvestigation {
	base := strings.ToLower(filepath.Base(path))
	purpose := "Insufficient metadata to confidently identify this folder's owning application."
	conf := "insufficient_information"

	switch {
	case strings.Contains(base, "cache") || strings.Contains(base, "tmp") || strings.Contains(base, "temp"):
		purpose = "Folder name suggests cached or temporary data generated by an application."
		conf = "medium"
	case strings.Contains(base, "log") || strings.Contains(base, "crash"):
		purpose = "Likely diagnostic logs or crash dump files."
		conf = "medium"
	case strings.Contains(base, "model") || strings.Contains(base, "checkpoint"):
		purpose = "May store local AI model weights or datasets; verify dependent apps before moving or deleting."
		conf = "low"
	}

	type kv struct {
		ext string
		sz  int64
	}
	var pairs []kv
	for ext, sz := range extensions {
		pairs = append(pairs, kv{ext, sz})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].sz > pairs[j].sz })

	steps := []string{
		fmt.Sprintf("Inspect parent directory (%s) to identify the owning vendor or application.", filepath.Dir(path)),
		fmt.Sprintf("Review recent modification dates across the %d file(s) (%s total).", fileCount, fmtBytes(sizeBytes)),
	}
	if len(pairs) > 0 {
		steps = append(steps, fmt.Sprintf("Dominant extension is %s (%s); confirm whether it represents caches, installers, or user data.", pairs[0].ext, fmtBytes(pairs[0].sz)))
	}
	steps = append(steps, "If uncertain, keep the folder protected or test moving it to Quarantine only after closing related apps.")

	return UnknownFolderInvestigation{
		Path:               path,
		ProbablePurpose:    purpose,
		Confidence:         conf,
		InvestigationSteps: steps,
		SafetyNote:         "Do not delete unidentified folders automatically. Never remove files without verifying whether an installed app or project depends on them.",
		Mode:               "deterministic_offline",
	}
}

func (s *Service) createConversation(title string) (Conversation, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	c := Conversation{
		ConversationID: newID("conv"),
		Title:          title,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if s.db != nil {
		_, err := s.db.SQL().Exec(`
			INSERT INTO ai_conversations (conversation_id, title, created_at, updated_at)
			VALUES (?, ?, ?, ?)
		`, c.ConversationID, c.Title, c.CreatedAt, c.UpdatedAt)
		if err != nil {
			return Conversation{}, err
		}
	}
	return c, nil
}

func (s *Service) saveMessage(convID, role, content string, refs []string) error {
	return s.saveMessageWithID(Message{
		MessageID:       newID("msg"),
		ConversationID:  convID,
		Role:            role,
		Content:         content,
		ReferencedPaths: refs,
		CreatedAt:       time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Service) saveMessageWithID(m Message) error {
	if s.db == nil {
		return nil
	}
	refsJSON, _ := json.Marshal(m.ReferencedPaths)
	_, err := s.db.SQL().Exec(`
		INSERT INTO ai_messages (message_id, conversation_id, role, content, referenced_paths_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, m.MessageID, m.ConversationID, m.Role, m.Content, string(refsJSON), m.CreatedAt)
	if err != nil {
		return err
	}
	_, _ = s.db.SQL().Exec(`UPDATE ai_conversations SET updated_at = ? WHERE conversation_id = ?`, m.CreatedAt, m.ConversationID)
	return nil
}

func truncateTitle(q string) string {
	if len(q) <= 48 {
		return q
	}
	return q[:48] + "..."
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
