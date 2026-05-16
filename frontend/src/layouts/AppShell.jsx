import { NavLink, Outlet, useLocation } from 'react-router-dom'
import {
  BookOpen,
  ChevronLeft,
  ChevronRight,
  DatabaseZap,
  GraduationCap,
  LayoutDashboard,
  Moon,
  Search,
  Sparkles,
  Sun,
} from 'lucide-react'
import { useEffect, useState } from 'react'

const navItems = [
  { to: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/jurusan', label: 'Jurusan', icon: BookOpen },
  { to: '/mahasiswa', label: 'Mahasiswa', icon: GraduationCap },
]

const titles = {
  '/dashboard': 'Dashboard',
  '/jurusan': 'Data Jurusan',
  '/jurusan/create': 'Tambah Jurusan',
  '/mahasiswa': 'Data Mahasiswa',
  '/mahasiswa/create': 'Tambah Mahasiswa',
}

export function AppShell() {
  const location = useLocation()
  const [sidebarCollapsed, setSidebarCollapsed] = useState(() => {
    return localStorage.getItem('sidebar-collapsed') === 'true'
  })
  const [theme, setTheme] = useState(() => {
    return localStorage.getItem('theme') ?? 'light'
  })
  const title =
    titles[location.pathname] ??
    (location.pathname.includes('/edit') ? 'Edit Data' : 'Sistem Mahasiswa')
  const isDark = theme === 'dark'

  useEffect(() => {
    localStorage.setItem('sidebar-collapsed', String(sidebarCollapsed))
  }, [sidebarCollapsed])

  useEffect(() => {
    localStorage.setItem('theme', theme)
  }, [theme])

  return (
    <div className={`shell-grid min-h-screen text-slate-900 md:grid ${sidebarCollapsed ? 'sidebar-collapsed' : ''} ${isDark ? 'dark' : ''}`}>
      <aside className="border-b border-slate-900/10 bg-[#08111f] text-white md:min-h-screen md:border-b-0 md:border-r md:border-slate-900/10">
        <div className="flex h-full flex-col px-5 py-5">
          <div className={`relative flex items-center gap-3 ${sidebarCollapsed ? 'md:justify-center' : ''}`}>
            <div className="relative flex h-12 w-12 items-center justify-center rounded-xl bg-emerald-500 text-white shadow-lg shadow-emerald-950/30">
              <GraduationCap size={24} strokeWidth={2.3} />
              <span className="absolute -right-1 -top-1 h-3 w-3 rounded-full border-2 border-[#08111f] bg-amber-300" />
            </div>
            <div className={`min-w-0 pr-16 ${sidebarCollapsed ? 'md:hidden' : ''}`}>
              <div className="flex items-center gap-2">
                <p className="truncate whitespace-nowrap text-sm font-bold leading-5">Sistem Mahasiswa</p>
                <div className="absolute right-0 top-0 flex items-center gap-1">
                  <button
                    type="button"
                    className="hidden h-8 w-8 items-center justify-center rounded-full border border-white/10 bg-white/[0.08] text-slate-200 transition hover:bg-white/[0.13] hover:text-white md:inline-flex"
                    onClick={() => setSidebarCollapsed((current) => !current)}
                    aria-label={sidebarCollapsed ? 'Buka sidebar' : 'Tutup sidebar'}
                    title={sidebarCollapsed ? 'Buka sidebar' : 'Tutup sidebar'}
                  >
                    {sidebarCollapsed ? <ChevronRight size={16} /> : <ChevronLeft size={16} />}
                  </button>
                  <ThemeToggle isDark={isDark} onToggle={() => setTheme(isDark ? 'light' : 'dark')} />
                </div>
              </div>
              <p className="text-xs font-medium text-slate-400">Academic Operations</p>
            </div>
          </div>

          <div className={`mt-4 hidden items-center justify-center ${sidebarCollapsed ? 'md:flex' : ''}`}>
            <button
              type="button"
              className="h-8 w-8 rounded-full border border-white/10 bg-white/[0.08] text-slate-200 transition hover:bg-white/[0.13] hover:text-white"
              onClick={() => setSidebarCollapsed(false)}
              aria-label="Buka sidebar"
              title="Buka sidebar"
            >
              <ChevronRight className="mx-auto" size={16} />
            </button>
          </div>

          <div className={`mt-4 md:hidden`}>
            <ThemeToggle isDark={isDark} onToggle={() => setTheme(isDark ? 'light' : 'dark')} label />
          </div>

          <nav className="mt-9 grid grid-cols-3 gap-2 md:flex md:flex-col">
            {navItems.map((item) => {
              const Icon = item.icon
              return (
                <NavLink
                  key={item.to}
                  to={item.to}
                  className={({ isActive }) =>
                    [
                      'group flex min-w-0 items-center justify-center gap-2 rounded-xl px-2.5 py-3 text-sm font-semibold transition md:justify-start md:gap-3 md:px-3.5',
                      sidebarCollapsed ? 'md:justify-center md:px-2.5' : '',
                      isActive
                        ? 'bg-emerald-500 text-white shadow-lg shadow-emerald-950/25'
                        : 'text-slate-300 hover:bg-white/8 hover:text-white',
                    ].join(' ')
                  }
                >
                  <Icon size={18} strokeWidth={2.2} />
                  <span className={sidebarCollapsed ? 'md:hidden' : ''}>{item.label}</span>
                </NavLink>
              )
            })}
          </nav>

          <div className={`mt-auto hidden rounded-xl border border-white/10 bg-white/[0.06] p-4 text-xs text-slate-300 shadow-2xl shadow-black/20 md:block ${sidebarCollapsed ? 'md:px-2 md:py-3' : ''}`}>
            <div className="flex items-center gap-2">
              <DatabaseZap size={16} className="text-emerald-300" />
              <p className={`font-bold text-white ${sidebarCollapsed ? 'md:hidden' : ''}`}>API Status</p>
            </div>
            <div className={`mt-3 flex items-center justify-between rounded-lg bg-slate-950/50 px-3 py-2 ${sidebarCollapsed ? 'md:justify-center md:px-2' : ''}`}>
              <span className={`font-medium text-slate-300 ${sidebarCollapsed ? 'md:hidden' : ''}`}>PostgreSQL</span>
              <span className={`inline-flex items-center gap-1.5 font-bold text-emerald-300 ${sidebarCollapsed ? 'md:hidden' : ''}`}>
                <span className="h-2 w-2 rounded-full bg-emerald-300" />
                Online
              </span>
            </div>
          </div>
        </div>
      </aside>

      <main className="app-surface min-w-0">
        <header className="sticky top-0 z-10 border-b border-slate-200/80 bg-white/85 px-5 py-4 backdrop-blur-xl">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <div className="flex items-center gap-2">
                <h1 className="text-2xl font-extrabold text-slate-950">{title}</h1>
                <Sparkles size={18} className="hidden text-amber-500 sm:block" />
              </div>
              <p className="mt-1 text-sm font-medium text-slate-500">
                Kelola data akademik, relasi jurusan, dan profil mahasiswa.
              </p>
            </div>
            <div className="flex h-11 w-full items-center gap-2 rounded-xl border border-slate-200 bg-white px-3.5 text-sm font-medium text-slate-500 shadow-sm shadow-slate-950/5 sm:w-80">
              <Search size={17} className="text-slate-400" />
              <span>Search cepat tersedia di halaman data</span>
            </div>
          </div>
        </header>

        <div className="mx-auto max-w-7xl px-5 py-7">
          <Outlet />
        </div>
      </main>
    </div>
  )
}

function ThemeToggle({ isDark, onToggle, label = false }) {
  return (
    <button
      type="button"
      onClick={onToggle}
      className={[
        'inline-flex items-center justify-center rounded-full border border-white/10 bg-white/[0.08] text-xs font-bold text-slate-200 transition hover:bg-white/[0.13]',
        label ? 'h-8 gap-2 px-1.5' : 'h-10 w-7 px-0',
      ].join(' ')}
      aria-label={isDark ? 'Aktifkan light mode' : 'Aktifkan dark mode'}
      title={isDark ? 'Light mode' : 'Dark mode'}
    >
      {label ? <span className="pl-2">{isDark ? 'Dark' : 'Light'}</span> : null}
      <span
        className={[
          'relative flex rounded-full bg-slate-950/70 p-0.5',
          label ? 'h-5 w-10 items-center' : 'h-8 w-5 flex-col',
        ].join(' ')}
      >
        <span
          className={[
            'flex h-4 w-4 items-center justify-center rounded-full bg-white text-slate-900 shadow-sm transition-transform duration-300',
            label ? (isDark ? 'translate-x-5' : 'translate-x-0') : isDark ? 'translate-y-3' : 'translate-y-0',
          ].join(' ')}
        >
          {isDark ? <Moon size={11} /> : <Sun size={11} />}
        </span>
      </span>
    </button>
  )
}
