import { Link } from 'react-router-dom'
import { Button } from '../components/Button'
import { Panel } from '../components/Panel'

export function NotFoundPage() {
  return (
    <Panel className="p-8 text-center">
      <h2 className="text-xl font-semibold text-slate-950">Halaman tidak ditemukan</h2>
      <p className="mt-2 text-sm text-slate-500">Route yang kamu buka tidak tersedia.</p>
      <Link className="mt-5 inline-block" to="/dashboard">
        <Button>Kembali ke Dashboard</Button>
      </Link>
    </Panel>
  )
}

