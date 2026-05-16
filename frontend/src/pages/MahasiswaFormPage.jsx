import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { GraduationCap, Mail, MapPin, Save, Undo2, UserRound } from 'lucide-react'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { jurusanApi } from '../api/jurusan'
import { mahasiswaApi } from '../api/mahasiswa'
import { Button } from '../components/Button'
import { Field, inputClass, textareaClass } from '../components/Field'
import { Panel } from '../components/Panel'
import { ErrorState, LoadingState } from '../components/StateViews'
import { mahasiswaSchema } from '../schemas/mahasiswaSchema'

const defaultValues = {
  nim: '',
  nama: '',
  umur: 18,
  tanggal_lahir: '',
  alamat: '',
  email: '',
  jurusan_id: '',
}

export function MahasiswaFormPage() {
  const { id } = useParams()
  const isEdit = Boolean(id)
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const form = useForm({
    resolver: zodResolver(mahasiswaSchema),
    defaultValues,
  })
  const detailQuery = useQuery({
    queryKey: ['mahasiswa-detail', id],
    queryFn: () => mahasiswaApi.detail(id),
    enabled: isEdit,
  })
  const jurusanQuery = useQuery({
    queryKey: ['jurusan-options'],
    queryFn: () => jurusanApi.list({ page: 1, limit: 100, sort: 'nama_jurusan', order: 'asc' }),
  })
  const mutation = useMutation({
    mutationFn: (payload) => (isEdit ? mahasiswaApi.update(id, payload) : mahasiswaApi.create(payload)),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['mahasiswa'] })
      queryClient.invalidateQueries({ queryKey: ['dashboard-summary'] })
      navigate('/mahasiswa')
    },
  })

  useEffect(() => {
    if (detailQuery.data?.data) {
      const data = detailQuery.data.data
      form.reset({
        nim: data.nim ?? '',
        nama: data.nama ?? '',
        umur: data.umur ?? 18,
        tanggal_lahir: data.tanggal_lahir ? data.tanggal_lahir.slice(0, 10) : '',
        alamat: data.alamat ?? '',
        email: data.email ?? '',
        jurusan_id: data.jurusan_id ?? '',
      })
    }
  }, [detailQuery.data, form])

  if (detailQuery.isLoading || jurusanQuery.isLoading) return <LoadingState />
  if (detailQuery.isError) return <ErrorState error={detailQuery.error} />
  if (jurusanQuery.isError) return <ErrorState error={jurusanQuery.error} />

  return (
    <Panel className="max-w-5xl overflow-hidden">
      <form className="space-y-6" onSubmit={form.handleSubmit((values) => mutation.mutate(values))}>
        <div className="border-b border-slate-200/80 bg-slate-50/70 p-5">
          <div className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-xl bg-emerald-50 text-emerald-700">
              <GraduationCap size={21} />
            </div>
            <div>
              <h2 className="text-lg font-extrabold text-slate-950">
                {isEdit ? 'Edit Mahasiswa' : 'Tambah Mahasiswa'}
              </h2>
              <p className="text-sm font-medium text-slate-500">Kelola identitas, kontak, dan jurusan mahasiswa.</p>
            </div>
          </div>
        </div>

        <div className="space-y-5 px-5">
          {mutation.isError ? <ErrorState error={mutation.error} /> : null}

          <FormSection icon={UserRound} title="Identitas Mahasiswa">
            <div className="grid gap-4 lg:grid-cols-3">
              <Field label="NIM" error={form.formState.errors.nim?.message}>
                <input className={inputClass} {...form.register('nim')} placeholder="2201001" />
              </Field>
              <Field label="Nama" error={form.formState.errors.nama?.message}>
                <input className={inputClass} {...form.register('nama')} placeholder="Ivan Saputra" />
              </Field>
              <Field label="Umur" error={form.formState.errors.umur?.message}>
                <input className={inputClass} type="number" min="1" {...form.register('umur')} />
              </Field>
              <Field label="Tgl Lahir" error={form.formState.errors.tanggal_lahir?.message}>
                <input className={inputClass} type="date" {...form.register('tanggal_lahir')} />
              </Field>
              <Field label="Jurusan" error={form.formState.errors.jurusan_id?.message}>
                <select className={inputClass} {...form.register('jurusan_id')}>
                  <option value="">Pilih jurusan</option>
                  {(jurusanQuery.data?.data ?? []).map((item) => (
                    <option key={item.id} value={item.id}>
                      {item.nama_jurusan} - {item.jenjang}
                    </option>
                  ))}
                </select>
              </Field>
            </div>
          </FormSection>

          <FormSection icon={Mail} title="Kontak dan Alamat">
            <div className="grid gap-4 lg:grid-cols-3">
              <Field label="Email" error={form.formState.errors.email?.message}>
                <input className={inputClass} type="email" {...form.register('email')} placeholder="nama@email.com" />
              </Field>
              <div className="lg:col-span-3">
                <Field label="Alamat" error={form.formState.errors.alamat?.message}>
                  <textarea className={textareaClass} {...form.register('alamat')} placeholder="Alamat lengkap" />
                </Field>
              </div>
            </div>
          </FormSection>

          <div className="flex items-start gap-3 rounded-xl border border-sky-100 bg-sky-50 p-4 text-sm text-sky-800">
            <MapPin className="mt-0.5 shrink-0" size={18} />
            <p className="font-medium">Pastikan jurusan sudah tersedia sebelum menambahkan mahasiswa baru.</p>
          </div>
        </div>
        <div className="flex justify-end gap-2 border-t border-slate-200/80 bg-slate-50/70 p-5">
          <Link to="/mahasiswa">
            <Button type="button" variant="secondary">
              <Undo2 size={16} /> Batal
            </Button>
          </Link>
          <Button type="submit" disabled={mutation.isPending}>
            <Save size={16} /> Simpan
          </Button>
        </div>
      </form>
    </Panel>
  )
}

function FormSection({ icon: Icon, title, children }) {
  return (
    <section className="rounded-xl border border-slate-200 bg-white p-4">
      <div className="mb-4 flex items-center gap-2">
        <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-slate-100 text-slate-700">
          <Icon size={17} />
        </div>
        <p className="text-sm font-bold text-slate-900">{title}</p>
      </div>
      {children}
    </section>
  )
}
