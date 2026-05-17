import { NavLink, Outlet, useLocation } from 'react-router-dom'
import {
  BookOpen,
  Bot,
  DatabaseZap,
  GraduationCap,
  LayoutDashboard,
  Menu,
  X,
} from 'lucide-react'
import { useEffect, useState } from 'react'

const navSections = [
  {
    items: [
      { to: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
      { to: '/ai-agent', label: 'AI Agent', icon: Bot, badge: 'AI' },
    ],
  },
  {
    items: [
      { to: '/jurusan', label: 'Jurusan', icon: BookOpen },
      { to: '/mahasiswa', label: 'Mahasiswa', icon: GraduationCap },
    ],
  },
]

const titles = {
  '/dashboard': 'Dashboard',
  '/ai-agent': 'AI Agent',
  '/jurusan': 'Data Jurusan',
  '/jurusan/create': 'Tambah Jurusan',
  '/mahasiswa': 'Data Mahasiswa',
  '/mahasiswa/create': 'Tambah Mahasiswa',
}

export function AppShell() {
  const location = useLocation()
  const [sidebarHovered, setSidebarHovered] = useState(false)
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const [theme, setTheme] = useState(() => {
    return localStorage.getItem('theme') ?? 'light'
  })
  const title =
    titles[location.pathname] ??
    (location.pathname.includes('/edit') ? 'Edit Data' : 'Sistem Mahasiswa')
  const isDark = theme === 'dark'
  const sidebarOpen = sidebarHovered

  useEffect(() => {
    localStorage.setItem('theme', theme)
  }, [theme])

  return (
    <div
      className={`shell-grid min-h-screen text-zinc-950 md:grid ${
        sidebarOpen ? '' : 'sidebar-collapsed'
      } ${isDark ? 'dark' : ''}`}
    >
      <aside
        className="app-sidebar border-b border-zinc-200/90 bg-white/88 text-zinc-600 shadow-sm shadow-zinc-950/5 backdrop-blur-xl transition-colors duration-200 md:sticky md:top-0 md:h-screen md:min-h-screen md:self-start md:border-b-0 md:border-r md:border-zinc-200/80"
        onMouseEnter={() => setSidebarHovered(true)}
        onMouseLeave={() => setSidebarHovered(false)}
      >
        <div className="flex items-center justify-between gap-3 p-3 md:hidden">
          <div className="flex min-w-0 items-center gap-3">
            <button
              type="button"
              className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-zinc-200 bg-white/90 text-zinc-800 shadow-sm transition hover:bg-zinc-50"
              onClick={() => setMobileMenuOpen(true)}
              aria-label="Buka menu navigasi"
              title="Menu"
            >
              <Menu size={18} />
            </button>
            <BrandMark />
            <BrandText />
          </div>
          <div className="flex shrink-0 items-center gap-2">
            <button
              type="button"
              onClick={() => setTheme(isDark ? 'light' : 'dark')}
              aria-label={isDark ? 'Aktifkan light mode' : 'Aktifkan dark mode'}
              title={isDark ? 'Light mode' : 'Dark mode'}
            >
              <ThemeIconToggle isDark={isDark} />
            </button>
          </div>
        </div>

        <div className="hidden h-full flex-col p-2 md:flex">
          <div className="flex h-12 items-center gap-2 rounded-lg px-1">
            <BrandMark />

            <div className={`min-w-0 flex-1 ${sidebarOpen ? '' : 'md:hidden'}`}>
              <BrandText />
            </div>

            <button
              type="button"
              className={`shrink-0 ${sidebarOpen ? '' : 'md:hidden'}`}
              onClick={() => setTheme(isDark ? 'light' : 'dark')}
              aria-label={isDark ? 'Aktifkan light mode' : 'Aktifkan dark mode'}
              title={isDark ? 'Light mode' : 'Dark mode'}
            >
              <ThemeIconToggle isDark={isDark} />
            </button>
          </div>

          <nav className="mt-4 grid grid-cols-2 gap-2 md:mt-5 md:flex md:flex-col md:gap-1">
            {navSections.map((section, sectionIndex) => (
              <div
                key={sectionIndex}
                className={`${sectionIndex > 0 ? 'md:border-t md:border-zinc-200 md:pt-2' : ''} ${
                  sectionIndex > 0 ? 'md:mt-2' : ''
                } contents md:block`}
              >
                {section.items.map((item) => (
                  <SidebarLink key={item.to} item={item} sidebarOpen={sidebarOpen} />
                ))}
              </div>
            ))}
          </nav>

          <div className="mt-auto hidden md:block">
            {sidebarOpen ? (
              <div className="space-y-2">
                <div className="rounded-lg border border-zinc-200 bg-zinc-50/80 p-2">
                  <div className="flex items-center gap-2 px-1 text-xs font-extrabold text-zinc-900">
                    <DatabaseZap size={15} className="text-emerald-600" />
                    API Status
                  </div>
                  <div className="mt-2 flex items-center justify-between rounded-md bg-white px-2.5 py-2 text-xs font-bold shadow-sm">
                    <span>PostgreSQL</span>
                    <span className="inline-flex items-center gap-1.5 text-emerald-600">
                      <span className="h-2 w-2 rounded-full bg-emerald-400" />
                      Online
                    </span>
                  </div>
                </div>
              </div>
            ) : (
              <div className="flex flex-col items-center gap-2 rounded-lg border border-zinc-200 bg-zinc-50/80 py-2">
                <DatabaseZap size={17} className="text-emerald-600" />
                <span className="h-2 w-2 rounded-full bg-emerald-400" title="PostgreSQL online" />
              </div>
            )}
          </div>
        </div>
      </aside>

      {mobileMenuOpen ? (
        <div className="fixed inset-0 z-[80] md:hidden">
          <button
            type="button"
            className="absolute inset-0 bg-zinc-950/55 backdrop-blur-[2px]"
            onClick={() => setMobileMenuOpen(false)}
            aria-label="Tutup menu navigasi"
          />
          <div className="app-sidebar mobile-drawer absolute left-0 top-0 flex h-dvh w-[min(320px,86vw)] flex-col overflow-y-auto border-r border-zinc-200 bg-white p-3 shadow-2xl shadow-zinc-950/25">
            <div className="flex items-center justify-between gap-3">
              <div className="flex min-w-0 items-center gap-3">
                <BrandMark />
                <BrandText />
              </div>
              <button
                type="button"
                className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full border border-zinc-200 bg-white/90 text-zinc-800 shadow-sm transition hover:bg-zinc-50"
                onClick={() => setMobileMenuOpen(false)}
                aria-label="Tutup menu navigasi"
              >
                <X size={18} />
              </button>
            </div>

            <nav className="mt-5 flex flex-col gap-1">
              {navSections.map((section, sectionIndex) => (
                <div
                  key={sectionIndex}
                  className={`${sectionIndex > 0 ? 'mt-2 border-t border-zinc-200 pt-2' : ''}`}
                >
                  {section.items.map((item) => (
                    <SidebarLink
                      key={item.to}
                      item={item}
                      sidebarOpen
                      onNavigate={() => setMobileMenuOpen(false)}
                    />
                  ))}
                </div>
              ))}
            </nav>

            <div className="mt-auto h-3" />
          </div>
        </div>
      ) : null}

      <main className="app-surface min-w-0">
        <header className="sticky top-0 z-10 border-b border-zinc-200/80 bg-white/82 px-4 py-4 backdrop-blur-xl sm:px-5">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <div className="flex items-center gap-2">
                <h1 className="text-2xl font-extrabold text-zinc-950">{title}</h1>
              </div>
              <p className="mt-1 text-sm font-medium text-zinc-500">
                Kelola data akademik, relasi jurusan, dan profil mahasiswa.
              </p>
            </div>
          </div>
        </header>

        <div className="mx-auto max-w-7xl px-4 py-5 sm:px-5 sm:py-7">
          <Outlet />
        </div>
      </main>
    </div>
  )
}

function BrandMark() {
  return (
    <div className="brand-mark relative flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-zinc-300 bg-white shadow-sm shadow-zinc-950/10">
      <img
        src="/campus-logo.png"
        alt="Campus logo"
        className="h-8 w-8 object-contain"
        draggable="false"
      />
    </div>
  )
}

function BrandText() {
  return (
    <div className="min-w-0">
      <p className="truncate text-sm font-extrabold leading-5 text-zinc-950">Sistem Mahasiswa</p>
      <p className="truncate text-xs font-semibold text-zinc-500">Academic Operations</p>
    </div>
  )
}

function SidebarLink({ item, sidebarOpen, onNavigate }) {
  const Icon = item.icon

  return (
    <NavLink
      to={item.to}
      onClick={onNavigate}
      className={({ isActive }) =>
        [
          'group flex h-9 min-w-0 items-center overflow-hidden rounded-lg px-2 text-sm font-bold transition md:w-full',
          sidebarOpen ? 'justify-start gap-2.5' : 'justify-start gap-2.5 md:justify-center md:px-0',
          isActive
            ? 'bg-zinc-100 text-zinc-950 shadow-sm ring-1 ring-zinc-200/80'
            : 'text-zinc-500 hover:bg-zinc-100/80 hover:text-zinc-950',
        ].join(' ')
      }
    >
      <Icon size={17} strokeWidth={2.2} className="shrink-0" />
      <span className={`min-w-0 truncate ${sidebarOpen ? '' : 'md:hidden'}`}>{item.label}</span>
      {item.badge && sidebarOpen ? (
        <span className="ml-auto rounded-full border border-zinc-200 bg-white px-1.5 py-0.5 text-[10px] font-extrabold text-zinc-700">
          {item.badge}
        </span>
      ) : null}
    </NavLink>
  )
}

function ThemeIconToggle({ isDark }) {
  return (
    <span
      className={[
        'relative flex h-9 w-9 items-center justify-center rounded-full border shadow-sm transition-all duration-300 active:scale-95',
        isDark
          ? 'border-zinc-700 bg-zinc-950 text-white shadow-zinc-950/20'
          : 'border-zinc-200 bg-white text-zinc-950 shadow-zinc-950/10',
      ].join(' ')}
    >
      <svg
        xmlns="http://www.w3.org/2000/svg"
        aria-hidden="true"
        fill="currentColor"
        strokeLinecap="round"
        viewBox="0 0 32 32"
        className="h-5 w-5 overflow-visible"
      >
        <clipPath id="theme-toggle-sidebar">
          <path
            className="transition-transform duration-300 ease-out"
            style={{
              transform: isDark ? 'translate(-12px, 10px)' : 'translate(0, 0)',
            }}
            d="M0-5h30a1 1 0 0 0 9 13v24H0Z"
          />
        </clipPath>
        <g clipPath="url(#theme-toggle-sidebar)">
          <circle
            className="transition-all duration-300 ease-out"
            cx="16"
            cy="16"
            r={isDark ? 10 : 8}
          />
          <g
            className="origin-center transition-all duration-300 ease-out"
            style={{
              opacity: isDark ? 0 : 1,
              transform: isDark ? 'rotate(-100deg) scale(0.5)' : 'rotate(0deg) scale(1)',
              transformOrigin: '16px 16px',
            }}
            stroke="currentColor"
            strokeWidth="1.5"
          >
            <path d="M16 5.5v-4" />
            <path d="M16 30.5v-4" />
            <path d="M1.5 16h4" />
            <path d="M26.5 16h4" />
            <path d="m23.4 8.6 2.8-2.8" />
            <path d="m5.7 26.3 2.9-2.9" />
            <path d="m5.8 5.8 2.8 2.8" />
            <path d="m23.4 23.4 2.9 2.9" />
          </g>
        </g>
      </svg>
    </span>
  )
}
