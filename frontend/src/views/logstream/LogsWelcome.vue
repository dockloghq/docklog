<template>
  <div class="empty-state-wrapper animate-fade-in">
    <div class="observability-hero">
      <div class="hero-visual">
        <div class="radar-scan">
          <div class="circle c1"></div>
          <div class="circle c2"></div>
          <div class="circle c3"></div>
          <svg
            viewBox="0 0 24 24"
            class="hero-icon"
            fill="none"
            stroke="currentColor"
            stroke-width="1.5"
          >
            <path
              d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"
            ></path>
            <path d="M8 9h8M8 13h5" stroke-linecap="round"></path>
          </svg>
        </div>
      </div>
      <div class="hero-text">
        <h2 class="display-title">Ready for Insight?</h2>
        <p class="subtitle">
          Select a resource from the sidebar to launch a real-time log
          stream. Toggle split-view to monitor up to two resources
          simultaneously.
        </p>
        <div class="hero-actions" v-if="isSidebarHidden">
          <button
            @click="isSidebarHidden = false"
            class="premium-btn primary"
          >
            <svg
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              stroke-width="3"
            >
              <path d="M9 18l6-6-6-6"></path>
            </svg>
            Open Resources
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
const isSidebarHidden = defineModel("isSidebarHidden");
</script>

<style scoped src="./logs.css"></style>

<style scoped>
/* HERO EMPTY STATE */
.empty-state-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
}

.observability-hero {
  text-align: center;
  max-width: 460px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2.5rem;
}

.hero-visual {
  position: relative;
  width: 120px;
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.radar-scan {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

.hero-icon {
  width: 56px;
  height: 56px;
  color: var(--accent);
  z-index: 2;
  filter: drop-shadow(0 0 15px rgba(var(--accent-rgb), 0.4));
}

.c1 {
  width: 60px;
  height: 60px;
  animation-delay: 0s;
}
.c2 {
  width: 60px;
  height: 60px;
  animation-delay: 1.3s;
}
.c3 {
  width: 60px;
  height: 60px;
  animation-delay: 2.6s;
}

.display-title {
  font-size: 2.2rem;
  font-weight: 950;
  color: var(--text-main);
  letter-spacing: -0.04em;
  margin-bottom: 1rem;
}

.subtitle {
  font-size: 1rem;
  line-height: 1.6;
  color: var(--text-mute);
  font-weight: 500;
  margin-bottom: 2rem;
}

@media (max-width: 1024px) {

  .display-title {
    font-size: 1.75rem;
  }
}

.hero-actions {
  justify-items: center;
}
</style>
