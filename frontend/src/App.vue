<template>
  <div class="app-container">
    <!-- 顶部标题栏 -->
    <header class="header">
      <div class="header-left">
        <div class="logo">
          <svg class="logo-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5" />
          </svg>
          <div class="logo-text">
            <h1>三角洲反作弊环境监测</h1>
            <span class="version">v1.0.0</span>
          </div>
        </div>
      </div>
      <div class="header-right">
        <div v-if="lastCheckTime" class="last-check">
          <span class="last-check-label">上次检测</span>
          <span class="last-check-time">{{ lastCheckTime }}</span>
        </div>
      </div>
    </header>

    <!-- 主体内容 -->
    <div class="main-body">
      <!-- 左侧面板：系统信息 + 汇总 -->
      <aside class="sidebar">
        <!-- 安全评分 -->
        <div class="card score-card" :class="scoreClass">
          <div class="score-header">
            <span class="score-title">安全评分</span>
          </div>
          <div class="score-display">
            <div class="score-ring">
              <svg viewBox="0 0 120 120" class="score-svg">
                <circle cx="60" cy="60" r="52" fill="none" stroke="rgba(255,255,255,0.05)" stroke-width="8" />
                <circle
                  cx="60" cy="60" r="52" fill="none"
                  :stroke="scoreColor"
                  stroke-width="8"
                  stroke-linecap="round"
                  :stroke-dasharray="scoreDash"
                  stroke-dashoffset="0"
                  transform="rotate(-90 60 60)"
                  style="transition: stroke-dasharray 0.8s ease;"
                />
              </svg>
              <div class="score-value">
                <span class="score-number">{{ score }}</span>
                <span class="score-unit">分</span>
              </div>
            </div>
          </div>
          <div class="score-label">{{ scoreLabel }}</div>
        </div>

        <!-- 统计 -->
        <div class="card stats-card">
          <div class="stat-row">
            <div class="stat-item stat-pass">
              <div class="stat-dot"></div>
              <span class="stat-name">通过</span>
              <span class="stat-count">{{ summary.pass }}</span>
            </div>
            <div class="stat-item stat-info">
              <div class="stat-dot"></div>
              <span class="stat-name">信息</span>
              <span class="stat-count">{{ summary.info }}</span>
            </div>
          </div>
          <div class="stat-row">
            <div class="stat-item stat-warning">
              <div class="stat-dot"></div>
              <span class="stat-name">警告</span>
              <span class="stat-count">{{ summary.warning }}</span>
            </div>
            <div class="stat-item stat-danger">
              <div class="stat-dot"></div>
              <span class="stat-name">危险</span>
              <span class="stat-count">{{ summary.danger }}</span>
            </div>
          </div>
          <div class="stat-total">
            共检测 {{ summary.total }} 项
          </div>
        </div>

        <!-- 系统信息 -->
        <div class="card system-card">
          <div class="card-title">
            <svg class="card-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="2" y="3" width="20" height="14" rx="2" ry="2" />
              <line x1="8" y1="21" x2="16" y2="21" />
              <line x1="12" y1="17" x2="12" y2="21" />
            </svg>
            <span>系统信息</span>
          </div>
          <div class="system-info-list">
            <div class="info-row">
              <span class="info-label">操作系统</span>
              <span class="info-value">{{ systemInfo.os }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">CPU</span>
              <span class="info-value" :title="systemInfo.cpu">{{ truncate(systemInfo.cpu, 20) }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">CPU核心</span>
              <span class="info-value">{{ systemInfo.cpuCores }} 核</span>
            </div>
            <div class="info-row">
              <span class="info-label">内存</span>
              <span class="info-value">{{ systemInfo.memory }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">显卡</span>
              <span class="info-value" :title="systemInfo.gpu">{{ truncate(systemInfo.gpu, 20) }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">主机名</span>
              <span class="info-value">{{ systemInfo.hostname }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">用户名</span>
              <span class="info-value">{{ systemInfo.username }}</span>
            </div>
          </div>
        </div>
      </aside>

      <!-- 右侧：检测结果列表 -->
      <main class="content">
        <!-- 操作栏 -->
        <div class="action-bar">
          <div class="filter-tabs">
            <button
              v-for="tab in filterTabs"
              :key="tab.value"
              class="filter-tab"
              :class="{ active: activeFilter === tab.value }"
              @click="activeFilter = tab.value"
            >
              {{ tab.label }}
              <span class="tab-count" v-if="getFilterCount(tab.value) > 0">{{ getFilterCount(tab.value) }}</span>
            </button>
          </div>
          <button class="check-btn" :disabled="checking" @click="runCheck">
            <span v-if="checking" class="btn-spinner"></span>
            <svg v-else class="btn-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="23 4 23 10 17 10" />
              <polyline points="1 20 1 14 7 14" />
              <path d="M3.51 9a9 9 0 0114.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0020.49 15" />
            </svg>
            {{ checking ? '检测中...' : '开始检测' }}
          </button>
        </div>

        <!-- 进度条 -->
        <div class="progress-container" v-if="checking">
          <div class="progress-bar">
            <div class="progress-fill" :style="{ width: progress + '%' }"></div>
          </div>
          <span class="progress-text">{{ progressText }}</span>
        </div>

        <!-- 空状态 -->
        <div class="empty-state" v-if="!checking && checkItems.length === 0">
          <div class="empty-icon">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
              <path d="M9 12l2 2 4-4M21 12c0 4.97-4.03 9-9 9s-9-4.03-9-9 4.03-9 9-9 9 4.03 9 9z" />
            </svg>
          </div>
          <p class="empty-title">尚未进行检测</p>
          <p class="empty-desc">点击"开始检测"按钮，检查 CPU 虚拟化、VT-d、内核隔离与 Hyper-V 状态</p>
        </div>

        <!-- 检测结果列表 -->
        <div class="results-container" v-if="filteredItems.length > 0">
          <div
            v-for="(item, index) in filteredItems"
            :key="item.id"
            class="result-item"
            :class="'status-' + item.status"
            :style="{ animationDelay: index * 0.05 + 's' }"
          >
            <div class="result-icon-wrap">
              <div class="result-icon">
                <span v-if="item.status === 'pass'">✓</span>
                <span v-else-if="item.status === 'warning'">!</span>
                <span v-else-if="item.status === 'danger'">✕</span>
                <span v-else>i</span>
              </div>
            </div>
            <div class="result-content">
              <div class="result-header">
                <span class="result-name">{{ item.name }}</span>
                <span class="result-category">{{ item.category }}</span>
              </div>
              <div class="result-detail">{{ item.detail }}</div>
              <div class="result-solution" v-if="item.solution">
                <svg class="solution-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="12" cy="12" r="10" />
                  <line x1="12" y1="16" x2="12" y2="12" />
                  <line x1="12" y1="8" x2="12.01" y2="8" />
                </svg>
                <span>{{ item.solution }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- 加载占位 -->
        <div class="loading-skeleton" v-if="checking && checkItems.length === 0">
          <div v-for="i in 5" :key="i" class="skeleton-item">
            <div class="skeleton-icon"></div>
            <div class="skeleton-lines">
              <div class="skeleton-line skeleton-line-short"></div>
              <div class="skeleton-line"></div>
            </div>
          </div>
        </div>
      </main>
    </div>

    <!-- 底部状态栏 -->
    <footer class="footer">
      <div class="footer-left">
        <span class="footer-dot" :class="{ active: !checking, checking: checking }"></span>
        <span>{{ checking ? '正在检测...' : '就绪' }}</span>
      </div>
      <div class="footer-right">
        <span>本工具仅用于环境检测，不修改任何游戏文件</span>
      </div>
    </footer>
  </div>
</template>

<script>
export default {
  name: 'App',
  data() {
    return {
      checking: false,
      progress: 0,
      progressText: '',
      lastCheckTime: '',
      systemInfo: {},
      checkItems: [],
      summary: { total: 0, pass: 0, warning: 0, danger: 0, info: 0, score: 0 },
      activeFilter: 'all',
      filterTabs: [
        { label: '全部', value: 'all' },
        { label: '危险', value: 'danger' },
        { label: '警告', value: 'warning' },
        { label: '通过', value: 'pass' },
        { label: '信息', value: 'info' },
      ],
    }
  },
  computed: {
    score() {
      return this.summary.score || 0
    },
    scoreColor() {
      if (this.score >= 80) return '#00e676'
      if (this.score >= 60) return '#ffab40'
      return '#ff5252'
    },
    scoreClass() {
      if (this.score >= 80) return 'score-good'
      if (this.score >= 60) return 'score-mid'
      return 'score-bad'
    },
    scoreLabel() {
      if (this.score >= 80) return '环境安全'
      if (this.score >= 60) return '存在风险'
      if (this.score > 0) return '高风险'
      return '未检测'
    },
    scoreDash() {
      const circumference = 2 * Math.PI * 52
      const filled = (this.score / 100) * circumference
      return `${filled} ${circumference}`
    },
    filteredItems() {
      if (this.activeFilter === 'all') return this.checkItems
      return this.checkItems.filter(item => item.status === this.activeFilter)
    },
  },
  mounted() {
    // 获取系统信息
    this.loadSystemInfo()
  },
  methods: {
    async loadSystemInfo() {
      try {
        const result = await window.go.main.App.GetSystemInfo()
        this.systemInfo = result
      } catch (e) {
        console.error('获取系统信息失败:', e)
      }
    },
    async runCheck() {
      if (this.checking) return
      this.checking = true
      this.progress = 0
      this.progressText = '正在初始化检测...'
      this.checkItems = []
      this.summary = { total: 0, pass: 0, warning: 0, danger: 0, info: 0, score: 0 }

      // 模拟进度更新
      const progressTimer = setInterval(() => {
        if (this.progress < 90) {
          this.progress += 5
          const steps = [
            '正在检测 CPU 虚拟化...',
            '正在检测 VT-d / IOMMU...',
            '正在检查内核隔离...',
            '正在检查 Hyper-V...',
          ]
          const index = Math.min(steps.length - 1, Math.floor(this.progress / 25))
          this.progressText = steps[index] || '正在检测...'
        }
      }, 200)

      try {
        const result = await window.go.main.App.RunCheck()
        this.progress = 100
        this.progressText = '检测完成'
        
        setTimeout(() => {
          this.checkItems = result.items || []
          this.summary = result.summary || { total: 0, pass: 0, warning: 0, danger: 0, info: 0, score: 0 }
          this.systemInfo = result.systemInfo || this.systemInfo
          this.lastCheckTime = result.checkedAt || ''
          this.checking = false
          clearInterval(progressTimer)
        }, 300)
      } catch (e) {
        console.error('检测失败:', e)
        this.checking = false
        clearInterval(progressTimer)
        this.progress = 0
      }
    },
    getFilterCount(filter) {
      if (filter === 'all') return this.checkItems.length
      return this.checkItems.filter(item => item.status === filter).length
    },
    truncate(str, len) {
      if (!str) return '-'
      return str.length > len ? str.substring(0, len) + '...' : str
    },
  },
}
</script>

<style scoped>
.app-container {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
}

/* ========== 顶部标题栏 ========== */
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  background: var(--bg-secondary);
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.logo {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo-icon {
  width: 32px;
  height: 32px;
  color: var(--accent);
  filter: drop-shadow(0 0 4px var(--accent-glow));
}

.logo-text h1 {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  line-height: 1.2;
}

.version {
  font-size: 11px;
  color: var(--text-secondary);
}

.header-right {
  display: flex;
  align-items: center;
}

.last-check {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
}

.last-check-label {
  font-size: 10px;
  color: var(--text-secondary);
}

.last-check-time {
  font-size: 12px;
  color: var(--text-primary);
}

/* ========== 主体布局 ========== */
.main-body {
  display: flex;
  flex: 1;
  overflow: hidden;
}

/* ========== 侧边栏 ========== */
.sidebar {
  width: 300px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  overflow-y: auto;
  flex-shrink: 0;
  border-right: 1px solid var(--border);
}

.card {
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 16px;
  transition: all 0.3s ease;
}

.card:hover {
  background: var(--bg-card-hover);
}

/* 评分卡 */
.score-card {
  text-align: center;
}

.score-header {
  margin-bottom: 12px;
}

.score-title {
  font-size: 13px;
  color: var(--text-secondary);
  text-transform: uppercase;
  letter-spacing: 1px;
}

.score-display {
  position: relative;
  width: 140px;
  height: 140px;
  margin: 0 auto;
}

.score-svg {
  width: 100%;
  height: 100%;
}

.score-value {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  display: flex;
  flex-direction: column;
  align-items: center;
}

.score-number {
  font-size: 42px;
  font-weight: 700;
  line-height: 1;
}

.score-unit {
  font-size: 12px;
  color: var(--text-secondary);
}

.score-label {
  margin-top: 12px;
  font-size: 14px;
  font-weight: 600;
  padding: 4px 16px;
  border-radius: 20px;
  display: inline-block;
}

.score-good .score-label {
  color: var(--pass);
  background: rgba(0, 230, 118, 0.1);
}

.score-mid .score-label {
  color: var(--warning);
  background: rgba(255, 171, 64, 0.1);
}

.score-bad .score-label {
  color: var(--danger);
  background: rgba(255, 82, 82, 0.1);
}

/* 统计卡 */
.stats-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.stat-row {
  display: flex;
  gap: 8px;
}

.stat-item {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  background: var(--bg-secondary);
  border-radius: 8px;
}

.stat-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.stat-pass .stat-dot { background: var(--pass); box-shadow: 0 0 6px var(--pass); }
.stat-warning .stat-dot { background: var(--warning); box-shadow: 0 0 6px var(--warning); }
.stat-danger .stat-dot { background: var(--danger); box-shadow: 0 0 6px var(--danger); }
.stat-info .stat-dot { background: var(--info); box-shadow: 0 0 6px var(--info); }

.stat-name {
  font-size: 12px;
  color: var(--text-secondary);
}

.stat-count {
  margin-left: auto;
  font-size: 16px;
  font-weight: 700;
  color: var(--text-primary);
}

.stat-total {
  text-align: center;
  font-size: 12px;
  color: var(--text-secondary);
  margin-top: 4px;
}

/* 系统信息卡 */
.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
  margin-bottom: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.card-icon {
  width: 16px;
  height: 16px;
}

.system-info-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.info-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
}

.info-label {
  color: var(--text-secondary);
}

.info-value {
  color: var(--text-primary);
  text-align: right;
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ========== 内容区 ========== */
.content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.action-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}

.filter-tabs {
  display: flex;
  gap: 4px;
}

.filter-tab {
  padding: 6px 14px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 8px;
  color: var(--text-secondary);
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s ease;
  display: flex;
  align-items: center;
  gap: 6px;
}

.filter-tab:hover {
  background: var(--bg-card);
  color: var(--text-primary);
}

.filter-tab.active {
  background: var(--bg-card);
  border-color: var(--border);
  color: var(--accent);
}

.tab-count {
  font-size: 10px;
  background: var(--bg-secondary);
  padding: 1px 6px;
  border-radius: 10px;
  color: var(--text-secondary);
}

.filter-tab.active .tab-count {
  background: var(--accent-glow);
  color: var(--accent);
}

/* 检测按钮 */
.check-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 20px;
  background: linear-gradient(135deg, var(--accent), #0099cc);
  border: none;
  border-radius: 8px;
  color: #fff;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s ease;
  box-shadow: 0 4px 12px rgba(0, 212, 255, 0.3);
}

.check-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 6px 16px rgba(0, 212, 255, 0.4);
}

.check-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-icon {
  width: 16px;
  height: 16px;
}

.btn-spinner {
  width: 16px;
  height: 16px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: #fff;
  border-radius: 50%;
  animation: spin 0.6s linear infinite;
}

/* 进度条 */
.progress-container {
  padding: 8px 20px;
  display: flex;
  align-items: center;
  gap: 12px;
}

.progress-bar {
  flex: 1;
  height: 4px;
  background: var(--bg-card);
  border-radius: 2px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--accent), #0099cc);
  border-radius: 2px;
  transition: width 0.3s ease;
  box-shadow: 0 0 8px var(--accent-glow);
}

.progress-text {
  font-size: 12px;
  color: var(--text-secondary);
  white-space: nowrap;
}

/* 空状态 */
.empty-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
}

.empty-icon {
  width: 80px;
  height: 80px;
  color: var(--border);
  margin-bottom: 16px;
}

.empty-title {
  font-size: 18px;
  color: var(--text-secondary);
  margin-bottom: 8px;
}

.empty-desc {
  font-size: 13px;
  color: var(--text-secondary);
  opacity: 0.7;
}

/* 检测结果列表 */
.results-container {
  flex: 1;
  overflow-y: auto;
  padding: 12px 20px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.result-item {
  display: flex;
  gap: 12px;
  padding: 14px 16px;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-left: 3px solid transparent;
  border-radius: 10px;
  animation: slideIn 0.3s ease forwards;
  opacity: 0;
  transition: all 0.2s ease;
}

.result-item:hover {
  background: var(--bg-card-hover);
  transform: translateX(2px);
}

.result-item.status-pass { border-left-color: var(--pass); }
.result-item.status-warning { border-left-color: var(--warning); }
.result-item.status-danger { border-left-color: var(--danger); }
.result-item.status-info { border-left-color: var(--info); }

.result-icon-wrap {
  flex-shrink: 0;
}

.result-icon {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  font-weight: 700;
}

.status-pass .result-icon {
  background: rgba(0, 230, 118, 0.15);
  color: var(--pass);
}

.status-warning .result-icon {
  background: rgba(255, 171, 64, 0.15);
  color: var(--warning);
}

.status-danger .result-icon {
  background: rgba(255, 82, 82, 0.15);
  color: var(--danger);
}

.status-info .result-icon {
  background: rgba(64, 196, 255, 0.15);
  color: var(--info);
}

.result-content {
  flex: 1;
  min-width: 0;
}

.result-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 4px;
}

.result-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.result-category {
  font-size: 11px;
  color: var(--text-secondary);
  background: var(--bg-secondary);
  padding: 1px 8px;
  border-radius: 10px;
}

.result-detail {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.5;
  margin-bottom: 4px;
}

.result-solution {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  font-size: 12px;
  color: var(--warning);
  background: rgba(255, 171, 64, 0.08);
  padding: 6px 10px;
  border-radius: 6px;
  margin-top: 6px;
}

.status-danger .result-solution {
  color: var(--danger);
  background: rgba(255, 82, 82, 0.08);
}

.solution-icon {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
  margin-top: 1px;
}

/* 骨架屏 */
.loading-skeleton {
  flex: 1;
  padding: 12px 20px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.skeleton-item {
  display: flex;
  gap: 12px;
  padding: 14px 16px;
  background: var(--bg-card);
  border-radius: 10px;
}

.skeleton-icon {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--bg-secondary);
  animation: pulse 1.5s ease-in-out infinite;
}

.skeleton-lines {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.skeleton-line {
  height: 12px;
  background: var(--bg-secondary);
  border-radius: 6px;
  animation: pulse 1.5s ease-in-out infinite;
}

.skeleton-line-short {
  width: 40%;
}

/* ========== 底部栏 ========== */
.footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 24px;
  background: var(--bg-secondary);
  border-top: 1px solid var(--border);
  font-size: 11px;
  color: var(--text-secondary);
  flex-shrink: 0;
}

.footer-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.footer-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--text-secondary);
}

.footer-dot.active {
  background: var(--pass);
  box-shadow: 0 0 6px var(--pass);
}

.footer-dot.checking {
  background: var(--accent);
  animation: pulse 1s ease-in-out infinite;
}
</style>
