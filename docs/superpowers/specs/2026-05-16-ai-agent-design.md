# AI Agent Design

## Goal

Tambahkan AI Agent ke Sistem Manajemen Data Mahasiswa agar user dapat mengelola data melalui prompt, file CSV/Excel/PDF, dan action plan yang aman, tanpa melanggar arsitektur PRD.

## Guardrails

- Frontend tetap consumer API.
- DeepSeek API key hanya ada di backend.
- AI Agent tidak boleh query PostgreSQL langsung.
- Semua aksi CRUD tetap melewati service backend dan validasi backend.
- AI hanya boleh menjalankan tool yang di-whitelist.
- Preview Mode menjadi default.
- Full Access Mode tetap dibatasi oleh whitelist tool dan validasi backend.

## Navigation

Tambahkan menu `AI Agent` di sidebar pada posisi kedua:

1. Dashboard.
2. AI Agent.
3. Jurusan.
4. Mahasiswa.

Route frontend:

```text
/ai-agent
```

## Frontend UX

Halaman AI Agent memakai layout operasional, bukan landing page.

Area utama:

- Chat prompt input.
- Segmented mode selector: `Preview` dan `Full Access`.
- Upload area untuk `.csv`, `.xlsx`, dan `.pdf`.
- Action Plan panel untuk Preview Mode.
- Execution Result panel untuk hasil eksekusi.
- Conversation history lokal selama session berjalan.

Preview Mode flow:

1. User mengirim prompt dan optional file.
2. Backend mengembalikan action plan.
3. Frontend menampilkan daftar aksi, data yang akan dibuat/diubah/dihapus, warning, dan invalid rows.
4. User klik `Approve & Execute`.
5. Frontend memanggil endpoint execute.
6. Frontend refresh query dashboard/list terkait.

Full Access Mode flow:

1. User memilih Full Access.
2. User mengirim prompt dan optional file.
3. Backend boleh langsung mengeksekusi tool yang aman/di-whitelist.
4. Frontend menampilkan hasil eksekusi dan warning.
5. Frontend refresh query dashboard/list terkait.

## Backend API

Tambahkan endpoint:

```text
POST /api/ai/agent
POST /api/ai/agent/execute
```

`POST /api/ai/agent` menerima:

- `mode`: `preview` atau `full_access`.
- `prompt`: teks prompt user.
- `file`: optional multipart upload.
- `conversation_id`: optional.

`POST /api/ai/agent/execute` menerima:

- `action_plan`: object action plan yang dihasilkan Preview Mode.

Response tetap memakai format PRD:

```json
{
  "success": true,
  "message": "Action plan generated",
  "data": {
    "reply": "Saya menyiapkan rencana aksi.",
    "requires_approval": true,
    "action_plan": {
      "actions": []
    },
    "warnings": []
  }
}
```

## Backend Structure

Tambahkan file dengan responsibility jelas:

```text
backend/
├── ai/
│   ├── deepseek_client.go
│   ├── agent_service.go
│   ├── action_executor.go
│   ├── file_parser.go
│   └── prompts.go
├── controllers/
│   └── ai_controller.go
```

Responsibility:

- `deepseek_client.go`: HTTP client ke DeepSeek.
- `agent_service.go`: orkestrasi prompt, mode, tool call, dan action plan.
- `action_executor.go`: validasi dan eksekusi whitelisted actions melalui service backend.
- `file_parser.go`: parse CSV/XLSX/PDF menjadi structured text/data.
- `prompts.go`: system prompt dan schema instruksi agent.
- `ai_controller.go`: request/response HTTP.

## DeepSeek Integration

Environment backend:

```env
DEEPSEEK_API_KEY=
DEEPSEEK_BASE_URL=https://api.deepseek.com
DEEPSEEK_MODEL=deepseek-v4-pro
```

Backend memanggil DeepSeek dengan instruksi:

- Output harus JSON valid.
- Jika mode preview, output action plan saja.
- Jika mode full_access, boleh meminta eksekusi tool yang di-whitelist.
- Tidak boleh membuat tool/action di luar daftar.
- Tidak boleh meminta raw SQL.

## Whitelisted Tools

Tool awal:

- `list_jurusan`
- `search_jurusan`
- `create_jurusan`
- `list_mahasiswa`
- `search_mahasiswa`
- `create_mahasiswa`
- `bulk_create_mahasiswa`
- `update_mahasiswa`
- `delete_mahasiswa`
- `dashboard_summary`
- `analyze_uploaded_file`

Action executor harus memanggil service backend, bukan repository langsung dari controller AI.

## File Upload

Supported:

- CSV.
- XLSX.
- PDF text-based.

Rules:

- File size dibatasi lewat config backend.
- Parser menghasilkan normalized rows atau plain text context.
- Jika parser gagal, backend mengembalikan error dan tidak melakukan eksekusi.
- Ambiguous rows masuk warning/invalid rows.

## Validation

Backend wajib:

- Validasi mode.
- Validasi prompt tidak kosong.
- Validasi action plan schema.
- Validasi setiap mahasiswa/jurusan dengan business rules yang sudah ada.
- Handle duplicate NIM.
- Handle duplicate nama jurusan.
- Return partial result untuk bulk create jika sebagian gagal.

## Testing

Backend:

- Unit test action executor untuk mode preview dan full access.
- Unit test validation action plan.
- Unit test file parser CSV minimal.
- Unit test duplicate NIM handling pada bulk create.

Frontend:

- Build/lint harus pass.
- Manual QA untuk Preview Mode.
- Manual QA untuk Full Access Mode.
- Manual QA upload CSV sample.

## Non-Goals

- Auth/role permission.
- Long-term chat memory database.
- Streaming response.
- OCR PDF image-based.
- AI direct SQL execution.
- AI access to arbitrary backend filesystem.

