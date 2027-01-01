import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { BrowserRouter, Routes, Route, Navigate } from 'react-router'
import { Auth } from './Auth/Auth.tsx'
import { Toaster } from './components/ui/sonner.tsx'
import { LoginPage } from './Login/LoginPage.tsx'
import { ProtectedRoute } from './Protected/Protected.tsx'
import { MainPage } from './Main/MainPage.tsx'
import { GamePage } from './Game/GamePage.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
      <Route element={<Auth />}>
        <Route path="login" element={<LoginPage />} />

        <Route element={<ProtectedRoute />}>
          <Route element={<MainPage />}>
            <Route index element={<div>Hello</div>} />
            <Route path="play" element={<GamePage />} />
          </Route>
        </Route>

        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
    </BrowserRouter>
    <Toaster position='top-right' richColors />
  </StrictMode>,
)
