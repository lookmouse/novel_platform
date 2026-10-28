<script setup>
const emit = defineEmits(['cancel', 'confirm'])

defineProps({
  userName: {
    type: String,
    default: '书友'
  }
})
</script>

<template>
  <div class="logout-card">
    <div class="logout-glow logout-glow-left"></div>
    <div class="logout-glow logout-glow-right"></div>

    <div class="logout-badge">退</div>

    <div class="logout-copy">
      <p class="logout-kicker">SIGN OUT</p>
      <h2 class="logout-title">确认退出当前账号？</h2>
      <p class="logout-subtitle">
        {{ userName }}，退出后将返回首页，创作台与个人数据入口会暂时关闭。
      </p>
    </div>

    <div class="logout-points">
      <div class="point-item">
        <span class="point-dot"></span>
        <span>本地登录态会立即清除</span>
      </div>
      <div class="point-item">
        <span class="point-dot"></span>
        <span>重新登录后可继续之前的阅读与管理流程</span>
      </div>
    </div>

    <div class="logout-actions">
      <button type="button" class="ghost-btn" @click="$emit('cancel')">暂不退出</button>
      <button type="button" class="danger-btn" @click="$emit('confirm')">确认退出</button>
    </div>
  </div>
</template>

<style scoped>
.logout-card {
  position: relative;
  width: min(560px, calc(100vw - 40px));
  padding: 36px 34px 32px;
  overflow: hidden;
  border-radius: 18px;
  border: 2px solid #2f2b2b;
  background:
    radial-gradient(circle at top left, rgba(255, 214, 210, 0.78), transparent 42%),
    radial-gradient(circle at bottom right, rgba(254, 240, 216, 0.72), transparent 38%),
    linear-gradient(180deg, #fffdfb, #fff7f3);
  box-shadow: 8px 8px 0 #2f2b2b, 0 28px 60px rgba(34, 26, 24, 0.18);
  box-sizing: border-box;
}

.logout-glow {
  position: absolute;
  width: 180px;
  height: 180px;
  border-radius: 999px;
  filter: blur(12px);
  opacity: 0.38;
  pointer-events: none;
}

.logout-glow-left {
  top: -54px;
  left: -44px;
  background: rgba(255, 155, 138, 0.54);
}

.logout-glow-right {
  right: -36px;
  bottom: -68px;
  background: rgba(255, 214, 120, 0.42);
}

.logout-badge {
  position: relative;
  z-index: 1;
  display: grid;
  place-items: center;
  width: 70px;
  height: 70px;
  margin-bottom: 22px;
  border-radius: 20px;
  border: 2px solid #2f2b2b;
  background: linear-gradient(145deg, #ff836f, #ffb16c);
  box-shadow: 4px 4px 0 #2f2b2b;
  color: #fff;
  font-family: "Source Han Serif SC", "STSong", serif;
  font-size: 1.85rem;
  font-weight: 800;
}

.logout-copy,
.logout-points,
.logout-actions {
  position: relative;
  z-index: 1;
}

.logout-kicker {
  margin: 0 0 10px;
  color: #b56448;
  font-size: 0.82rem;
  font-weight: 800;
  letter-spacing: 0.24em;
}

.logout-title {
  margin: 0;
  color: #2e2422;
  font-size: clamp(1.9rem, 4vw, 2.5rem);
  line-height: 1.08;
}

.logout-subtitle {
  margin: 14px 0 0;
  max-width: 460px;
  color: #6a5752;
  font-size: 1rem;
  line-height: 1.8;
}

.logout-points {
  display: grid;
  gap: 12px;
  margin-top: 24px;
  padding: 18px;
  border-radius: 16px;
  border: 2px solid rgba(47, 43, 43, 0.12);
  background: rgba(255, 255, 255, 0.78);
}

.point-item {
  display: flex;
  align-items: center;
  gap: 10px;
  color: #4f413d;
  font-size: 0.96rem;
  font-weight: 600;
}

.point-dot {
  width: 10px;
  height: 10px;
  border-radius: 999px;
  background: linear-gradient(145deg, #ff876e, #ffb36f);
  box-shadow: 0 0 0 3px rgba(255, 139, 109, 0.18);
}

.logout-actions {
  display: flex;
  justify-content: flex-end;
  gap: 14px;
  margin-top: 28px;
}

.ghost-btn,
.danger-btn {
  min-width: 148px;
  min-height: 56px;
  padding: 0 20px;
  border-radius: 14px;
  border: 2px solid #2f2b2b;
  font-size: 1rem;
  font-weight: 800;
  cursor: pointer;
  transition: transform 0.16s ease, box-shadow 0.16s ease, filter 0.16s ease;
}

.ghost-btn {
  background: #fff;
  color: #4e403c;
  box-shadow: 4px 4px 0 #2f2b2b;
}

.danger-btn {
  background: linear-gradient(145deg, #ff866d, #ffb467);
  color: #fff;
  box-shadow: 4px 4px 0 #2f2b2b;
}

.ghost-btn:hover,
.danger-btn:hover {
  transform: translate(-1px, -1px);
}

.ghost-btn:active,
.danger-btn:active {
  transform: translate(3px, 3px);
  box-shadow: 0 0 0 #2f2b2b;
}

@media (max-width: 640px) {
  .logout-card {
    padding: 28px 20px 24px;
    border-radius: 16px;
  }

  .logout-actions {
    flex-direction: column-reverse;
  }

  .ghost-btn,
  .danger-btn {
    width: 100%;
  }
}
</style>
