# CleanMyDrive AI — Safety, Evidence & Recovery Architecture

This document defines the deterministic safety invariants implemented in **Phase 4** (`backend/safety/`, `backend/simulator/`, `backend/quarantine/`, and `backend/cleanup/`).

## 1. Three-Tier Protection Model (`FR-008`)

| Tier | Description | Enforcement |
|---|---|---|
| **Tier 1: Safe Auto-Clean** | Verified disposable temp files and regenerable caches | Requires rule validation, lock check, path canonicalization, and user preview settings |
| **Tier 2: Review First** | Browser caches, game caches, stale project artifacts, dev caches | Mandatory Dry-Run Preview and explicit approval; routed to Quarantine or Recycle Bin |
| **Tier 3: Protected** | Drive roots, Windows system folders (`System32`, `SysWOW64`, `WinSxS`, `Boot`, `Servicing`), `Program Files`, personal folders (`Documents`, `Pictures`, `Videos`, `Music`, `Desktop`, and opt-in `Downloads`), `.git`/`.hg`/`.svn` repos, database files (`.sqlite`, `.db`, `.mdf`, `.ldf`, `.ibd`), `.env` secrets, AI model weights (`.gguf`, `.safetensors`, `.ckpt`, `.onnx`), symlinks/junctions, and user-defined protected paths | Hard-blocked by `safety.FilterApproved()` before `CleanupExecutor` or `Simulator` can act |

### Project Artifact Exception (`IsArtifactSafe`)
Stale project artifacts (`node_modules`, `dist`, `target`, `.venv`, etc.) may live beneath `Documents` or `Desktop`. `IsArtifactSafe()` permits inspecting only the regenerable artifact subdirectory while still blocking symlinks, drive roots, system directories, user-protected paths, `.git` markers, `.env` files, databases, and AI model weights located inside the artifact directory.

## 2. Deterministic Cleanup Confidence & Evidence Score

Every cleanup candidate receives a transparent `0–100` score computed strictly from verifiable signals (never AI confidence):

- `+30`: Matched verified bundled detection rule
- `+25`: Known regenerable cache or build artifact (`+5` otherwise)
- `+15`: No active file locks detected (`-20` if locked)
- `+15`: Parent application process is not running (`-15` if running)
- `+15`: Target path validated with non-zero measured size
- `-10`: Target modified within the last 24 hours

Levels: **High** (`80–100`), **Moderate** (`50–79`), **Low** (`0–49`).

## 3. What-If Storage Simulator

`backend/simulator` evaluates rule cleanups, stale project artifact pruning, and cross-drive relocations without touching the filesystem. Outputs include per-drive before/after capacity, recovered and shifted byte totals, risk-tier breakdowns, and reversibility notes.

## 4. Crash-Safe Cleanup State Machine & Quarantine Vault

1. Before deleting or moving an approved target, `cleanup.Executor` writes an `in_progress` row to `cleanup_history`.
2. Immediately after execution, the row transitions to `success`, `skipped_locked`, `skipped_protected`, or `failed`.
3. On application startup, `RecoverInterrupted()` marks orphaned `in_progress` rows from unexpected crashes as `failed` (`"interrupted by unexpected application shutdown"`).
4. Supported targets are moved to `%LOCALAPPDATA%\CleanMyDriveAI\Quarantine\<cleanup_id>\` alongside a `manifest.json` storing `original_path`, `stored_path`, `size_bytes`, `quarantined_at`, and `expires_at`.
5. Cleanup IDs are validated against `^[a-zA-Z0-9][a-zA-Z0-9_\-]{0,63}$` to prevent path traversal during restore or deletion.
6. Startup runs `PurgeExpired()` and `PurgeOverCapacity(maxGB)` (evicting oldest entries first) to bound vault storage.
