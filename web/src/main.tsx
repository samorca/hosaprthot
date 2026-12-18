import {
  StrictMode,
} from "react";

import {
  createRoot,
} from "react-dom/client";

import App from "@/App";

import "@/styles/global.css";
import "@/styles/refinement.css";

/**
 * Browser bootstrap for Gold Crown International Hotel.
 *
 * Keep this file infrastructure-only. Application routing, authentication,
 * feature state, and business behavior belong in their respective modules.
 */

const rootElement =
  document.getElementById(
    "root",
  );

if (!rootElement) {
  throw new Error(
    "Gold Crown Intl could not start because the root element was not found.",
  );
}

createRoot(
  rootElement,
).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
