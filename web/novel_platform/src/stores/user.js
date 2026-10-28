// src/stores/user.js
import { ref, computed } from 'vue'
import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', () => {
    // 1. 定义状态：尝试从本地存储读取 Token
    const token = ref(localStorage.getItem('token') || '')
    const userInfo = ref(JSON.parse(localStorage.getItem('userInfo') || '{}'))

    // 2. 计算属性：判断是否已登录
    const isLoggedIn = computed(() => !!token.value)

    // 3. 动作：登录/注册成功
    function login(newToken, user) {
        token.value = newToken
        userInfo.value = user
        // 持久化保存到浏览器
        localStorage.setItem('token', newToken)
        localStorage.setItem('userInfo', JSON.stringify(user))
    }

    // 4. 动作：退出登录
    function logout() {
        token.value = ''
        userInfo.value = {}
        // 清除本地存储
        localStorage.removeItem('token')
        localStorage.removeItem('userInfo')
    }

    const showLoginModal = ref(false)
    const loginModalInitialTab = ref('login') // 'login' or 'register'

    function openLoginModal(initialTab = 'login') {
        showLoginModal.value = true
        loginModalInitialTab.value = initialTab
    }

    function closeLoginModal() {
        showLoginModal.value = false
    }

    return { token, userInfo, isLoggedIn, login, logout, showLoginModal, loginModalInitialTab, openLoginModal, closeLoginModal }
})