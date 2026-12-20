# CleanMyDrive AI — Local AI & Personal Storage Memory Design

This document describes the privacy-first architecture implemented in **Phase 5** (`backend/ai/` and `backend/memory/`).

## 1. Core Safety & Privacy Invariants

1. **Zero File Content Uploads (`SR-002`):** `ai.ContextBuilder` reads strictly from structured metadata (`drives`, top `rule_matches`, `app_footprints`, stale `projects`, `ai_models_inventory`, and `storage_memory_events`). It never reads raw user file contents.
2. **Process & Execution Isolation:** `backend/ai` has **zero** imports of `backend/cleanup`, `backend/quarantine`, or deletion APIs. `app.go` injects a read-only `readOnlyAIProvider` facade.
3. **Loopback-Only Inference:** `llama-server` (`llama.cpp`) is launched strictly on `127.0.0.1:<ephemeral_port>` with no external network binding and is terminated on application shutdown.
4. **Anti-Hallucination Citation Validation:** `ValidateCitedPaths()` matches known scan paths first (preserving legitimate spaces such as `User Data\Default\Cache`) and flags any remaining Windows paths not backed by current scan data as `ungrounded_paths`.
5. **Graceful Offline Fallback:** When `llama-server` is unavailable or no GGUF model is downloaded, **Ask My Storage** and **Unknown Folder Investigation** fall back seamlessly to deterministic grounded analysis tagged `mode: "deterministic_offline"`.

## 2. Curated Local GGUF Model Catalog

Models are stored under `%LOCALAPPDATA%\CleanMyDriveAI\Models\` with optional SHA-256 verification and user-controlled deletion in Settings:

- `qwen2.5-1.5b-instruct-q4_k_m` (~1.1 GB, 4 GB RAM, Apache-2.0)
- `qwen2.5-3b-instruct-q4_k_m` (~2.1 GB, 6 GB RAM, Apache-2.0)
- `phi-3.5-mini-instruct-q4_k_m` (~2.4 GB, 6 GB RAM, MIT)
- `gemma-2-2b-it-q4_k_m` (~1.7 GB, 5 GB RAM, Gemma Terms)

## 3. Personal Storage Memory (`backend/memory/`)

Backed by SQLite `storage_memory_events`, tracking:
- Cleanup outcomes (`success`, `skipped_locked`, `skipped_protected`, `failed`)
- User-rejected preview items (`user_rejected`) via `ShouldDeprioritize(path)`
- Quarantine restorations (`quarantine_restore`)
- Rolling 30-day summaries exposed both to **Ask My Storage** and Settings, with a one-click **Reset Memory** privacy control.
