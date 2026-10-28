<script setup>
// 定义一个'close'事件，当用户点击蒙版或关闭按钮时，通知父组件关闭模态框
const emit = defineEmits(['close'])
const props = defineProps({
  variant: {
    type: String,
    default: 'card'
  }
})

const handleClose = () => {
  emit('close')
}
</script>

<template>
  <Teleport to="body">
    <div class="modal-overlay" @click.self="handleClose">
      <div :class="['modal-card', `modal-card-${props.variant}`]">
        <button :class="['close-button', `close-button-${props.variant}`]" @click="handleClose">×</button>

        <slot></slot>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  padding: 20px;
  box-sizing: border-box;
  background:
    radial-gradient(circle at top, rgba(255, 224, 214, 0.2), transparent 30%),
    rgba(16, 13, 12, 0.58);
  backdrop-filter: blur(10px);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 4000;
}

.modal-card {
  position: relative;
  max-width: 90vw;
  max-height: 90vh;
}

.modal-card-card {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.2);
  overflow: auto;
}

.modal-card-bare {
  overflow: visible;
}

.close-button {
  position: absolute;
  cursor: pointer;
  line-height: 1;
  z-index: 1;
}

.close-button-card {
  top: 10px;
  right: 15px;
  background: none;
  border: none;
  font-size: 1.5rem;
  color: #888;
}

.close-button-card:hover {
  color: #000;
}

.close-button-bare {
  top: 14px;
  right: 14px;
  width: 42px;
  height: 42px;
  display: grid;
  place-items: center;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.3);
  background: rgba(255, 255, 255, 0.16);
  backdrop-filter: blur(10px);
  font-size: 1.6rem;
  color: #fff;
  transition: transform 0.2s ease, background 0.2s ease, border-color 0.2s ease;
}

.close-button-bare:hover {
  transform: translateY(-1px);
  background: rgba(255, 255, 255, 0.22);
  border-color: rgba(255, 255, 255, 0.45);
}

@media (max-width: 640px) {
  .modal-overlay {
    padding: 12px;
    align-items: flex-end;
  }

  .modal-card {
    width: 100%;
  }

  .modal-card-bare {
    display: flex;
    justify-content: center;
    margin-bottom: 8px;
  }
}
</style>
