# CleanMyDrive AI — AI-Powered Windows Disk Cleanup & Storage Intelligence

[![Platform: Windows](https://img.shields.io/badge/Platform-Windows%2010%20%2F%2011-0078D6?logo=windows&logoColor=white)](https://www.microsoft.com/windows)
[![Desktop: Wails v2](https://img.shields.io/badge/Desktop-Wails%20v2-DF0000?logo=wails&logoColor=white)](https://wails.io/)
[![Backend: Go](https://img.shields.io/badge/Backend-Go%201.22+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Frontend: React 19](https://img.shields.io/badge/Frontend-React%2019-61DAFB?logo=react&logoColor=black)](https://react.dev/)
[![Language: TypeScript](https://img.shields.io/badge/Language-TypeScript-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Styling: Tailwind CSS v4](https://img.shields.io/badge/Styling-Tailwind%20CSS%20v4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![Database: SQLite](https://img.shields.io/badge/Database-SQLite%20(WAL)-003B57?logo=sqlite&logoColor=white)](https://www.sqlite.org/)
[![Rules: YAML](https://img.shields.io/badge/Rules-YAML%20Declarative-CB171E?logo=yaml&logoColor=white)](rules/)
[![Local AI: llama.cpp](https://img.shields.io/badge/Local%20AI-llama.cpp%20%2F%20GGUF-111827?logo=ollama&logoColor=white)](https://github.com/ggerganov/llama.cpp)
[![Testing: Vitest](https://img.shields.io/badge/Tests-Go%20Test%20%2B%20Vitest-6E9F18?logo=vitest&logoColor=white)](https://vitest.dev/)

> **CleanMyDrive AI** is a lightweight, local-first Windows desktop application that analyzes disk storage, tracks continuous space leaks, maps complete application footprints, simulates cleanup outcomes before deleting a single file, and answers storage questions using an optional local LLM (`llama.cpp`)—with zero personal file uploads.

**Understand before cleaning. Protect before deleting. Optimize intelligently.**

---

## Architecture Overview

```text
+------------------------------------------------------------------+
|                 React 19 + TypeScript Frontend                   |
|  - Dashboard        - Storage Analyzer   - Cleanup & Footprints  |
|  - Ask My Storage   - Storage History    - Preventive Optimizer  |
|  - Cleanup History  - Digital Twin       - Settings & Budgets    |
+-------------------------------+----------------------------------+
                                | Wails v2 IPC Bindings & Events
                                v
+------------------------------------------------------------------+
|                  Go Backend Application Layer                    |
|   app  |  config  |  logger  |  database (SQLite WAL)            |
+-------------------------------+----------------------------------+
        |                         |                          |
        v                         v                          v
+------------------+    +--------------------+    +--------------------+
| Discovery & Scan |    | Detection & Safety |    | Proactive Intel    |
| - Drive Discovery|    | - YAML Rule Engine |    | - Snapshot Engine  |
| - Known Folders  |    | - App Footprints   |    | - Space Leak Det.  |
| - Concurrent Walk|    | - AI Model Manager |    | - Budgets & OLS    |
| - Junction Guard |    | - Project Lifecycle|    | - Relocation Adv.  |
+------------------+    | - 3-Tier Safety    |    | - Digital Twin     |
                        | - Evidence Score   |    | - Personal Memory  |
                        | - What-If Sim.     |    +--------------------+
                        | - Quarantine Vault |               |
                        +--------------------+               v
                                |                  +--------------------+
                                v                  | Optional Local AI  |
                        +--------------------+     | - llama-server     |
                        | Windows OS Adapter |     | - 127.0.0.1 Only   |
                        | - Win32 APIs       |     | - Metadata Only    |
                        | - SHFileOperationW |     | - Offline Fallback |
                        | - Uninstall Reg.   |     +--------------------+
                        +--------------------+
```

---

## Key Features

### Storage Intelligence Triad
1. **Space Leak Detective (`backend/leaks/`)**
   - Tracks folder growth velocity (`bytes/day`) across `previous`, `24h`, `7d`, and `30d` snapshot windows.
   - Detects **post-cleanup regrowth** by cross-referencing SQLite `cleanup_history`.
   - Correlates active Windows processes (`dockerd.exe`, `vmmemwsl`, `chrome.exe`, `node.exe`, etc.) to pinpoint likely writers.

2. **App Footprint Detective (`backend/footprints/`)**
   - Aggregates scattered app data (install directories from the Windows Uninstall Registry, `%LOCALAPPDATA%`, `%APPDATA%`, `%USERPROFILE%`, and matched rules) into unified **App Footprint** cards separating cleanable caches from protected user profiles.

3. **What-If Storage Simulator (`backend/simulator/`)**
   - Deterministically previews before/after drive usage, recovery totals, risk-tier breakdowns, cross-drive relocations, and project artifact pruning without modifying disk state.

### Core Capabilities
- **Concurrent Storage Scanner (`backend/scanner/`):** Bounded worker pool with `context.Context` cancellation, Windows reparse-point/junction loop prevention, permission-error tolerance (`measured` vs `incomplete` status propagation), `.git` detection, and a top-N largest-files min-heap.
- **Declarative Bloat Detection (`backend/rules/`, `rules/`):** 16 bundled YAML rules across **Windows**, **Browsers**, **Gaming**, **Creators**, and **Developers** with anti-traversal validation, Ed25519 manifest signature verification, and strict exclusion of cookies/passwords/history.
- **AI Model Storage Manager (`backend/aimodels/`):** Inventories `.gguf`, Ollama, Hugging Face, LM Studio, Stable Diffusion (`.safetensors`/`.ckpt`), and `chroma.sqlite3` assets, detects duplicates via partial SHA-256 hashing, and enforces **review-only** protection.
- **Project Lifecycle Cleanup (`backend/projects/`):** Identifies stale developer and creative projects and measures regenerable artifacts (`node_modules`, `target`, `.venv`, `dist`, `build`, `CacheClip`) while locking `.git` and source code.
- **3-Tier Safety Engine & Evidence Score (`backend/safety/`):** Hard-blocks drive roots, Windows system folders, `Program Files`, personal folders (`Documents`, `Pictures`, `Videos`, `Music`, `Desktop`, opt-in `Downloads`), `.git`/`.hg`/`.svn` repos, databases, `.env` secrets, AI model weights, and symlinks/junctions. Scores every candidate deterministically from `0–100`.
- **Quarantine Vault & Crash-Safe Cleanup (`backend/quarantine/`, `backend/cleanup/`):** Mandatory Dry-Run Preview, Recycle Bin integration (`SHFileOperationW`), recoverable Quarantine vault with `manifest.json` + retention/quota eviction, and startup `RecoverInterrupted()` for orphaned `in_progress` rows.
- **Ask My Storage & Personal Storage Memory (`backend/ai/`, `backend/memory/`):** Connects to a loopback-only `llama-server` (`127.0.0.1`) using curated quantized GGUF models (Qwen 2.5 1.5B/3B, Phi-3.5 Mini, Gemma 2 2B) with metadata-only context, anti-hallucination path validation, and grounded deterministic offline fallback.
- **Storage Budgets & Exhaustion Forecasting (`backend/budgets/`):** Category caps with `warning` (≥85%) and `exceeded` (≥100%) alerts plus OLS exhaustion forecasting strictly gated on `≥4` complete snapshots spanning `≥3` days.
- **Intelligent Relocation & Guided Workflows (`backend/relocator/`, `backend/optimizer/`):** Suggests app-native cross-drive relocations (`ANDROID_HOME`, `HF_HOME`, `OLLAMA_MODELS`, `npm_config_cache`, `GRADLE_USER_HOME`) and opt-in workflows for Docker, WSL2 VHDX compaction, Hibernation, and cache caps.
- **Storage Digital Twin (`backend/twin/`):** Live relationship graph linking drives → apps, projects & AI runtimes → caches, artifacts & models persisted in SQLite.

---

## Technology Stack

| Layer | Technologies |
|---|---|
| **Desktop Shell** | ![Wails](https://img.shields.io/badge/-Wails%20v2-DF0000?logo=wails&logoColor=white&style=flat-square) Windows WebView2, `asInvoker` least-privilege manifest |
| **Backend Core** | ![Go](https://img.shields.io/badge/-Go%201.22+-00ADD8?logo=go&logoColor=white&style=flat-square) `golang.org/x/sys/windows`, `gopkg.in/yaml.v3`, `log/slog` |
| **Frontend UI** | ![React](https://img.shields.io/badge/-React%2019-61DAFB?logo=react&logoColor=black&style=flat-square) ![TypeScript](https://img.shields.io/badge/-TypeScript-3178C6?logo=typescript&logoColor=white&style=flat-square) ![Vite](https://img.shields.io/badge/-Vite%207-646CFF?logo=vite&logoColor=white&style=flat-square) ![Tailwind CSS](https://img.shields.io/badge/-Tailwind%20v4-06B6D4?logo=tailwindcss&logoColor=white&style=flat-square) Lucide Icons, Recharts |
| **Database** | ![SQLite](https://img.shields.io/badge/-SQLite-003B57?logo=sqlite&logoColor=white&style=flat-square) Pure-Go `modernc.org/sqlite` (WAL mode, zero CGO required) |
| **Local AI** | ![llama.cpp](https://img.shields.io/badge/-llama.cpp-111827?logo=ollama&logoColor=white&style=flat-square) `llama-server` sidecar, quantized GGUF models |
| **Testing** | ![Vitest](https://img.shields.io/badge/-Vitest-6E9F18?logo=vitest&logoColor=white&style=flat-square) React Testing Library, `go test`, `testify` |

---

## Directory Structure

```text
cleanmydrive-ai/
├── backend/
│   ├── ai/             # GGUF catalog, llama-server manager, guardrails, Ask My Storage
│   ├── aimodels/       # Local AI model inventory & partial SHA-256 duplicate detection
│   ├── analyzer/       # Coordinates rules, footprints, AI models & project lifecycle
│   ├── app/            # Wails-bound service facade & lifecycle wiring
│   ├── budgets/        # Soft category budgets & gated OLS exhaustion forecaster
│   ├── cleanup/        # Dry-run previewer, crash-safe executor, audit log
│   ├── config/         # Atomic JSON config persistence (%LOCALAPPDATA%\CleanMyDriveAI)
│   ├── database/       # Pure-Go SQLite connection & embedded SQL migrations
│   ├── discovery/      # Drive overview aggregation & SQLite upsert
│   ├── footprints/     # App Footprint Detective (multi-location aggregation)
│   ├── leaks/          # Space Leak Detective (velocity, regrowth, process correlation)
│   ├── logger/         # Rotated structured JSON slog logger
│   ├── memory/         # Personal Storage Memory store & privacy reset
│   ├── optimizer/      # Opt-in Docker, WSL2, Hibernation & cache-cap workflows
│   ├── platform/       # Cross-platform OSAdapter boundary + windows/ Win32 impl
│   ├── projects/       # Stale dev/media project artifact detector
│   ├── quarantine/     # Recoverable Quarantine vault with retention & quota eviction
│   ├── relocator/      # App-native cross-drive relocation advisor
│   ├── rules/          # Declarative YAML rule loader, validator & matcher
│   ├── safety/         # 3-tier protection engine & deterministic Evidence Score
│   ├── scanner/        # Concurrent directory walker & SQLite batch store
│   ├── simulator/      # Deterministic What-If Storage Simulator
│   ├── snapshots/      # Point-in-time snapshots & historical diff engine
│   └── twin/           # Storage Digital Twin graph builder
├── frontend/
│   └── src/
│       ├── components/ # Sidebar & UI primitives
│       ├── pages/      # All 8 live desktop views + Vitest unit tests
│       ├── services/   # Typed Wails IPC client
│       └── types/      # Shared TypeScript domain contracts
├── rules/              # Embedded YAML rule packs (windows, browsers, gaming, creators, developers)
├── docs/               # SAFETY.md, AI_DESIGN.md
├── build/windows/      # Manifest (asInvoker), icon & NSIS installer config
├── main.go             # Wails application entry point
└── wails.json          # Wails build configuration
```

---

## Development Setup

### Prerequisites
- **Windows 10 / 11** with WebView2 Runtime
- **Go 1.22+**
- **Node.js 20+** and **npm**
- **Wails CLI v2:**
  ```powershell
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
  ```

### Run in Development Mode
```powershell
wails dev
```

### Build Production Executable
```powershell
wails build
# Outputs: build/bin/CleanMyDriveAI.exe
```

### Run Tests & Verification
```powershell
# Backend tests (21 tested packages) & static check
go test -count=1 ./backend/...
go vet ./...

# Frontend unit tests & TypeScript production build
cd frontend
npm test
npm run build
```

---

## Development Status

| Phase | Scope | Status |
|---|---|---|
| **Phase 1** | Wails foundation, SQLite schema, config, Windows drive discovery & UI shell | Merged ([PR #1](https://github.com/harishy0406/cleanmydrive-ai/pull/1)) |
| **Phase 2** | Concurrent filesystem scanner, junction guards, live progress & Storage Analyzer UI | Merged ([PR #2](https://github.com/harishy0406/cleanmydrive-ai/pull/2)) |
| **Phase 3** | Declarative YAML rules, App Footprint Detective, AI Model Manager & Project Lifecycle | Merged ([PR #3](https://github.com/harishy0406/cleanmydrive-ai/pull/3)) |
| **Phase 4** | 3-Tier Safety, Evidence Score, What-If Simulator, Quarantine Vault & Crash-Safe Cleanup | Merged ([PR #4](https://github.com/harishy0406/cleanmydrive-ai/pull/4), [PR #5](https://github.com/harishy0406/cleanmydrive-ai/pull/5)) |
| **Phase 5** | Local `llama.cpp` AI, Personal Storage Memory & Ask My Storage | Merged ([PR #6](https://github.com/harishy0406/cleanmydrive-ai/pull/6)) |
| **Phase 6** | Snapshots, Space Leak Detective, Budgets, Relocation, Workflows & Storage Digital Twin | Merged ([PR #7](https://github.com/harishy0406/cleanmydrive-ai/pull/7)) |
| **Phase 7** | Unified Dashboard polish, security hardening, CI/CD & Windows installer release | Next |

---

## Documentation

- [Safety, Evidence & Recovery Architecture](docs/SAFETY.md)
- [Local AI & Personal Storage Memory Design](docs/AI_DESIGN.md)

---

## Author

**M Harish Gautham**  
M.Tech in Software Engineering  
Project: **CleanMyDrive AI**
