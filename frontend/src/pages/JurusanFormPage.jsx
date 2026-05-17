import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { BookOpen, Save, Undo2 } from 'lucide-react'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { jurusanApi } from '../api/jurusan'
import { Button } from '../components/Button'
import { Field, inputClass } from '../components/Field'
import { Panel } from '../components/Panel'
import { ErrorState, LoadingState } from '../components/StateViews'
import { jurusanSchema } from '../schemas/jurusanSchema'

export function JurusanFormPage() {
  const { id } = useParams()
  const isEdit = Boolean(id)
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const form = useForm({
    resolver: zodResolver(jurusanSchema),
    defaultValues: { nama_jurusan: '', fakultas: '', jenjang: 'S1' },
  })
  const detailQuery = useQuery({
    queryKey: ['jurusan-detail', id],
    queryFn: () => jurusanApi.detail(id),
    enabled: isEdit,
  })
  const mutation = useMutation({
    mutationFn: (payload) => (isEdit ? jurusanApi.update(id, payload) : jurusanApi.create(payload)),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['jurusan'] })
      navigate('/jurusan')
    },
  })

  useEffect(() => {
    if (detailQuery.data?.data) {
      form.reset({
        nama_jurusan: detailQuery.data.data.nama_jurusan ?? '',
        fakultas: detailQuery.data.data.fakultas ?? '',
        jenjang: detailQuery.data.data.jenjang ?? '',
      })
    }
  }, [detailQuery.data, form])

  if (detailQuery.isLoading) return <LoadingState />
  if (detailQuery.isError) return <ErrorState error={detailQuery.error} />

  return (
    <Panel className="mx-auto max-w-3xl overflow-hidden">
      <form className="space-y-4 sm:space-y-6" onSubmit={form.handleSubmit((values) => mutation.mutate(values))}>
        <div className="border-b border-zinc-200/80 bg-zinc-50/75 p-4 sm:p-5">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-zinc-200 bg-zinc-100 text-zinc-800 sm:h-11 sm:w-11">
              <BookOpen size={19} />
            </div>
            <div className="min-w-0">
              <h2 className="text-base font-extrabold text-zinc-950 sm:text-lg">
                {isEdit ? 'Edit Jurusan' : 'Tambah Jurusan'}
              </h2>
              <p className="text-sm font-medium text-zinc-500">Lengkapi identitas akademik jurusan.</p>
            </div>
          </div>
        </div>
        <div className="space-y-4 px-3 sm:space-y-5 sm:px-5">
          {mutation.isError ? <ErrorState error={mutation.error} /> : null}
          <div className="rounded-xl border border-zinc-200 bg-white/80 p-3 sm:p-4">
            <p className="mb-4 text-sm font-bold text-zinc-900">Informasi Jurusan</p>
            <div className="grid gap-4 md:grid-cols-2">
              <Field label="Nama Jurusan" error={form.formState.errors.nama_jurusan?.message}>
                <input className={inputClass} {...form.register('nama_jurusan')} placeholder="Informatika" />
              </Field>
              <Field label="Fakultas" error={form.formState.errors.fakultas?.message}>
                <input className={inputClass} {...form.register('fakultas')} placeholder="Teknik" />
              </Field>
              <Field label="Jenjang" error={form.formState.errors.jenjang?.message}>
                <select className={inputClass} {...form.register('jenjang')}>
                  <option value="D3">D3</option>
                  <option value="D4">D4</option>
                  <option value="S1">S1</option>
                  <option value="S2">S2</option>
                </select>
              </Field>
            </div>
          </div>
        </div>
        <div className="grid grid-cols-2 gap-2 border-t border-zinc-200/80 bg-zinc-50/75 p-3 sm:flex sm:justify-end sm:p-5">
          <Link to="/jurusan">
            <Button type="button" variant="secondary" className="w-full sm:w-auto">
              <Undo2 size={16} /> Batal
            </Button>
          </Link>
          <Button type="submit" className="w-full sm:w-auto" disabled={mutation.isPending}>
            <Save size={16} /> Simpan
          </Button>
        </div>
      </form>
    </Panel>
  )
}
