import { StrictMode } from "react";
import { App } from "@nagare-app/ui";
import { createRoot } from "react-dom/client";
import "./styles.css";

createRoot(document.getElementById("root") as HTMLElement).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
