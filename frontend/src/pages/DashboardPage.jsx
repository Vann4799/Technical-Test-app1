import { useQuery } from '@tanstack/react-query'
import { TrendingUp } from 'lucide-react'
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
    <div className="space-y-4 sm:space-y-6">
      <section className="-mx-4 overflow-hidden border-y border-zinc-200/80 bg-gradient-to-br from-zinc-950 via-zinc-800 to-zinc-600 px-4 py-5 text-white shadow-sm sm:mx-0 sm:rounded-2xl sm:border sm:p-5">
        <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
          <div className="min-w-0">
            <p className="text-xs font-semibold uppercase tracking-wide text-zinc-300 sm:text-sm sm:normal-case sm:tracking-normal">
              Ringkasan Akademik
            </p>
            <h2 className="mt-2 max-w-2xl text-[1.45rem] font-extrabold leading-tight tracking-normal sm:text-2xl md:text-3xl">
              Pantau mahasiswa, jurusan, dan distribusi relasi dari satu dashboard.
            </h2>
          </div>
          <div className="grid grid-cols-3 gap-2 rounded-2xl border border-white/10 bg-white/10 p-2 text-center shadow-inner sm:gap-3 sm:rounded-xl sm:p-3">
            <MiniSignal label="Mahasiswa" value={summary.total_mahasiswa} />
            <MiniSignal label="Jurusan" value={summary.total_jurusan} />
            <MiniSignal label="Relasi" value={stats.length} />
          </div>
        </div>
      </section>

      <div className="grid gap-4 xl:grid-cols-[1fr_1.4fr] xl:gap-5">
        <Panel>
          <div className="border-b border-zinc-200/80 p-4 sm:p-5">
            <div className="flex items-center justify-between gap-3">
              <div>
                <h2 className="text-[1.05rem] font-bold text-zinc-950 sm:text-base">Statistik Jurusan</h2>
                <p className="text-sm font-medium text-zinc-500">Distribusi mahasiswa per jurusan.</p>
              </div>
              <div className="flex h-9 w-9 items-center justify-center rounded-xl border border-zinc-200 bg-zinc-100 text-zinc-800 sm:h-10 sm:w-10">
                <TrendingUp size={18} />
              </div>
            </div>
          </div>
          <div className="space-y-3 p-3 sm:space-y-4 sm:p-5">
            {stats.length === 0 ? (
              <EmptyState label="Belum ada statistik." />
            ) : (
              stats.map((item) => (
                <div key={item.jurusan_id} className="rounded-xl border border-zinc-200/80 bg-zinc-50/75 p-3">
                  <div className="flex items-center justify-between text-sm">
                    <span className="font-bold text-zinc-800">{item.nama_jurusan}</span>
                    <span className="font-semibold text-zinc-500">{item.total} mahasiswa</span>
                  </div>
                  <div className="mt-3 h-2.5 rounded-full bg-white">
                    <div
                      className="h-2.5 rounded-full bg-gradient-to-r from-zinc-900 via-zinc-500 to-zinc-300"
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
          <div className="border-b border-zinc-200/80 p-4 sm:p-5">
            <h2 className="text-[1.05rem] font-bold text-zinc-950 sm:text-base">Mahasiswa Terbaru</h2>
            <p className="text-sm font-medium text-zinc-500">Data terakhir dari API mahasiswa.</p>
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
                  <thead className="bg-zinc-50/90 text-xs uppercase text-zinc-500">
                    <tr>
                      <th className="px-4 py-3">NIM</th>
                      <th className="px-4 py-3">Nama</th>
                      <th className="px-4 py-3">Jurusan</th>
                      <th className="px-4 py-3">Dibuat</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-zinc-100">
                    {recent.map((item) => (
                      <tr key={item.id} className="table-row-hover hover:bg-zinc-50/80">
                        <td className="px-4 py-4 font-bold text-zinc-900">{item.nim}</td>
                        <td className="px-4 py-4">
                          <div className="flex items-center gap-3">
                            <div className="flex h-9 w-9 items-center justify-center rounded-full bg-zinc-900 text-xs font-bold text-white">
                              {item.nama?.slice(0, 2).toUpperCase()}
                            </div>
                            <span className="font-semibold text-zinc-800">{item.nama}</span>
                          </div>
                        </td>
                        <td className="px-4 py-4">
                          <span className="rounded-full border border-zinc-200 bg-zinc-50 px-2.5 py-1 text-xs font-bold text-zinc-700">
                            {item.jurusan?.nama_jurusan ?? '-'}
                          </span>
                        </td>
                        <td className="px-4 py-4 text-zinc-500">{formatDate(item.created_at)}</td>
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

function RecentMobileItem({ item }) {
  return (
    <div className="rounded-xl border border-zinc-200 bg-zinc-50/80 p-3">
      <div className="flex items-center gap-3">
        <div className="flex h-10 w-10 items-center justify-center rounded-full bg-zinc-900 text-xs font-bold text-white">
          {item.nama?.slice(0, 2).toUpperCase()}
        </div>
        <div className="min-w-0">
          <p className="truncate font-bold text-zinc-900">{item.nama}</p>
          <p className="text-xs font-semibold text-zinc-500">{item.nim}</p>
        </div>
      </div>
      <div className="mt-3 flex items-center justify-between gap-2 text-xs">
        <span className="rounded-full border border-zinc-200 bg-white px-2.5 py-1 font-bold text-zinc-700">
          {item.jurusan?.nama_jurusan ?? '-'}
        </span>
        <span className="font-semibold text-zinc-500">{formatDate(item.created_at)}</span>
      </div>
    </div>
  )
}

function MiniSignal({ label, value }) {
  return (
    <div className="min-w-0 rounded-xl border border-white/10 bg-white/10 px-2 py-2.5 sm:rounded-lg sm:px-3 sm:py-2">
      <p className="text-xl font-extrabold sm:text-xl">{compactNumber(value)}</p>
      <p className="mt-1 truncate text-[10px] font-semibold text-zinc-300 sm:text-[11px]">{label}</p>
    </div>
  )
}
