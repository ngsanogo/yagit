import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';

import '@fontsource-variable/inter';
import '@fontsource-variable/jetbrains-mono';
// The real italic, for comments in a diff, rather than the browser's slant.
// A face is only fetched when text in it is drawn.
import '@fontsource-variable/jetbrains-mono/wght-italic.css';

import './design/index.css';
import { App } from './App';

const rootElement = document.getElementById('root');
if (rootElement === null) {
  throw new Error('#root element not found: index.html was not served correctly');
}

window.addEventListener('unhandledrejection', (event) => {
  console.error('Unhandled promise rejection in yagit', event.reason);
});

createRoot(rootElement).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
