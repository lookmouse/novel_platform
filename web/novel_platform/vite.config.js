import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'

// https://vite.dev/config/
export default defineConfig({
  server: {
    proxy: {
      // 将 /api 开头的请求代理到后端服务
      '/api/bff_user': {
        target: 'http://localhost:8080', // 你的 BFF 服务地址
        changeOrigin: true, // 需要虚拟主机站点
        // 注意：这里不需要重写路径，因为 BFF 服务的路由本身就包含了 /api
        // 如果 BFF 服务的路由不包含 /api，你可能需要重写路径
        // rewrite: (path) => path.replace(/^\/api/, ''),
      },
    },
  },
  plugins: [
    vue(),
    vueDevTools(),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    },
  },
})
