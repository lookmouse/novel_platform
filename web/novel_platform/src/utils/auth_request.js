import axios from 'axios'
import { useUserStore } from '@/stores/user'
import { ElMessage } from 'element-plus'

// 1. 创建一个 axios 实例
const service = axios.create({
    baseURL: '', // 如果配置了代理，这里留空即可；否则写后端地址
    timeout: 5000 // 请求超时时间
})

// 2. 请求拦截器 (在发送请求前做的事)
service.interceptors.request.use(
    config => {
        // 每次请求前，去 Store 里拿 Token
        const userStore = useUserStore()
        if (userStore.token) {
            // 给请求头加上 Token
            config.headers['Authorization'] = userStore.token
        }
        return config
    },
    error => {
        return Promise.reject(error)
    }
)

// 3. 响应拦截器 (在收到响应后做的事 - 可选，建议加上)
service.interceptors.response.use(
    response => {
        // 这里可以做统一的错误处理，比如 token 过期自动登出
        return response
    },
    error => {
        ElMessage.error(error.message || '网络请求错误')
        return Promise.reject(error)
    }
)

// 导出这个加工过的 axios 实例
export default service