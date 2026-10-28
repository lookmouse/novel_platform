<script setup>
import { ref, onMounted, watch } from 'vue'
import axios from 'axios'

import { useUserStore } from '../stores/user'
import {ElMessage} from "element-plus";

const emit = defineEmits(['success']) // 定义成功事件

const props = defineProps({
  initialState: {
    type: String,
    default: 'login'
  }
})


const userStore = useUserStore()
const isToggled = ref(false)

const loginEmail = ref('')
const loginPassword = ref('')
const registerName = ref('')
const registerEmail = ref('')
const registerPassword = ref('')
const registerType = ref('user')
const loginError = ref('')
const registerError = ref('')

onMounted(() => {
  isToggled.value = props.initialState === 'register'
})

watch(isToggled, () => {
  loginError.value = ''
  registerError.value = ''
})

// --- 3. ✅ 完善登录逻辑 ---
const handleLogin = async () => {
  loginError.value = ''
  try {
    const response = await axios.post('/api/bff_user/user_login', {
      email: loginEmail.value,
      password: loginPassword.value,
    })
    // 1. 先判断业务状态码
    if (response.data.code !== 0) {
      // 如果后端返回业务错误 (如密码错误)
      loginError.value = response.data.message || '登录失败，请检查账号和密码'
      return
    }
    console.log('登录成功:', response.data)

    // 假设后端返回结构: { access_token: "...", user_info: { ... } }
    const { access_token, user_info } = response.data.data

    // 4. 更新 Pinia 状态 (这一步会让 HomePage 自动感知到登录成功)
    userStore.login(access_token, user_info)
    ElMessage.success('欢迎回来！登录成功') // ✅ 登录成功提示
    // 5. 通知父组件关闭弹窗
    emit('success')
  } catch (err) {
    const errorMsg = err.response?.data?.error || err.message
    loginError.value = '登录失败: ' + errorMsg
  }
}


const handleRegister = async () => {
  registerError.value = ''
  try {
    const response = await axios.post('/api/bff_user/user_register', {
      user_name: registerName.value,
      email: registerEmail.value,
      password: registerPassword.value,
      type: registerType.value,
    })
    if (response.data.code !== 0) {
      // 如果后端返回业务错误 (如密码错误)
      registerError.value = response.data.message || '注册失败，请检查输入内容'
      return
    }
    console.log('注册成功:', response.data)

    const { access_token, user_info } = response.data.data

    // 注册成功后直接登录
    userStore.login(access_token, user_info)
    ElMessage.success('🎉 注册成功！已为您自动登录...')
    // 通知父组件
    emit('success')
  } catch (err) {
    const errorMsg = err.response?.data?.error || err.message
    registerError.value = '注册失败: ' + errorMsg
  }
}
</script>
<template>

  <div class="card-switch">
    <div class="toggle-wrapper">
      <span class="label-text login-label">登录</span>
      <label class="switch">
        <input type="checkbox" class="toggle" v-model="isToggled">
        <span class="slider"></span>
      </label>
      <span class="label-text signup-label">注册</span>
    </div>

    <div class="flip-card__inner">
      <div class="flip-card__front">
        <div class="title">登录</div>
        <form class="flip-card__form" @submit.prevent="handleLogin">
          <input v-model="loginEmail" class="flip-card__input" placeholder="邮箱" type="email">
          <input v-model="loginPassword" class="flip-card__input" placeholder="密码" type="password">
          <div v-if="loginError" class="form-error">{{ loginError }}</div>
          <button class="flip-card__btn" type="submit">出发咯!</button>
        </form>
      </div>
      <div class="flip-card__back">
        <div class="title">注册</div>
        <form class="flip-card__form" @submit.prevent="handleRegister">
          <input v-model="registerName" class="flip-card__input_back" placeholder="名称" type="text">
          <input v-model="registerEmail" class="flip-card__input_back" placeholder="邮箱" type="email">
          <input v-model="registerPassword" class="flip-card__input_back" placeholder="密码" type="password">
          <div class="flip-card__radio-group">
            <label class="flip-card__radio">
              <input v-model="registerType" type="radio" name="type" value="user">
              <span>用户</span>
            </label>
            <label class="flip-card__radio">
              <input v-model="registerType" type="radio" name="type" value="author">
              <span>作者</span>
            </label>
          </div>
          <div v-if="registerError" class="form-error">{{ registerError }}</div>
          <button class="flip-card__btn" type="submit">确认咯!</button>
        </form>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 根容器，添加内边距使其在模态框中不会紧贴边缘 */
.card-switch {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 30px; /* 调整开关和卡片之间的距离 */
  padding: 30px;
  /* 定义CSS变量 */
  --input-focus: #2d8cf0;
  --font-color: #323232;
  --font-color-sub: #666;
  --bg-color: #fff;
  --main-color: #323232;
}

/* 包裹标签和开关的Flex容器 */
.toggle-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 23px;
  font-weight: 600;
  color: var(--font-color);

}

.label-text {
  cursor: pointer;
  transform: scale(1.5);
}

.login-label {
  text-decoration: underline;
}

.signup-label {
  text-decoration: none;
}

/* 当开关被选中时，反转下划线效果 */
.toggle-wrapper:has(.toggle:checked) .login-label {
  text-decoration: none;
}
.toggle-wrapper:has(.toggle:checked) .signup-label {
  text-decoration: underline;
}

/* 开关本体 */
.switch {
  position: relative;
  width: 75px;
  height: 30px;

}

/* 隐藏原始的checkbox */
.toggle {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  box-sizing: border-box;
  border-radius: 8px;
  border: 3px solid var(--main-color);
  box-shadow: 4px 4px var(--main-color);
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  transition: 0.3s;
}

.slider:before {
  box-sizing: border-box;
  position: absolute;
  content: "";
  height: 30px;
  width: 30px;
  border: 3px solid var(--main-color);
  border-radius: 8px;
  left: -3px;
  bottom: 3px;
  background-color: var(--bg-color);
  box-shadow: 0 3px 0 var(--main-color);
  transition: 0.3s;
}

/* 开关选中时的样式变化 */
.toggle:checked + .slider {
  background-color: var(--input-focus);
}

.toggle:checked + .slider:before {
  transform: translateX(45px);
}

/* 翻转卡片逻辑 */
.card-switch:has(.toggle:checked) .flip-card__inner {
  transform: rotateY(180deg);
}

/* 翻转卡片容器 */
.flip-card__inner {
  width: 450px;
  height: 525px;
  position: relative;
  perspective: 1000px;
  transition: transform 0.8s;
  transform-style: preserve-3d;
}

/* 卡片样式 */
.flip-card__front {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  padding: 20px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center; /* 确保内容在卡片内居中 */
  -webkit-backface-visibility: hidden;
  backface-visibility: hidden;
  background: #fdfdfd;
  gap: 20px;
  border-radius: 5px;
  border: 2px solid var(--main-color);
  box-shadow: 4px 4px var(--main-color);
  box-sizing: border-box; /* 确保padding不会撑大盒子 */
}
.flip-card__back {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  padding: 10px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center; /* 确保内容在卡片内居中 */
  -webkit-backface-visibility: hidden;
  backface-visibility: hidden;
  background: #fdfdfd;
  gap: 30px !important;
  border-radius: 5px;
  border: 2px solid var(--main-color);
  box-shadow: 4px 4px var(--main-color);
  box-sizing: border-box; /* 确保padding不会撑大盒子 */
}

.flip-card__back {
  transform: rotateY(180deg);
}


.flip-card__form {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 30px ;
}
/* 注册表单样式 */
.flip-card__back form{
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}
.title {
  margin: 0;
  font-size: 38px;
  font-weight: 900;
  color: var(--main-color);
}

.flip-card__input {
  width: 375px;
  height: 60px;
  border-radius: 5px;
  border: 2px solid var(--main-color);
  background-color: var(--bg-color);
  box-shadow: 4px 4px var(--main-color);
  font-size: 23px;
  font-weight: 600;
  color: var(--font-color);
  padding: 8px 15px;
  outline: none;
}
.flip-card__input_back {
  width: 375px;
  height: 50px;
  border-radius: 5px;
  border: 2px solid var(--main-color);
  background-color: var(--bg-color);
  box-shadow: 4px 4px var(--main-color);
  font-size: 23px;
  font-weight: 600;
  color: var(--font-color);
  padding: 8px 15px;
  outline: none;
}
.flip-card__input::placeholder {
  color: var(--font-color-sub);
  opacity: 0.8;
}

.flip-card__input:focus {
  border: 2px solid var(--input-focus);
}

.flip-card__btn {
  margin-top: 20px;
  width: 180px;
  height: 60px;
  border-radius: 5px;
  border: 2px solid var(--main-color);
  background-color: var(--bg-color);
  box-shadow: 4px 4px var(--main-color);
  font-size: 26px;
  font-weight: 600;
  color: var(--font-color);
  cursor: pointer;
  transition: all 0.1s ease-in-out;
}

.flip-card__btn:active {
  box-shadow: 0 0 var(--main-color);
  transform: translate(3px, 3px);
}

.form-error {
  width: 375px;
  min-height: 48px;
  padding: 10px 14px;
  border-radius: 8px;
  border: 2px solid #c2410c;
  background: #fff1eb;
  box-shadow: 4px 4px var(--main-color);
  color: #9a3412;
  font-size: 15px;
  font-weight: 700;
  line-height: 1.45;
  box-sizing: border-box;
}

/*用户类型选择框*/
/* 1. 单选按钮组的容器，使其看起来像一个输入框 */
.flip-card__input_back,
.flip-card__radio-group {
  display: flex;
  justify-content: center; /* 水平居中 */
  align-items: center;
  gap: 30px; /* 两个选项间的距离 */
  width: 420px; /* 与其他输入框保持一致 */
  height: 62px; /* 与其他输入框保持一致 */

  /* 借用输入框的样式 */
  box-sizing: border-box; /* 确保 padding 和 border 不会撑大盒子 */
  border-radius: 5px;
  border: 2px solid var(--main-color);
  background-color: var(--bg-color);
  box-shadow: 4px 4px var(--main-color);
  font-size: 23px; /* 与输入框字体一致 */
  font-weight: 600;
  color: var(--font-color);
  padding: 8px 15px;
}

/* 2. 单个选项（按钮+文字）的样式 */
.flip-card__radio {
  display: flex;
  align-items: center;
  gap: 12px; /* 单选框和文字的距离 */
  cursor: pointer;
}

/* 3. 美化单选按钮 (隐藏原始按钮) */
.flip-card__radio input[type="radio"] {
  -webkit-appearance: none;
  appearance: none;
  background-color: #fff;
  margin: 0;
  font: inherit;
  color: currentColor;
  width: 1.15em; /* 尺寸随字体大小缩放 */
  height: 1.15em;
  border: 2px solid var(--main-color);
  border-radius: 50%;
  transform: translateY(-0.075em);

  display: grid;
  place-content: center;
  cursor: pointer;
}

/* 4. 绘制选中时的小圆点 */
.flip-card__radio input[type="radio"]::before {
  content: "";
  width: 0.65em;
  height: 0.65em;
  border-radius: 50%;
  transform: scale(0);
  transition: 120ms transform ease-in-out;
  box-shadow: inset 1em 1em var(--main-color);
}

/* 5. 选中时显示小圆点 */
.flip-card__radio input[type="radio"]:checked::before {
  transform: scale(1);
}
</style>
