import { useMutation } from '@tanstack/react-query'
import { ArrowUp, Bot, CheckCircle2, Loader2, Paperclip, ShieldCheck, Square, Trash2, X, Zap } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { aiAgentApi } from '../api/aiAgent'
import { getErrorMessage } from '../api/client'
import { Button } from '../components/Button'
import {
  PromptInput,
  PromptInputAction,
  PromptInputActions,
  PromptInputTextarea,
} from '../components/PromptInput'
import { ShiningText } from '../components/ShiningText'
import { exportMappedRows } from '../utils/exportData'

const modes = [
  {
    value: 'preview',
    label: 'Preview',
    fullLabel: 'Preview Mode',
    icon: ShieldCheck,
    description: 'AI menyusun action plan dulu sebelum eksekusi.',
  },
  {
    value: 'full_access',
    label: 'Full Access',
    fullLabel: 'Full Access',
    icon: Zap,
    description: 'AI langsung menjalankan aksi via backend whitelist.',
  },
]

const storageKeys = {
  mode: 'ai-agent-mode',
  messages: 'ai-agent-messages',
  latestPlan: 'ai-agent-latest-plan',
}

export function AIAgentPage() {
  const [mode, setMode] = useState(() => loadStoredValue(storageKeys.mode, 'preview'))
  const [prompt, setPrompt] = useState('')
  const [file, setFile] = useState(null)
  const [messages, setMessages] = useState(() => loadStoredValue(storageKeys.messages, []))
  const [latestPlan, setLatestPlan] = useState(() => loadStoredValue(storageKeys.latestPlan, null))
  const uploadInputRef = useRef(null)
  const transcriptRef = useRef(null)

  useEffect(() => {
    localStorage.setItem(storageKeys.mode, JSON.stringify(mode))
  }, [mode])

  useEffect(() => {
    localStorage.setItem(storageKeys.messages, JSON.stringify(messages.slice(-50)))
  }, [messages])

  useEffect(() => {
    if (latestPlan) {
      localStorage.setItem(storageKeys.latestPlan, JSON.stringify(latestPlan))
      return
    }
    localStorage.removeItem(storageKeys.latestPlan)
  }, [latestPlan])

  useEffect(() => {
    transcriptRef.current?.scrollIntoView({ block: 'end', behavior: 'smooth' })
  }, [messages, latestPlan, prompt])

  const sendMutation = useMutation({
    mutationFn: aiAgentApi.send,
    onSuccess: (response) => {
      const data = response.data
      downloadAgentExport(data?.execution_result?.export_file)
      const actionPlan = data?.action_plan ?? null
      setLatestPlan(actionPlan)
      setMessages((current) => [
        ...current,
        { role: 'user', text: prompt, fileName: file?.name ?? null },
        {
          role: 'agent',
          text: data?.reply ?? response.message,
          warnings: data?.warnings ?? [],
          result: data?.requires_approval ? null : data?.execution_result,
          plan: actionPlan,
        },
      ])
      setPrompt('')
      setFile(null)
      if (uploadInputRef.current) uploadInputRef.current.value = ''
    },
  })

  const executeMutation = useMutation({
    mutationFn: aiAgentApi.execute,
    onSuccess: (response) => {
      const data = response.data
      downloadAgentExport(data?.execution_result?.export_file)
      setMessages((current) => [
        ...current,
        {
          role: 'agent',
          text: data?.reply ?? response.message,
          warnings: data?.warnings ?? [],
          result: hasExecutionResult(data?.execution_result) ? data.execution_result : null,
        },
      ])
      setLatestPlan(null)
    },
  })

  const selectedMode = useMemo(() => modes.find((item) => item.value === mode), [mode])
  const canSend = Boolean((prompt.trim() || file) && !sendMutation.isPending)
  const isLoading = sendMutation.isPending || executeMutation.isPending

  function submitPrompt() {
    if (!canSend) return
    sendMutation.mutate({ mode, prompt, file, conversationContext: buildConversationContext(messages) })
  }

  function clearHistory() {
    setMessages([])
    setLatestPlan(null)
    localStorage.removeItem(storageKeys.messages)
    localStorage.removeItem(storageKeys.latestPlan)
  }

  function removeFile() {
    setFile(null)
    if (uploadInputRef.current) uploadInputRef.current.value = ''
  }

  return (
    <div className="mx-auto flex min-h-[calc(100vh-11.5rem)] max-w-4xl flex-col">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="inline-flex rounded-full border border-zinc-200 bg-white p-1 shadow-sm shadow-zinc-950/[0.03]">
          {modes.map((item) => {
            const Icon = item.icon
            const active = mode === item.value

            return (
              <button
                key={item.value}
                type="button"
                onClick={() => setMode(item.value)}
                className={[
                  'inline-flex h-9 items-center gap-2 rounded-full px-3 text-xs font-extrabold transition',
                  active ? 'bg-zinc-950 text-white shadow-sm' : 'text-zinc-500 hover:bg-zinc-100 hover:text-zinc-950',
                ].join(' ')}
                title={item.description}
              >
                <Icon size={15} />
                {item.label}
              </button>
            )
          })}
        </div>

        <div className="flex items-center gap-2">
          <span className="hidden text-xs font-semibold text-zinc-500 sm:inline">{selectedMode.description}</span>
          {messages.length ? (
            <button
              type="button"
              onClick={clearHistory}
              className="inline-flex h-9 w-9 items-center justify-center rounded-full border border-zinc-200 bg-white text-zinc-500 shadow-sm transition hover:border-rose-200 hover:bg-rose-50 hover:text-rose-600"
              aria-label="Bersihkan riwayat chat"
              title="Bersihkan riwayat chat"
            >
              <Trash2 size={15} />
            </button>
          ) : null}
        </div>
      </div>

      <div className="flex flex-1 flex-col gap-5 pb-5">
        {messages.length === 0 ? (
          <EmptyChat />
        ) : (
          <div className="flex flex-col gap-5">
            {messages.map((message, index) => (
              <ChatMessage
                key={`${message.role}-${index}`}
                message={message}
                canApprove={Boolean(latestPlan?.actions?.length && message.plan?.actions?.length && mode === 'preview')}
                onApprove={() => executeMutation.mutate(latestPlan)}
                approving={executeMutation.isPending}
              />
            ))}
          </div>
        )}

        {sendMutation.isPending ? (
          <div className="flex items-center gap-3 px-1">
            <AgentAvatar />
            <ShiningText text="AI sedang menyusun jawaban..." />
          </div>
        ) : null}

        {(sendMutation.isError || executeMutation.isError) && (
          <div className="rounded-2xl border border-rose-100 bg-rose-50 px-4 py-3 text-sm font-semibold text-rose-700">
            {getErrorMessage(sendMutation.error ?? executeMutation.error)}
          </div>
        )}
        <div ref={transcriptRef} />
      </div>

      <div className="sticky bottom-0 z-20 pb-4 pt-3">
        <PromptInput
          value={prompt}
          onValueChange={setPrompt}
          isLoading={isLoading}
          onSubmit={submitPrompt}
          disabled={isLoading}
          maxHeight={180}
          className="bg-white/95 backdrop-blur-xl"
        >
          {file ? (
            <div className="flex flex-wrap gap-2 pb-2">
              <div className="flex max-w-full items-center gap-2 rounded-xl border border-zinc-200 bg-zinc-50 px-3 py-2 text-sm font-semibold text-zinc-700">
                <Paperclip size={16} />
                <span className="max-w-[220px] truncate">{file.name}</span>
                <button
                  type="button"
                  onClick={removeFile}
                  className="rounded-full p-1 text-zinc-400 transition hover:bg-zinc-200 hover:text-zinc-900"
                  aria-label="Hapus file"
                >
                  <X size={14} />
                </button>
              </div>
            </div>
          ) : null}

          <PromptInputTextarea placeholder="Tulis perintah untuk AI Agent..." />

          <PromptInputActions className="justify-between pt-2">
            <PromptInputAction tooltip="Upload CSV/XLSX/PDF">
              <label className="flex h-9 w-9 cursor-pointer items-center justify-center rounded-full text-zinc-500 transition hover:bg-zinc-100 hover:text-zinc-950">
                <input
                  ref={uploadInputRef}
                  type="file"
                  accept=".csv,.xlsx,.pdf"
                  className="hidden"
                  onChange={(event) => setFile(event.target.files?.[0] ?? null)}
                />
                <Paperclip size={19} />
              </label>
            </PromptInputAction>

            <PromptInputAction tooltip={isLoading ? 'Sedang memproses' : 'Kirim prompt'}>
              <button
                type="button"
                onClick={submitPrompt}
                disabled={!canSend}
                className="flex h-9 w-9 items-center justify-center rounded-full bg-zinc-950 text-white shadow-sm transition hover:bg-zinc-800 disabled:cursor-not-allowed disabled:bg-zinc-300"
                aria-label="Kirim prompt"
              >
                {isLoading ? <Square size={16} className="fill-current" /> : <ArrowUp size={18} />}
              </button>
            </PromptInputAction>
          </PromptInputActions>
        </PromptInput>
      </div>
    </div>
  )
}

function downloadAgentExport(exportFile) {
  if (!exportFile?.rows?.length) return
  exportMappedRows({
    format: exportFile.format,
    rows: exportFile.rows,
    filename: exportFile.filename || 'ai-agent-export',
    title: exportFile.title || 'AI Agent Export',
  })
}

function EmptyChat() {
  return (
    <div className="flex flex-1 flex-col items-center justify-center py-16 text-center">
      <div className="flex h-14 w-14 items-center justify-center rounded-2xl border border-zinc-200 bg-white text-zinc-950 shadow-sm">
        <Bot size={25} />
      </div>
      <h2 className="mt-5 text-2xl font-extrabold text-zinc-950">Mulai dari satu prompt</h2>
      <p className="mt-2 max-w-lg text-sm font-medium leading-6 text-zinc-500">
        Minta AI mencari data, membuat jurusan, menambah mahasiswa, atau memproses file. Semua aksi tetap lewat backend
        whitelist.
      </p>
    </div>
  )
}

function ChatMessage({ message, canApprove, onApprove, approving }) {
  const isUser = message.role === 'user'

  return (
    <div className={['flex gap-3', isUser ? 'justify-end' : 'justify-start'].join(' ')}>
      {!isUser ? <AgentAvatar /> : null}
      <div className={['flex max-w-[88%] flex-col gap-2 sm:max-w-[76%]', isUser ? 'items-end' : 'items-start'].join(' ')}>
        <div
          className={[
            'text-sm font-medium leading-6',
            isUser
              ? 'rounded-3xl bg-zinc-950 px-4 py-3 text-white shadow-sm shadow-zinc-950/10'
              : 'bg-transparent px-0 py-1 text-zinc-700',
          ].join(' ')}
        >
          <p className="whitespace-pre-line">{message.text}</p>
          {message.fileName ? (
            <div className="mt-2 inline-flex items-center gap-2 rounded-xl bg-white/10 px-2.5 py-1.5 text-xs font-semibold">
              <Paperclip size={13} />
              {message.fileName}
            </div>
          ) : null}
          {message.warnings?.length ? (
            <ul className="mt-2 flex flex-col gap-1 text-xs font-semibold text-amber-600">
              {message.warnings.map((warning) => (
                <li key={warning}>{warning}</li>
              ))}
            </ul>
          ) : null}
          {message.result ? <ExecutionResult result={message.result} /> : null}
        </div>

        {message.plan?.actions?.length ? (
          <ActionPlanPreview plan={message.plan} canApprove={canApprove} onApprove={onApprove} approving={approving} />
        ) : null}
      </div>
    </div>
  )
}

function AgentAvatar() {
  return (
    <div className="mt-1 flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-zinc-200 bg-white text-zinc-800 shadow-sm">
      <Bot size={16} />
    </div>
  )
}

function ActionPlanPreview({ plan, canApprove, onApprove, approving }) {
  return (
    <div className="w-full rounded-2xl border border-zinc-200 bg-zinc-50/80 p-3">
      <div className="flex items-center justify-between gap-3">
        <p className="text-xs font-extrabold uppercase text-zinc-500">Action Plan</p>
        <span className="rounded-full bg-white px-2 py-1 text-[11px] font-bold text-zinc-500">
          {plan.actions.length} aksi
        </span>
      </div>
      <div className="mt-2 flex flex-col gap-2">
        {plan.actions.map((action, index) => (
          <div key={`${action.tool}-${index}`} className="rounded-xl border border-zinc-200 bg-white px-3 py-2">
            <p className="text-sm font-bold text-zinc-900">{action.tool}</p>
            <p className="mt-1 text-xs font-medium leading-5 text-zinc-500">
              {action.summary || 'Agent menyiapkan aksi terstruktur.'}
            </p>
          </div>
        ))}
      </div>
      {canApprove ? (
        <Button type="button" className="mt-3 w-full" onClick={onApprove} disabled={approving}>
          {approving ? <Loader2 className="animate-spin" size={16} /> : <CheckCircle2 size={16} />}
          Approve & Execute
        </Button>
      ) : null}
    </div>
  )
}

function ExecutionResult({ result }) {
  return (
    <div className="mt-3 grid grid-cols-2 gap-2 text-center text-xs sm:grid-cols-4">
      <ResultPill label="Create" value={result.created} />
      <ResultPill label="Update" value={result.updated} />
      <ResultPill label="Delete" value={result.deleted} />
      <ResultPill label="Fail" value={result.failed} />
    </div>
  )
}

function ResultPill({ label, value }) {
  return (
    <div className="rounded-xl bg-zinc-50 px-2 py-1.5">
      <p className="font-extrabold text-zinc-950">{value ?? 0}</p>
      <p className="text-[10px] font-bold uppercase text-zinc-400">{label}</p>
    </div>
  )
}

function hasExecutionResult(result) {
  if (!result) return false
  return Boolean(result.created || result.updated || result.deleted || result.failed)
}

function loadStoredValue(key, fallback) {
  try {
    const raw = localStorage.getItem(key)
    return raw ? JSON.parse(raw) : fallback
  } catch {
    return fallback
  }
}

function buildConversationContext(messages) {
  return messages
    .slice(-10)
    .map((message) => {
      const role = message.role === 'user' ? 'user' : 'agent'
      const warnings = message.warnings?.length ? `\nwarnings: ${message.warnings.join('; ')}` : ''
      return `${role}: ${message.text}${warnings}`
    })
    .join('\n')
}
