import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";

export default defineConfig({
  appType: "mpa",
  build: {
    rollupOptions: {
      input: [
        fileURLToPath(new URL("./index.html", import.meta.url)),
        fileURLToPath(new URL("./meetings.html", import.meta.url)),
        fileURLToPath(new URL("./owner.html", import.meta.url)),
        fileURLToPath(new URL("./booking.html", import.meta.url)),
      ],
    },
  },
  server: {
    // Браузерные тесты из контейнера e2e открывают dev-сервер по сетевому псевдониму
    // сервиса web в compose.yaml — имя сервиса «web» Chromium принудительно переводит на HTTPS.
    // Vite блокирует остальные имена хостов, localhost уже разрешён по умолчанию.
    allowedHosts: ["frontend"],
    proxy: { "/api": process.env.API_ORIGIN ?? "http://127.0.0.1:8080" },
  },
});
