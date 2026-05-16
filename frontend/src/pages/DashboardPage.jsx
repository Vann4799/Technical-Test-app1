import { useQuery } from '@tanstack/react-query'
import { BookOpen, GraduationCap, TrendingUp, Users } from 'lucide-react'
import { dashboardApi } from '../api/dashboard'
import { mahasiswaApi } from '../api/mahasiswa'
import { Panel } from '../components/Panel'
import { EmptyState, ErrorState, LoadingState } from '../components/StateViews'
import { compactNumber, formatDate } from '../utils/format'

export function DashboardPage() {
  const summaryQuery = useQuery({
    queryKey: ['dashboard-summary'],
    queryFn: () => dashboardApi.summary(),
  })
  const mahasiswaQuery = useQuery({
    queryKey: ['dashboard-mahasiswa'],
    queryFn: () => mahasiswaApi.list({ page: 1, limit: 5, sort: 'created_at', order: 'desc' }),
  })

  if (summaryQuery.isLoading) return <LoadingState />
  if (summaryQuery.isError) return <ErrorState error={summaryQuery.error} />

  const summary = summaryQuery.data?.data ?? {}
  const stats = summary.by_jurusan ?? []
  const recent = mahasiswaQuery.data?.data ?? []

  return (
    <div className="space-y-6">
      <section className="overflow-hidden rounded-2xl border border-slate-200/80 bg-[#0d1b2f] p-5 text-white shadow-[0_22px_60px_rgba(15,23,42,0.16)]">
        <div className="flex flex-col gap-5 lg:flex-row lg:items-end lg:justify-between">
          <div>
            <p className="text-sm font-semibold text-emerald-200">Ringkasan Akademik</p>
            <h2 className="mt-2 max-w-2xl text-2xl font-extrabold tracking-normal md:text-3xl">
              Pantau mahasiswa, jurusan, dan distribusi relasi dari satu dashboard.
            </h2>
          </div>
          <div className="grid grid-cols-3 gap-3 rounded-xl bg-white/8 p-3 text-center">
            <MiniSignal label="Mahasiswa" value={summary.total_mahasiswa} />
            <MiniSignal label="Jurusan" value={summary.total_jurusan} />
            <MiniSignal label="Relasi" value={stats.length} />
          </div>
        </div>
      </section>

      <div className="grid gap-4 md:grid-cols-3">
        <Metric title="Total Mahasiswa" value={summary.total_mahasiswa} icon={Users} tone="emerald" />
        <Metric title="Total Jurusan" value={summary.total_jurusan} icon={BookOpen} tone="amber" />
        <Metric title="Relasi Aktif" value={stats.length} icon={GraduationCap} tone="sky" />
      </div>

      <div className="grid gap-5 xl:grid-cols-[1fr_1.4fr]">
        <Panel>
          <div className="border-b border-slate-200/80 p-5">
            <div className="flex items-center justify-between gap-3">
              <div>
                <h2 className="font-bold text-slate-950">Statistik Jurusan</h2>
                <p className="text-sm font-medium text-slate-500">Distribusi mahasiswa per jurusan.</p>
              </div>
              <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-emerald-50 text-emerald-700">
                <TrendingUp size={19} />
              </div>
            </div>
          </div>
          <div className="space-y-4 p-5">
            {stats.length === 0 ? (
              <EmptyState label="Belum ada statistik." />
            ) : (
              stats.map((item) => (
                <div key={item.jurusan_id} className="rounded-xl border border-slate-100 bg-slate-50/70 p-3">
                  <div className="flex items-center justify-between text-sm">
                    <span className="font-bold text-slate-800">{item.nama_jurusan}</span>
                    <span className="font-semibold text-slate-500">{item.total} mahasiswa</span>
                  </div>
                  <div className="mt-3 h-2.5 rounded-full bg-white">
                    <div
                      className="h-2.5 rounded-full bg-gradient-to-r from-emerald-500 to-sky-400"
                      style={{
                        width: `${Math.min(100, (item.total / Math.max(summary.total_mahasiswa, 1)) * 100)}%`,
                      }}
                    />
                  </div>
                </div>
              ))
            )}
          </div>
        </Panel>

        <Panel>
          <div className="border-b border-slate-200/80 p-5">
            <h2 className="font-bold text-slate-950">Mahasiswa Terbaru</h2>
            <p className="text-sm font-medium text-slate-500">Data terakhir dari API mahasiswa.</p>
          </div>
          {mahasiswaQuery.isLoading ? (
            <LoadingState />
          ) : recent.length === 0 ? (
            <EmptyState label="Belum ada mahasiswa." />
          ) : (
            <>
              <div className="space-y-3 p-4 sm:hidden">
                {recent.map((item) => (
                  <RecentMobileItem key={item.id} item={item} />
                ))}
              </div>
              <div className="hidden overflow-x-auto sm:block">
                <table className="w-full text-left text-sm">
                  <thead className="bg-slate-50/90 text-xs uppercase text-slate-500">
                    <tr>
                      <th className="px-4 py-3">NIM</th>
                      <th className="px-4 py-3">Nama</th>
                      <th className="px-4 py-3">Jurusan</th>
                      <th className="px-4 py-3">Dibuat</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {recent.map((item) => (
                      <tr key={item.id} className="table-row-hover hover:bg-emerald-50/40">
                        <td className="px-4 py-4 font-bold text-slate-900">{item.nim}</td>
                        <td className="px-4 py-4">
                          <div className="flex items-center gap-3">
                            <div className="flex h-9 w-9 items-center justify-center rounded-full bg-slate-900 text-xs font-bold text-white">
                              {item.nama?.slice(0, 2).toUpperCase()}
                            </div>
                            <span className="font-semibold text-slate-800">{item.nama}</span>
                          </div>
                        </td>
                        <td className="px-4 py-4">
                          <span className="rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-bold text-emerald-700">
                            {item.jurusan?.nama_jurusan ?? '-'}
                          </span>
                        </td>
                        <td className="px-4 py-4 text-slate-500">{formatDate(item.created_at)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </>
          )}
        </Panel>
      </div>
    </div>
  )
}

function Metric({ title, value, icon: Icon, tone }) {
  const tones = {
    emerald: 'bg-emerald-50 text-emerald-700',
    amber: 'bg-amber-50 text-amber-700',
    sky: 'bg-sky-50 text-sky-700',
  }
  return (
    <Panel className="p-5">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm font-semibold text-slate-500">{title}</p>
          <p className="mt-2 text-4xl font-extrabold text-slate-950">{compactNumber(value)}</p>
          <p className="mt-2 text-xs font-semibold text-slate-400">Tersinkron dari database</p>
        </div>
        <div className={`flex h-12 w-12 items-center justify-center rounded-xl ${tones[tone]}`}>
          <Icon size={22} />
        </div>
      </div>
    </Panel>
  )
}

function RecentMobileItem({ item }) {
  return (
    <div className="rounded-xl border border-slate-100 bg-slate-50/80 p-3">
      <div className="flex items-center gap-3">
        <div className="flex h-10 w-10 items-center justify-center rounded-full bg-slate-900 text-xs font-bold text-white">
          {item.nama?.slice(0, 2).toUpperCase()}
        </div>
        <div className="min-w-0">
          <p className="truncate font-bold text-slate-900">{item.nama}</p>
          <p className="text-xs font-semibold text-slate-500">{item.nim}</p>
        </div>
      </div>
      <div className="mt-3 flex items-center justify-between gap-2 text-xs">
        <span className="rounded-full bg-emerald-50 px-2.5 py-1 font-bold text-emerald-700">
          {item.jurusan?.nama_jurusan ?? '-'}
        </span>
        <span className="font-semibold text-slate-500">{formatDate(item.created_at)}</span>
      </div>
    </div>
  )
}

function MiniSignal({ label, value }) {
  return (
    <div className="min-w-20 rounded-lg bg-white/8 px-3 py-2">
      <p className="text-xl font-extrabold">{compactNumber(value)}</p>
      <p className="mt-1 text-[11px] font-semibold text-slate-300">{label}</p>
    </div>
  )
}
