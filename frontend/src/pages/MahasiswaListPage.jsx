import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Edit2, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { jurusanApi } from '../api/jurusan'
import { mahasiswaApi } from '../api/mahasiswa'
import { Button } from '../components/Button'
import { DataToolbar } from '../components/DataToolbar'
import { selectClass } from '../components/Field'
import { Panel } from '../components/Panel'
import { Pagination } from '../components/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/StateViews'
import { formatDate } from '../utils/format'

export function MahasiswaListPage() {
  const queryClient = useQueryClient()
  const [params, setParams] = useState({
    search: '',
    jurusan_id: '',
    page: 1,
    limit: 10,
    sort: 'nama',
    order: 'asc',
  })
  const queryParams = { ...params, jurusan_id: params.jurusan_id || undefined }
  const mahasiswaQuery = useQuery({
    queryKey: ['mahasiswa', queryParams],
    queryFn: () => mahasiswaApi.list(queryParams),
  })
  const jurusanQuery = useQuery({
    queryKey: ['jurusan-options'],
    queryFn: () => jurusanApi.list({ page: 1, limit: 100, sort: 'nama_jurusan', order: 'asc' }),
  })
  const deleteMutation = useMutation({
    mutationFn: mahasiswaApi.remove,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['mahasiswa'] }),
  })

  function remove(id) {
    if (window.confirm('Hapus mahasiswa ini?')) deleteMutation.mutate(id)
  }

  return (
    <Panel>
      <DataToolbar
        search={params.search}
        onSearch={(search) => setParams((current) => ({ ...current, search, page: 1 }))}
      >
        <select
          className={selectClass}
          value={params.jurusan_id}
          onChange={(event) => setParams((current) => ({ ...current, jurusan_id: event.target.value, page: 1 }))}
        >
          <option value="">Semua Jurusan</option>
          {(jurusanQuery.data?.data ?? []).map((item) => (
            <option key={item.id} value={item.id}>
              {item.nama_jurusan}
            </option>
          ))}
        </select>
        <select
          className={selectClass}
          value={params.sort}
          onChange={(event) => setParams((current) => ({ ...current, sort: event.target.value }))}
        >
          <option value="nama">Nama</option>
          <option value="nim">NIM</option>
          <option value="created_at">Tanggal Dibuat</option>
        </select>
        <Link to="/mahasiswa/create">
          <Button>
            <Plus size={16} /> Tambah
          </Button>
        </Link>
      </DataToolbar>

      {mahasiswaQuery.isLoading ? (
        <LoadingState />
      ) : mahasiswaQuery.isError ? (
        <ErrorState error={mahasiswaQuery.error} />
      ) : mahasiswaQuery.data?.data?.length === 0 ? (
        <EmptyState label="Belum ada mahasiswa." />
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full text-left text-sm">
            <thead className="bg-slate-50/90 text-xs uppercase text-slate-500">
              <tr>
                <th className="px-4 py-3">NIM</th>
                <th className="px-4 py-3">Nama</th>
                <th className="px-4 py-3">Umur</th>
                <th className="px-4 py-3">Tgl Lahir</th>
                <th className="px-4 py-3">Jurusan</th>
                <th className="px-4 py-3 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {mahasiswaQuery.data.data.map((item) => (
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
                    <span className="rounded-full bg-sky-50 px-2.5 py-1 text-xs font-bold text-sky-700">
                      {item.umur} tahun
                    </span>
                  </td>
                  <td className="px-4 py-4 font-medium text-slate-600">{formatDate(item.tanggal_lahir)}</td>
                  <td className="px-4 py-4">
                    <div>
                      <p className="font-bold text-slate-800">{item.jurusan?.nama_jurusan ?? '-'}</p>
                      <p className="text-xs font-medium text-slate-500">
                        {item.jurusan?.fakultas ?? '-'} / {item.jurusan?.jenjang ?? '-'}
                      </p>
                    </div>
                  </td>
                  <td className="px-4 py-4">
                    <div className="flex justify-end gap-2">
                      <Link to={`/mahasiswa/edit/${item.id}`}>
                        <Button
                          variant="soft"
                          className="h-9 w-9 px-0"
                          aria-label="Edit mahasiswa"
                          title="Edit mahasiswa"
                        >
                          <Edit2 size={16} />
                        </Button>
                      </Link>
                      <Button
                        variant="danger"
                        className="h-9 w-9 px-0"
                        onClick={() => remove(item.id)}
                        disabled={deleteMutation.isPending}
                        aria-label="Hapus mahasiswa"
                        title="Hapus mahasiswa"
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
        pagination={mahasiswaQuery.data?.pagination}
        onPageChange={(page) => setParams((current) => ({ ...current, page }))}
      />
    </Panel>
  )
}
