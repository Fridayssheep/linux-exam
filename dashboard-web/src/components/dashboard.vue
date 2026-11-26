<template>
  <div class="page-shell">
    <header class="topbar">
      <div>
        <span class="eyebrow">LUG · CAMPUS LINUX LAB</span>
        <h1>实操赛排行榜</h1>
        <p>基础与高阶成绩合并，分数相同时更早完成者靠前。</p>
      </div>
      <button class="icon-button" title="刷新排行榜" aria-label="刷新排行榜" @click="load">↻</button>
    </header>

    <section class="stats-row" aria-label="赛事概况">
      <article class="stat"><span>参赛人数</span><strong>{{ players.length }}</strong><small>同一个账号贯穿两个阶段</small></article>
      <article class="stat"><span>基础阶段通关</span><strong>{{ basicDone }}</strong><small>可进入高阶排障环境</small></article>
      <article class="stat"><span>当前最高分</span><strong>{{ topScore }}</strong><small>基础与高阶分数合计</small></article>
    </section>

    <section class="surface leaderboard">
      <div class="section-heading">
        <div><h2>总成绩</h2><span class="live-dot">自动更新</span></div>
        <time v-if="updatedAt">{{ updatedAt.toLocaleTimeString() }}</time>
      </div>
      <p v-if="error" class="error-banner">{{ error }} <button @click="load">重新连接</button></p>
      <div v-if="!players.length" class="empty">还没有参赛记录。选手进入容器后，成绩会在这里显示。</div>
      <ol v-else class="player-list">
        <li v-for="(p, index) in players" :key="p.username" class="player-row">
          <div class="rank" :class="`rank-${index + 1}`">{{ String(index + 1).padStart(2, '0') }}</div>
          <div class="player-main">
            <div class="player-name"><strong>{{ p.username }}</strong><span v-if="p.basic_completed" class="chip">高阶已解锁</span></div>
            <div class="track"><span :style="{ width: barWidth(p.total_score) }"></span></div>
            <div class="tier-scores">基础 {{ p.basic_score }} · 高阶 {{ p.advanced_score }} <span v-if="p.last_submit">{{ formatSubmit(p.last_submit) }}</span></div>
          </div>
          <strong class="score">{{ p.total_score }}<small>分</small></strong>
        </li>
      </ol>
    </section>
    <footer><router-link to="/admin">赛事管理</router-link><span>成绩每 5 秒更新 · 仅内网展示</span></footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

type Player = {
  username: string;
  basic_score: number;
  advanced_score: number;
  total_score: number;
  basic_completed: boolean;
  last_submit: string;
};
const players = ref<Player[]>([]);
const updatedAt = ref<Date | null>(null);
const error = ref('');
let timer: ReturnType<typeof setInterval>;

async function load() {
  try {
    const res = await fetch('/api/dashboard');
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const body = await res.json();
    if (body.code !== 0) throw new Error(body.message);
    players.value = body.data || [];
    updatedAt.value = new Date();
    error.value = '';
  } catch (e) {
    error.value = `暂时无法更新成绩：${e instanceof Error ? e.message : '未知错误'}`;
  }
}
const basicDone = computed(() => players.value.filter(p => p.basic_completed).length);
const topScore = computed(() => Math.max(0, ...players.value.map(p => p.total_score)));
const barWidth = (score: number) => `${topScore.value ? Math.max(2, score / topScore.value * 100) : 0}%`;
const formatSubmit = (s: string) => `最后提交 ${new Date(s).toLocaleString()}`;
onMounted(() => { load(); timer = setInterval(load, 5000); });
onBeforeUnmount(() => clearInterval(timer));
</script>