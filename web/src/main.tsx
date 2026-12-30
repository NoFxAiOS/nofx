import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App.tsx'
import { Toaster } from 'sonner'
import './index.css'
import './styles/brand.css'
import { BrowserRouter } from 'react-router-dom'
import { ThemeProvider, useTheme } from './contexts/ThemeContext'

function ThemedToaster() {
  const { theme } = useTheme()
  return (
    <Toaster
      theme={theme}
      closeButton
      position="top-center"
      duration={2200}
      toastOptions={{
        className: 'nofx-toast',
      }}
    />
  )
}

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <ThemeProvider>
      <BrowserRouter>
        <ThemedToaster />
        <App />
      </BrowserRouter>
    </ThemeProvider>
  </React.StrictMode>
)
