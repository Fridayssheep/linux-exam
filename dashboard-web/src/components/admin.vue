<template>
  <div class="page-shell">
    <header class="topbar">
      <div><span class="eyebrow">LUG · OPERATIONS</span><h1>赛事管理</h1><p>调整环境规格、处理异常容器，查看参赛进度。</p></div>
      <router-link class="icon-button back" to="/" title="返回排行榜" aria-label="返回排行榜">←</router-link>
    </header>
    <form v-if="!authed" class="surface sign-in" @submit.prevent="signIn">
      <h2>管理员验证</h2><p>输入赛事配置中的管理口令。</p>
      <input v-model="token" type="password" placeholder="管理口令" autocomplete="current-password" required />
      <button class="primary">进入管理</button><p v-if="error" class="error-banner">{{ error }}</p>
    </form>
    <template v-else>
      <nav class="tabs"><button :class="{ active: tab === 'settings' }" @click="tab = 'settings'">环境与上限</button><button :class="{ active: tab === 'containers' }" @click="tab = 'containers'; loadContainers()">容器管理</button><button :class="{ active: tab === 'users' }" @click="tab = 'users'; loadParticipants()">参赛进度</button></nav>
      <p v-if="message" class="success-banner">{{ message }}</p><p v-if="error" class="error-banner">{{ error }}</p>
      <form v-if="tab === 'settings' && settings" class="surface settings" @submit.prevent="saveSettings">
        <div class="section-heading"><h2>按需容器配置</h2><span>新容器立即生效</span></div>
        <label>CPU 限额<input v-model.number="settings.cpus" type="number" min="0.1" step="0.1" /></label>
        <label>内存（MB）<input v-model.number="settings.memory_mb" type="number" min="64" step="64" /></label>
        <label>进程数上限<input v-model.number="settings.pids_limit" type="number" min="16" /></label>
        <label>总容器上限<input v-model.number="settings.max_total" type="number" min="0" /></label>
        <label>基础容器上限<input v-model.number="settings.max_basic" type="number" min="0" /></label>
        <label>高阶容器上限<input v-model.number="settings.max_advanced" type="number" min="0" /></label>
        <label class="wide">基础镜像<input v-model="settings.image_basic" /></label><label class="wide">高阶镜像<input v-model="settings.image_advanced" /></label>
        <label class="switch wide"><input v-model="applyRunning" type="checkbox" />同时调整正在运行的容器</label>
        <button class="primary wide">保存配置</button>
      </form>
      <section v-if="tab === 'containers'" class="surface">
        <div class="section-heading"><h2>选手环境</h2><button @click="loadContainers">刷新</button></div>
        <div class="table-wrap"><table><thead><tr><th>选手</th><th>容器</th><th>层级</th><th>状态</th><th>资源</th><th>操作</th></tr></thead><tbody><tr v-for="c in containers" :key="c.id"><td>{{ c.username }}</td><td><code>{{ c.docker_name }}</code><small v-if="c.last_error">{{ c.last_error }}</small></td><td>{{ c.tier }}</td><td><span class="status" :class="c.status">{{ c.status }}</span></td><td>{{ c.cpus }} CPU · {{ c.memory_mb }} MB</td><td><button @click="action('reset', c.id)">重置</button> <button @click="action('start', c.id)">启动</button> <button @click="action('stop', c.id)">停止</button></td></tr></tbody></table></div>
      </section>
      <section v-if="tab === 'users'" class="surface">
        <div class="section-heading"><h2>参赛进度</h2><span>基础通关用于参与奖人工核对</span></div>
        <div class="table-wrap"><table><thead><tr><th>选手</th><th>基础</th><th>高阶</th><th>总分</th><th>基础通关</th></tr></thead><tbody><tr v-for="u in users" :key="u.user_id"><td>{{ u.username }}</td><td>{{ u.basic_score }}</td><td>{{ u.advanced_score }}</td><td>{{ u.total_score }}</td><td>{{ u.basic_completed ? '是' : '否' }}</td></tr></tbody></table></div>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
type Settings = { cpus: number; memory_mb: number; pids_limit: number; max_total: number; max_basic: number; max_advanced: number; image_basic: string; image_advanced: string };
type Container = { id: number; username: string; docker_name: string; tier: string; status: string; cpus: number; memory_mb: number; last_error: string };
type Participant = { user_id: number; username: string; basic_score: number; advanced_score: number; total_score: number; basic_completed: boolean };
const token = ref(sessionStorage.getItem('exam-admin-token') || '');
const authed = ref(false), error = ref(''), message = ref(''), tab = ref('settings'), applyRunning = ref(false);
const settings = ref<Settings | null>(null), containers = ref<Container[]>([]), users = ref<Participant[]>([]);
async function request(path: string, method = 'GET', body?: unknown) {
  const res = await fetch(`/api/admin/${path}`, { method, headers: { 'X-Admin-Token': token.value, ...(body ? { 'Content-Type': 'application/json' } : {}) }, ...(body ? { body: JSON.stringify(body) } : {}) });
  const data = await res.json(); if (data.code !== 0) throw new Error(data.message); return data.data;
}
async function signIn() { error.value = ''; try { settings.value = await request('settings'); authed.value = true; sessionStorage.setItem('exam-admin-token', token.value); } catch (e) { error.value = e instanceof Error ? e.message : '验证失败'; } }
if (token.value) signIn();
async function saveSettings() { try { settings.value = await request('settings', 'PUT', { ...settings.value, apply_running: applyRunning.value }); message.value = '配置已保存'; error.value = ''; } catch (e) { error.value = e instanceof Error ? e.message : '保存失败'; } }
async function loadContainers() { try { containers.value = await request('containers'); } catch (e) { error.value = e instanceof Error ? e.message : '获取失败'; } }
async function loadParticipants() { try { users.value = await request('participants'); } catch (e) { error.value = e instanceof Error ? e.message : '获取失败'; } }
async function action(name: string, id: number) { if (name === 'reset' && !confirm('重置会清除容器内的全部修改，确定继续？')) return; try { await request(`containers/${id}/${name}`, 'POST'); message.value = '操作完成'; await loadContainers(); } catch (e) { error.value = e instanceof Error ? e.message : '操作失败'; } }
</script>