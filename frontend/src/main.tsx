import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import './styles/tokens.css';
import './styles/global.css';
import App from './App';
import { MiniMonitor } from './components/MiniMonitor';

const isMini = window.location.hash === '#/mini';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    {isMini ? <MiniMonitor /> : <App />}
  </StrictMode>
);
