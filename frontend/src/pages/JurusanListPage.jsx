import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Edit2, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { jurusanApi } from '../api/jurusan'
import { Button } from '../components/Button'
import { DataToolbar } from '../components/DataToolbar'
import { selectClass } from '../components/Field'
import { Panel } from '../components/Panel'
import { Pagination } from '../components/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/StateViews'

export function JurusanListPage() {
  const queryClient = useQueryClient()
  const [params, setParams] = useState({ search: '', page: 1, limit: 10, sort: 'nama_jurusan', order: 'asc' })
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

  return (
    <Panel>
      <DataToolbar
        search={params.search}
        onSearch={(search) => setParams((current) => ({ ...current, search, page: 1 }))}
      >
        <select
          className={selectClass}
          value={params.sort}
          onChange={(event) => setParams((current) => ({ ...current, sort: event.target.value }))}
        >
          <option value="nama_jurusan">Nama</option>
          <option value="fakultas">Fakultas</option>
          <option value="jenjang">Jenjang</option>
          <option value="created_at">Tanggal Dibuat</option>
        </select>
        <Link to="/jurusan/create">
          <Button>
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
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-slate-50/90 text-xs uppercase text-slate-500">
              <tr>
                <th className="px-4 py-3">Nama Jurusan</th>
                <th className="px-4 py-3">Fakultas</th>
                <th className="px-4 py-3">Jenjang</th>
                <th className="px-4 py-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {query.data.data.map((item) => (
                <tr key={item.id} className="table-row-hover hover:bg-emerald-50/40">
                  <td className="px-4 py-4">
                    <div>
                      <p className="font-bold text-slate-900">{item.nama_jurusan}</p>
                      <p className="mt-1 text-xs font-semibold text-slate-400">ID Jurusan #{item.id}</p>
                    </div>
                  </td>
                  <td className="px-4 py-4 font-medium text-slate-700">{item.fakultas}</td>
                  <td className="px-4 py-4">
                    <span className="rounded-full bg-amber-50 px-2.5 py-1 text-xs font-bold text-amber-700">
                      {item.jenjang}
                    </span>
                  </td>
                  <td className="px-4 py-4">
                    <div className="flex justify-end gap-2">
                      <Link to={`/jurusan/edit/${item.id}`}>
                        <Button variant="soft" className="h-9 w-9 px-0" aria-label="Edit jurusan" title="Edit jurusan">
                          <Edit2 size={16} />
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
                        <Trash2 size={16} />
                      </Button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <Pagination
        pagination={query.data?.pagination}
        onPageChange={(page) => setParams((current) => ({ ...current, page }))}
      />
    </Panel>
  )
}
