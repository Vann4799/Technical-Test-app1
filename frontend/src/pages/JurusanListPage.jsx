import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Edit2, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { getErrorMessage } from '../api/client'
import { jurusanApi } from '../api/jurusan'
import { Button } from '../components/Button'
import { DataToolbar } from '../components/DataToolbar'
import { DropdownSelect } from '../components/DropdownSelect'
import { ExportMenu } from '../components/ExportMenu'
import { Panel } from '../components/Panel'
import { Pagination } from '../components/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/StateViews'
import { exportRows } from '../utils/exportData'

const sortOptions = [
  { value: 'nama_jurusan', label: 'Nama' },
  { value: 'fakultas', label: 'Fakultas' },
  { value: 'jenjang', label: 'Jenjang' },
  { value: 'created_at', label: 'Tanggal Dibuat' },
]

export function JurusanListPage() {
  const queryClient = useQueryClient()
  const [params, setParams] = useState({ search: '', page: 1, limit: 10, sort: 'nama_jurusan', order: 'asc' })
  const [exporting, setExporting] = useState(false)
  const query = useQuery({
    queryKey: ['jurusan', params],
    queryFn: () => jurusanApi.list(params),
  })
  const deleteMutation = useMutation({
    mutationFn: jurusanApi.remove,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['jurusan'] }),
  })

  function remove(id) {
    if (window.confirm('Hapus jurusan ini?')) deleteMutation.mutate(id)
  }

  async function handleExport(format) {
    setExporting(true)
    try {
      const response = await jurusanApi.list({ ...params, page: 1, limit: 10000 })
      exportRows({
        format,
        rows: response.data ?? [],
        filename: 'data-jurusan',
        title: 'Data Jurusan',
        columns: [
          { header: 'ID', accessor: (item) => item.id },
          { header: 'Nama Jurusan', accessor: (item) => item.nama_jurusan },
          { header: 'Fakultas', accessor: (item) => item.fakultas },
          { header: 'Jenjang', accessor: (item) => item.jenjang },
        ],
      })
    } catch (error) {
      window.alert(getErrorMessage(error))
    } finally {
      setExporting(false)
    }
  }

  return (
    <Panel>
      <DataToolbar
        search={params.search}
        onSearch={(search) => setParams((current) => ({ ...current, search, page: 1 }))}
        placeholder="Cari nama jurusan, fakultas, jenjang..."
      >
        <DropdownSelect
          value={params.sort}
          options={sortOptions}
          onChange={(sort) => setParams((current) => ({ ...current, sort }))}
          ariaLabel="Urutkan jurusan"
        />
        <ExportMenu onExport={handleExport} disabled={query.isLoading} loading={exporting} />
        <Link to="/jurusan/create" className="sm:w-auto">
          <Button className="w-full sm:w-auto">
            <Plus size={16} /> Tambah
          </Button>
        </Link>
      </DataToolbar>

      {query.isLoading ? (
        <LoadingState />
      ) : query.isError ? (
        <ErrorState error={query.error} />
      ) : query.data?.data?.length === 0 ? (
        <EmptyState label="Belum ada jurusan." />
      ) : (
        <>
          <div className="space-y-3 p-3 sm:hidden">
            {query.data.data.map((item) => (
              <JurusanMobileCard key={item.id} item={item} onRemove={remove} isDeleting={deleteMutation.isPending} />
            ))}
          </div>
          <div className="hidden overflow-x-auto sm:block">
            <table className="w-full text-left text-sm">
              <thead className="bg-zinc-50/90 text-xs uppercase text-zinc-500">
                <tr>
                  <th className="px-4 py-3">Nama Jurusan</th>
                  <th className="px-4 py-3">Fakultas</th>
                  <th className="px-4 py-3">Jenjang</th>
                  <th className="px-4 py-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-100">
                {query.data.data.map((item) => (
                  <tr key={item.id} className="table-row-hover hover:bg-zinc-50/80">
                    <td className="px-4 py-4">
                      <div>
                        <p className="font-bold text-zinc-900">{item.nama_jurusan}</p>
                        <p className="mt-1 text-xs font-semibold text-zinc-400">ID Jurusan #{item.id}</p>
                      </div>
                    </td>
                    <td className="px-4 py-4 font-medium text-zinc-700">{item.fakultas}</td>
                    <td className="px-4 py-4">
                      <span className="rounded-full border border-zinc-200 bg-zinc-50 px-2.5 py-1 text-xs font-bold text-zinc-700">
                        {item.jenjang}
                      </span>
                    </td>
                    <td className="px-4 py-4">
                      <div className="flex justify-end gap-2">
                        <Link to={`/jurusan/edit/${item.id}`}>
                          <Button variant="soft" className="h-9 w-9 px-0 text-zinc-900" aria-label="Edit jurusan" title="Edit jurusan">
                            <Edit2 size={17} strokeWidth={2.4} />
                          </Button>
                        </Link>
                        <Button
                          variant="danger"
                          className="h-9 w-9 px-0"
                          onClick={() => remove(item.id)}
                          disabled={deleteMutation.isPending}
                          aria-label="Hapus jurusan"
                          title="Hapus jurusan"
                        >
                          <Trash2 size={17} strokeWidth={2.4} />
                        </Button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
      <Pagination
        pagination={query.data?.pagination}
        onPageChange={(page) => setParams((current) => ({ ...current, page }))}
      />
    </Panel>
  )
}

function JurusanMobileCard({ item, onRemove, isDeleting }) {
  return (
    <article className="rounded-2xl border border-zinc-200 bg-white/90 p-4 shadow-sm shadow-zinc-950/5">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="truncate text-base font-extrabold text-zinc-950">{item.nama_jurusan}</p>
          <p className="mt-1 text-xs font-semibold text-zinc-400">ID Jurusan #{item.id}</p>
        </div>
        <span className="shrink-0 rounded-full border border-zinc-200 bg-zinc-50 px-2.5 py-1 text-xs font-bold text-zinc-700">
          {item.jenjang}
        </span>
      </div>
      <div className="mt-3 rounded-xl border border-zinc-200 bg-zinc-50/80 px-3 py-2">
        <p className="text-[11px] font-bold uppercase text-zinc-400">Fakultas</p>
        <p className="mt-1 text-sm font-semibold text-zinc-800">{item.fakultas}</p>
      </div>
      <div className="mt-3 grid grid-cols-2 gap-2">
        <Link to={`/jurusan/edit/${item.id}`}>
          <Button variant="soft" className="w-full">
            <Edit2 size={16} strokeWidth={2.4} /> Edit
          </Button>
        </Link>
        <Button variant="danger" className="w-full" onClick={() => onRemove(item.id)} disabled={isDeleting}>
          <Trash2 size={16} strokeWidth={2.4} /> Hapus
        </Button>
      </div>
    </article>
  )
}
