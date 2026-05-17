import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Edit2, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { getErrorMessage } from '../api/client'
import { jurusanApi } from '../api/jurusan'
import { mahasiswaApi } from '../api/mahasiswa'
import { Button } from '../components/Button'
import { DataToolbar } from '../components/DataToolbar'
import { DropdownSelect } from '../components/DropdownSelect'
import { ExportMenu } from '../components/ExportMenu'
import { Panel } from '../components/Panel'
import { Pagination } from '../components/Pagination'
import { EmptyState, ErrorState, LoadingState } from '../components/StateViews'
import { exportRows } from '../utils/exportData'
import { formatDate } from '../utils/format'

const sortOptions = [
  { value: 'nama', label: 'Nama' },
  { value: 'nim', label: 'NIM' },
  { value: 'created_at', label: 'Tanggal Dibuat' },
]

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
  const [exporting, setExporting] = useState(false)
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

  async function handleExport(format) {
    setExporting(true)
    try {
      const response = await mahasiswaApi.list({ ...queryParams, page: 1, limit: 10000 })
      exportRows({
        format,
        rows: response.data ?? [],
        filename: 'data-mahasiswa',
        title: 'Data Mahasiswa',
        columns: [
          { header: 'ID', accessor: (item) => item.id },
          { header: 'NIM', accessor: (item) => item.nim },
          { header: 'Nama', accessor: (item) => item.nama },
          { header: 'Umur', accessor: (item) => item.umur },
          { header: 'Tanggal Lahir', accessor: (item) => formatDate(item.tanggal_lahir) },
          { header: 'Alamat', accessor: (item) => item.alamat },
          { header: 'Email', accessor: (item) => item.email },
          { header: 'Jurusan', accessor: (item) => item.jurusan?.nama_jurusan ?? '-' },
          { header: 'Fakultas', accessor: (item) => item.jurusan?.fakultas ?? '-' },
          { header: 'Jenjang', accessor: (item) => item.jurusan?.jenjang ?? '-' },
        ],
      })
    } catch (error) {
      window.alert(getErrorMessage(error))
    } finally {
      setExporting(false)
    }
  }

  const jurusanOptions = [
    { value: '', label: 'Semua Jurusan' },
    ...(jurusanQuery.data?.data ?? []).map((item) => ({
      value: String(item.id),
      label: item.nama_jurusan,
    })),
  ]

  return (
    <Panel>
      <DataToolbar
        search={params.search}
        onSearch={(search) => setParams((current) => ({ ...current, search, page: 1 }))}
        placeholder="Cari nama mahasiswa atau NIM..."
      >
        <DropdownSelect
          value={params.jurusan_id}
          options={jurusanOptions}
          onChange={(jurusan_id) => setParams((current) => ({ ...current, jurusan_id, page: 1 }))}
          ariaLabel="Filter jurusan"
        />
        <DropdownSelect
          value={params.sort}
          options={sortOptions}
          onChange={(sort) => setParams((current) => ({ ...current, sort }))}
          ariaLabel="Urutkan mahasiswa"
        />
        <ExportMenu onExport={handleExport} disabled={mahasiswaQuery.isLoading} loading={exporting} />
        <Link to="/mahasiswa/create" className="sm:w-auto">
          <Button className="w-full sm:w-auto">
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
        <>
          <div className="space-y-3 p-3 sm:hidden">
            {mahasiswaQuery.data.data.map((item) => (
              <MahasiswaMobileCard
                key={item.id}
                item={item}
                onRemove={remove}
                isDeleting={deleteMutation.isPending}
              />
            ))}
          </div>
          <div className="hidden overflow-x-auto sm:block">
            <table className="w-full text-left text-sm">
              <thead className="bg-zinc-50/90 text-xs uppercase text-zinc-500">
                <tr>
                  <th className="px-4 py-3">NIM</th>
                  <th className="px-4 py-3">Nama</th>
                  <th className="px-4 py-3">Umur</th>
                  <th className="px-4 py-3">Tgl Lahir</th>
                  <th className="px-4 py-3">Jurusan</th>
                  <th className="px-4 py-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-100">
                {mahasiswaQuery.data.data.map((item) => (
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
                        {item.umur} tahun
                      </span>
                    </td>
                    <td className="px-4 py-4 font-medium text-zinc-600">{formatDate(item.tanggal_lahir)}</td>
                    <td className="px-4 py-4">
                      <div>
                        <p className="font-bold text-zinc-800">{item.jurusan?.nama_jurusan ?? '-'}</p>
                        <p className="text-xs font-medium text-zinc-500">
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
                            <Edit2 size={17} strokeWidth={2.4} />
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
        pagination={mahasiswaQuery.data?.pagination}
        onPageChange={(page) => setParams((current) => ({ ...current, page }))}
      />
    </Panel>
  )
}

function MahasiswaMobileCard({ item, onRemove, isDeleting }) {
  return (
    <article className="rounded-2xl border border-zinc-200 bg-white/90 p-4 shadow-sm shadow-zinc-950/5">
      <div className="flex items-start gap-3">
        <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-zinc-950 text-xs font-extrabold text-white">
          {item.nama?.slice(0, 2).toUpperCase()}
        </div>
        <div className="min-w-0 flex-1">
          <p className="truncate text-base font-extrabold text-zinc-950">{item.nama}</p>
          <p className="mt-1 text-xs font-bold text-zinc-500">{item.nim}</p>
        </div>
        <span className="shrink-0 rounded-full border border-zinc-200 bg-zinc-50 px-2.5 py-1 text-xs font-bold text-zinc-700">
          {item.umur} th
        </span>
      </div>
      <div className="mt-3 grid gap-2 rounded-xl border border-zinc-200 bg-zinc-50/80 p-3 text-sm">
        <div>
          <p className="text-[11px] font-bold uppercase text-zinc-400">Jurusan</p>
          <p className="mt-1 font-bold text-zinc-800">{item.jurusan?.nama_jurusan ?? '-'}</p>
          <p className="text-xs font-medium text-zinc-500">
            {item.jurusan?.fakultas ?? '-'} / {item.jurusan?.jenjang ?? '-'}
          </p>
        </div>
        <div className="border-t border-zinc-200 pt-2">
          <p className="text-[11px] font-bold uppercase text-zinc-400">Tanggal Lahir</p>
          <p className="mt-1 font-semibold text-zinc-700">{formatDate(item.tanggal_lahir)}</p>
        </div>
      </div>
      <div className="mt-3 grid grid-cols-2 gap-2">
        <Link to={`/mahasiswa/edit/${item.id}`}>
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
