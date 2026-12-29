import { anyvali } from "@anyvali/compiler/vite";
export default {
  root: "web",
  plugins: [anyvali()],
  server: {
    proxy: {
      "/address": { target: "http://127.0.0.1:18761", rewrite: () => "/" },
    },
  },
  build: { sourcemap: false },
};
