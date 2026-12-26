import { lazy, Suspense } from "react"
import { HashRouter, Navigate, Routes, Route, useLocation, useParams } from "react-router-dom"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { Layout } from "@/components/layout"
import { AuthGuard } from "@/components/auth-guard"
import { OnboardingGate } from "@/components/onboarding-gate"
import { ChatShell } from "@/components/chat/chat-shell"
import { Toaster } from "@/components/toaster"
import { DEFAULT_SETTINGS_SECTION, legacyRedirect, settingsPath, type SettingsSection } from "@/lib/routes"

const Login = lazy(() => import("@/pages/login").then(m => ({ default: m.Login })))
const Setup = lazy(() => import("@/pages/setup").then(m => ({ default: m.Setup })))
const Welcome = lazy(() => import("@/pages/welcome").then(m => ({ default: m.Welcome })))
const ChatIndex = lazy(() => import("@/pages/chat").then(m => ({ default: m.ChatIndex })))
const Chat = lazy(() => import("@/pages/chat").then(m => ({ default: m.Chat })))
const SettingsPage = lazy(() =>
  import("@/components/settings/settings-page").then(m => ({ default: m.SettingsPage })),
)
const NotFound = lazy(() => import("@/pages/not-found").then(m => ({ default: m.NotFound })))

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: 1,
    },
  },
})

function SettingsRedirect({ section }: { section: SettingsSection }) {
  const { id } = useParams()
  return <Navigate to={settingsPath({ section, plugin: id })} replace />
}

function LegacyRedirect() {
  const { pathname, search } = useLocation()
  return <Navigate to={legacyRedirect(pathname, search) ?? "/chat"} replace />
}

export function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <Toaster />
      <HashRouter>
        <Suspense fallback={null}>
          <Routes>
            <Route path="/login" element={<Login />} />
            <Route path="/setup" element={<Setup />} />
            <Route path="/welcome" element={<AuthGuard><Welcome /></AuthGuard>} />
            <Route element={<AuthGuard><OnboardingGate><Layout /></OnboardingGate></AuthGuard>}>
              <Route path="/" element={<Navigate to="/chat" replace />} />
              <Route element={<ChatShell />}>
                <Route path="/chat" element={<ChatIndex />} />
                <Route path="/chat/:conversation" element={<Chat />} />
              </Route>
              <Route path="/settings/:section" element={<SettingsPage />} />
              <Route path="/settings/plugins/:plugin" element={<SettingsPage />} />
              <Route path="/settings/*" element={<SettingsRedirect section={DEFAULT_SETTINGS_SECTION} />} />
              <Route path="/workers" element={<LegacyRedirect />} />
              <Route path="/workers/create" element={<LegacyRedirect />} />
              <Route path="/workers/:id" element={<LegacyRedirect />} />
              <Route path="/departments" element={<LegacyRedirect />} />
              <Route path="/env" element={<SettingsRedirect section={DEFAULT_SETTINGS_SECTION} />} />
                            <Route path="/settings" element={<SettingsRedirect section={DEFAULT_SETTINGS_SECTION} />} />
              <Route path="/plugins" element={<SettingsRedirect section="plugins" />} />
              <Route path="/plugins/:id" element={<SettingsRedirect section="plugins" />} />
            </Route>
            <Route path="*" element={<NotFound />} />
          </Routes>
        </Suspense>
      </HashRouter>
    </QueryClientProvider>
  )
}
