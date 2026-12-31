import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { BrowserRouter, Routes, Route } from 'react-router'
import { Auth } from './Auth/Auth.tsx'
import { Toaster } from './components/ui/sonner.tsx'
import { LoginPage } from './Login/LoginPage.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
        <Route element={<Auth />}>
          <Route index element={<LoginPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
    <Toaster position='top-right' richColors />
  </StrictMode>,
)
