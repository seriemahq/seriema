import { useEffect, useState } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { api, type User } from './api'
import { Layout } from './components/Layout'
import i18n from './i18n'
import { Ack } from './pages/Ack'
import { AlertDetail } from './pages/AlertDetail'
import { Alerts } from './pages/Alerts'
import { Login } from './pages/Login'
import { OnCall } from './pages/OnCall'
import { Overview } from './pages/Overview'
import { People } from './pages/People'
import { Profile } from './pages/Profile'
import { ScheduleDetail } from './pages/ScheduleDetail'
import { Settings } from './pages/Settings'
import { Setup } from './pages/Setup'
import { TeamDetail } from './pages/TeamDetail'
import { Teams } from './pages/Teams'

type State = { kind: 'loading' } | { kind: 'setup' } | { kind: 'login' } | { kind: 'in'; user: User }

export function App() {
  const [state, setState] = useState<State>({ kind: 'loading' })

  function enter(user: User) {
    void i18n.changeLanguage(user.language)
    setState({ kind: 'in', user })
  }

  const linked = window.location.pathname.match(/^\/a\/([\w.-]+)$/)

  useEffect(() => {
    if (linked) return // the link works without signing in
    api<User>('GET', '/me').then(enter).catch(async () => {
      const s = await api<{ needsSetup: boolean }>('GET', '/status')
      setState({ kind: s.needsSetup ? 'setup' : 'login' })
    })
  }, [])

  if (linked) return <Ack token={linked[1]} />
  if (state.kind === 'loading') return null
  if (state.kind === 'setup') return <Setup onUser={enter} />
  if (state.kind === 'login') return <Login onUser={enter} />

  const logout = () => void api('POST', '/logout').then(() => setState({ kind: 'login' }))
  return (
    <BrowserRouter>
      <Layout me={state.user} onLogout={logout}>
        <Routes>
          {state.user.role === 'admin' && <Route path="/overview" element={<Overview />} />}
          <Route path="/on-call" element={<OnCall />} />
          <Route path="/alerts" element={<Alerts />} />
          <Route path="/alerts/:id" element={<AlertDetail />} />
          <Route path="/teams" element={<Teams me={state.user} />} />
          <Route path="/teams/:id/:tab?" element={<TeamDetail me={state.user} />} />
          <Route path="/schedules/:id/:tab?" element={<ScheduleDetail me={state.user} />} />
          <Route path="/people" element={<People me={state.user} />} />
          <Route path="/settings/:tab?" element={<Settings me={state.user} />} />
          <Route path="/profile" element={<Profile me={state.user} onUser={enter} />} />
          <Route path="*" element={<Navigate to="/on-call" replace />} />
        </Routes>
      </Layout>
    </BrowserRouter>
  )
}
