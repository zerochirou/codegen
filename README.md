<div align="center">
  <img src="assets/logo.png" width="100" height="100" alt="codegen logo" />
  <h1>codegen</h1>

  <p><strong>AI Agent Long-Term Memory, Engineering Skills, & Interactive MemoryTUI<br />100% Pure Go · Embedded ChromaDB · Local ONNX Embeddings · Zero External Servers</strong></p>

  <p>
    <a href="https://github.com/zerochirou/codegen/releases"><img src="https://img.shields.io/github/v/release/zerochirou/codegen?include_prereleases&label=release&color=blue" alt="Latest release" /></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT" /></a>
    <img src="https://img.shields.io/badge/go-%3E%3D%201.24-00ADD8?logo=go&logoColor=white" alt="Go Version" />
    <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey" alt="Platforms" />
    <img src="https://img.shields.io/badge/MCP-JSON--RPC%202.0-8A2BE2" alt="MCP Compatible" />
  </p>

  <p>
    <a href="#kenapa-pakai-codegen">Kenapa Codegen</a> ·
    <a href="#quick-start">Quick Start</a> ·
    <a href="#arsitektur--fitur-utama">Fitur Utama</a> ·
    <a href="#dokumentasi-visual-cli--tui">CLI & TUI Gallery</a> ·
    <a href="#workflow-skills-reference">Skills Reference</a> ·
    <a href="#referensi-perintah-cli">Perintah CLI</a> ·
    <a href="#lisensi">Lisensi</a>
  </p>
</div>

<p align="center">
  <img src="assets/cli-tui.png" alt="codegen MemoryTUI Overview" width="920" />
</p>
<p align="center"><sub>MemoryTUI interaktif di terminal dengan navigasi Tab, Full Text Search, Inspector detail, dan Note Graph interaktif ala Obsidian.</sub></p>

---

## Daftar Isi
- [Kenapa Pakai `codegen`?](#kenapa-pakai-codegen)
- [Quick Start](#quick-start)
  - [1. Install CLI](#1-install-cli)
  - [2. Inisialisasi (`codegen init`)](#2-inisialisasi-codegen-init)
  - [3. Mulai Pakai di Agent & Cek di TUI](#3-mulai-pakai-di-agent--cek-di-tui)
- [Arsitektur & Fitur Utama](#arsitektur--fitur-utama)
- [Dokumentasi Visual CLI & TUI](#dokumentasi-visual-cli--tui)
  - [1. CLI Command Overview](#1-cli-command-overview)
  - [2. Agent Skills Registry](#2-agent-skills-registry)
  - [3. Interactive MemoryTUI & Graph](#3-interactive-memorytui--graph)
- [Workflow Skills Reference](#workflow-skills-reference)
  - [1. Mode Otomatis Penuh (End-to-End)](#1-mode-otomatis-penuh-end-to-end)
  - [2. Per Fase Engineering](#2-per-fase-engineering)
  - [3. Manajemen Memory](#3-manajemen-memory)
  - [4. Pindah Agen / Lanjut Sesi (`Checkpoint`)](#4-pindah-agen--lanjut-sesi-checkpoint)
  - [5. Bantuan, Setup, & Red-Team Stress Test](#5-bantuan-setup--red-team-stress-test)
- [Per-Project vs Global Scoping](#per-project-vs-global-scoping)
- [Referensi Perintah CLI](#referensi-perintah-cli)
- [MCP Tools (`codegen run`)](#mcp-tools-codegen-run)
- [Struktur Project & Testing](#struktur-project--testing)
- [Lisensi](#lisensi)

---

## Kenapa Pakai `codegen`?

Tanpa sistem memory & workflow terstruktur, setiap kali sesi chat AI baru dimulai:
- **Agent Mengalami Amnesia Konteks**: Lupa arsitektur project, preferensi tim, dependensi, dan keputusan di sesi sebelumnya.
- **Trial-and-Error Boros Token**: Agent langsung mengedit kode sebelum menganalisis dampak dependensi atau memverifikasi rancangan.
- **Tidak Ada Transparansi**: Tidak ada tempat visual lokal untuk menginspeksi atau menghapus hal-hal yang disimpan oleh AI.

Dengan **`codegen`**:
1. **`codegen init`** — Konfigurasi instan ChromaDB lokal terisolasi, mendaftarkan MCP server `codegen-memory`, dan menginstal 18 workflow skills siap pakai.
2. **Ingatan Jangka Panjang Vektor** — Menggunakan ChromaDB embedded dalam Go (`all-MiniLM-L6-v2`) untuk pencarian semantik berkecepatan tinggi tanpa dependensi Python atau Docker eksternal.
3. **`codegen tui`** — Antarmuka terminal interaktif bergaya Obsidian Note Graph, Inspector, dan Session Context untuk mengontrol penuh data memori agent.

---

## Quick Start

### 1. Install CLI

Jalankan installer resmi (mendukung **macOS, Linux, FreeBSD, WSL, dan Windows Git Bash**):

```bash
curl -LsSf https://zerochirou.com/codegen | sh
```

Untuk **Windows PowerShell**:

```powershell
irm https://raw.githubusercontent.com/zerochirou/codegen/master/scripts/install.ps1 | iex
```

Atau jika Go (`>= 1.24`) sudah terpasang di sistem:

```bash
go install github.com/zerochirou/codegen/cmd/codegen@latest
```

### 2. Inisialisasi (`codegen init`)

Masuk ke folder project Anda, lalu jalankan:

```bash
codegen init
```

Wizard interaktif Clack-style akan memandu konfigurasi:
- **Install scope**: `Per-project` (default) atau `Global`
- **Project name** & **ChromaDB storage path**
- **Install agent skills?**: `Yes` / `No`

### 3. Mulai Pakai di Agent & Cek di TUI

Berikan instruksi langsung ke agent kesayangan Anda (Cursor, Claude Code, Antigravity, Gemini CLI, dll.):

```text
/remember Project ini memakai Go 1.26, Cobra untuk CLI, dan semua handler wajib memiliki unit test.
/codegen Tambahkan flag --json pada subcommand version
```

Buka terminal untuk memantau node ingatan secara visual:

```bash
codegen tui
```

---

## Arsitektur & Fitur Utama

- **100% Embedded ChromaDB (Zero External Infrastructure)**: Berjalan di memori proses dengan persistensi SQLite lokal. Tidak butuh container Docker, server cloud, atau koneksi eksternal.
- **Local Neural Embeddings**: Model ONNX embedding `all-MiniLM-L6-v2` tersemat langsung untuk inferensi vektor semantik cepat dan hemat memori.
- **Standard MCP Protocol**: Mengimplementasikan JSON-RPC 2.0 stdio Model Context Protocol (MCP) yang kompatibel dengan seluruh runtime AI modern.
- **Obsidian-Style Note Graph**: Visualisasi relasi antar memori berdasarkan tag, relasi tautan (`links`), dan `[[wiki-links]]` langsung di terminal.
- **Skills Ecosystem**: Terintegrasi dengan ekosistem [skills.sh](https://skills.sh) untuk kemudahan menambah dan mengupdate skill agent.

---

## Dokumentasi Visual CLI & TUI

### 1. CLI Command Overview
Antarmuka baris perintah `codegen` dengan ASCII header dan daftar subcommand lengkap:

<p align="center">
  <img src="assets/cli-help.png" alt="codegen CLI Help" width="920" />
</p>

### 2. Interactive MemoryTUI — Note Graph
Visualisasi graf keterhubungan memori ala Obsidian langsung di terminal (dukung drag-and-drop, zoom, pan, dan filter tag/orphan):

<p align="center">
  <img src="assets/tui-graph.png" alt="codegen MemoryTUI Note Graph" width="920" />
</p>

### 3. Memory Inspector & Session Context
Inspeksi data memori semantik secara detail dan pantau utilisasi token context window:

<p align="center">
  <img src="assets/tui-inspector.png" alt="codegen Memory Inspector" width="920" />
</p>

<p align="center">
  <img src="assets/tui-session.png" alt="codegen Session Context Token Usage" width="920" />
</p>

### 4. Agent Skills Registry
Manajemen dan status instalasi skills yang terpasang di project atau secara global:

<p align="center">
  <img src="assets/cli-skills.png" alt="codegen Skills List" width="820" />
</p>

---

## Workflow Skills Reference

Saat `codegen init` dijalankan, **18 engineering workflow skills** terpasang dan dapat dipanggil kapan saja menggunakan prefix `/<nama-skill>`:

### 1. Mode Otomatis Penuh (End-to-End)

| Skill | Kapan Dipakai | Alur Kerja |
| --- | --- | --- |
| `/codegen` | Fitur baru, refaktor besar, atau bugfix komprehensif | Menjalankan siklus 6 fase berurutan: `recall → architect → impact → build → review → ship` |
| `/codegen-auto-pilot` | Task kompleks yang memerlukan integrasi lintas domain | Menjalankan pipeline `/codegen` secara otonom dengan deteksi dan pemanggilan dinamis MCP/skill eksternal |

### 2. Per Fase Engineering

Gunakan fase satuan saat Anda ingin mengarahkan alur kerja agen langkah demi langkah:

| Skill | Fokus Utama | Output Kunci |
| --- | --- | --- |
| `/recall` | Awal sesi atau sebelum mengubah modul yang sudah ada | Menarik keputusan arsitektur dan konteks dari `codegen-memory` |
| `/architect` | Saat instruksi masih ambigu atau membutuhkan blueprint teknis | Rencana arsitektur, interface, edge cases, dan skenario verifikasi |
| `/impact` | Setelah rencana selesai, sebelum mulai mengedit berkas | Pemetaan file caller, dependensi, unit test, dan runtime behavior |
| `/build` | Rencana terverifikasi dan siap implementasi | Kode modular bersih, zero-duplication, sesuai kaidah codebase |
| `/review` | Setelah modifikasi selesai atau sebelum melakukan commit | Audit diff bergaya Staff Engineer + validasi test, lint, dan build nyata |
| `/ship` | Pekerjaan selesai dan terverifikasi penuh | Menyimpan keputusan penting ke `codegen-memory` & membuat summary |
| `/create-pr` | Siap mengajukan Pull Request ke GitHub | Validasi branch/diff/template, push aman, dan eksekusi `gh pr create` |

### 3. Manajemen Memory

Kelola apa yang harus diingat atau dilupakan oleh AI di ChromaDB:

| Skill | Fungsi | Keterangan |
| --- | --- | --- |
| `/remember` | Simpan aturan tim atau konvensi baru | Memeriksa duplikasi sebelum menyimpan ke vektor store |
| `/update-memory` | Perbarui keputusan lama yang telah berubah | Modifikasi node secara in-place via `memory_id` |
| `/forget` | Hapus ingatan usang atau salah | Pembersihan node dengan `delete_memory` |
| `/codegen-memory` | Tata kelola metadata, tags, dan tipe node | Standar tagging (`decision`, `architecture`, `preference`, `checkpoint`) |

### 4. Pindah Agen / Lanjut Sesi (`Checkpoint`)

| Skill | Fungsi | Alur |
| --- | --- | --- |
| `/handoff` | Ganti model, window penuh, atau lanjut esok hari | Menyimpan checkpoint progres ke memori agar agen lain dapat melanjutkan seketika |

### 5. Bantuan, Setup, & Red-Team Stress Test

| Skill | Fungsi | Keterangan |
| --- | --- | --- |
| `/codegen-help` | Ringkasan cepat daftar skill | Cheatsheet seluruh perintah `/codegen` |
| `/codegen-setup` | Verifikasi instalasi lingkungan | Validasi binary CLI, storage path, config, dan skills |
| `/setup-codegen-memory` | Troubleshooting koneksi MCP | Diagnostik mendalam status ChromaDB dan environment variables |
| `/the-opposite` | Adversarial / Red-team testing | Injeksi simulasi defect realistis untuk menguji ketangguhan test suite |

---

## Per-Project vs Global Scoping

Anda dapat menentukan isolasi basis data memori saat menjalankan `codegen init`:

| Mode | Lokasi Database ChromaDB | File Konfigurasi | Cara Buka TUI |
| --- | --- | --- | --- |
| **Per-project** (default) | `<project>/chroma_data` | `.codegen/config.json`, `.gemini/mcp_config.json`, `.agents/skills/` | `codegen tui` |
| **Global** | `~/.codegen/chroma_data` | `~/.codegen/config.json`, `~/.gemini/config/mcp_config.json`, `~/.gemini/config/skills/` | `codegen tui --global` |

---

## Referensi Perintah CLI

```bash
codegen                     # Menampilkan ASCII logo, deskripsi, dan bantuan
codegen --version           # Menampilkan versi rilis (-v, codegen version)

codegen init                # Wizard interaktif (Clack-style)
codegen init --project -y   # Setup per-project non-interaktif
codegen init --global -y    # Setup global non-interaktif
# Flags: --name <nama>, --path <dir>, --no-skills

codegen tui                 # Buka MemoryTUI per-project
codegen tui --global        # Buka MemoryTUI global (-g)
codegen tui -c <collection> # Tentukan koleksi ChromaDB (default: 'default')

codegen run                 # Jalankan server MCP (stdio JSON-RPC 2.0)
codegen skills list         # Cek daftar dan status sinkronisasi skills
codegen skills update       # Update/sync skills di project saat ini
codegen skills update -g    # Update/sync skills secara global
codegen skills add <source> # Install skill baru via skills.sh
codegen delete              # Hapus konfigurasi dan registrasi MCP (--global / --path / --purge)
codegen update              # Update binary CLI dari GitHub via go install
codegen uninstall           # Hapus instalasi binary codegen
```

---

## MCP Tools (`codegen run`)

Server MCP mengekspos 3 tool inti berstandar JSON-RPC 2.0:

- **`save_memory`**: `(content, memory_id?, tags?, node_type?, links?, collection_name?, workspace_path?)`
- **`search_memory`**: `(query, n_results?, collection_name?, workspace_path?)`
- **`delete_memory`**: `(memory_id, collection_name?, workspace_path?)`

---

## Struktur Project & Testing

```text
.
├── assets/             # Dokumentasi visual (logo, terminal CLI, skills list, TUI)
├── assets.go           # Embed .agents/skills ke binary Go (go:embed)
├── cmd/codegen/        # Entrypoint binary CLI
├── internal/
│   ├── brand/          # Logo ASCII Shadow & styling terminal
│   ├── chroma/         # Path scoping + embedded ChromaDB PersistentClient
│   ├── cli/            # Subcommand Cobra & flags
│   ├── initwizard/     # Clack-style setup & delete wizard
│   ├── mcp/            # Stdio JSON-RPC MCP server
│   ├── skills/         # Engine sinkronisasi skills (lokal & remote)
│   └── tui/            # Bubble Tea + Lipgloss MemoryTUI
├── .agents/skills/     # 18 bundled agent skills
└── scripts/            # Script setup & installer (install.sh, setup.sh, install.ps1)
```

Untuk menjalankan pengujian unit test lengkap:

```bash
go test ./...
```

---

## Lisensi

Didistribusikan di bawah lisensi terbuka [MIT](./LICENSE).
