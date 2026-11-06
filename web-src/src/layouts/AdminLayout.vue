<script setup lang="ts">
// 上下结构布局（核心需求）：顶部为菜单栏，下方为具体功能操作区。
// 所有功能页面共用本布局，替代旧版每页重复 Header/Menus 的写法
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NLayout, NLayoutHeader, NLayoutContent, NMenu, NSelect, NDropdown, useDialog } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { logout, loadSysInfo } from '../api'
import { SUPPORTED_LANGS, switchLang } from '../i18n'
import type { MenuMixedOption } from 'naive-ui/es/menu/src/interface'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const dialog = useDialog()

const isSuper = localStorage.getItem('isSuper') === 'true'
const userName = ref('-')

//加载当前用户名（顶栏展示）
loadSysInfo().then((resp) => {
  if (resp.code === 0 && resp.UserName) {
    userName.value = resp.UserName
  }
})

//语言下拉
const langOptions = SUPPORTED_LANGS.map((l) => ({ label: l.label, value: l.value }))

//菜单项
const menuOptions = computed<MenuMixedOption[]>(() => {
  const items: MenuMixedOption[] = [
    { label: t('menu.dnsLog'), key: '/dnslogs' },
    { label: t('menu.domainList'), key: '/domains' },
    { label: t('menu.quickOps'), key: '/quickops' }
  ]

  if (isSuper) {
    items.push({
      label: t('menu.manager'),
      key: 'manager',
      children: [
        { label: t('menu.sysUsers'), key: '/sys/users' },
        { label: t('menu.sysLogs'), key: '/sys/logs' },
        { label: t('menu.consoleLogs'), key: '/console' }
      ]
    })
  }

  items.push(
    {
      label: t('menu.others'),
      key: 'others',
      children: [
        { label: t('menu.changePwd'), key: '/changepwd' },
        { label: t('menu.serverInfo'), key: '/serverinfo' }
      ]
    },
    {
      label: t('menu.jitang'),
      key: 'jitang',
      children: [
        { label: t('menu.jitang1'), key: 'jitang-1' },
        { label: t('menu.jitang2'), key: 'jitang-2' },
        { label: t('menu.jitang3'), key: 'jitang-3' }
      ]
    },
    { label: t('menu.about'), key: '/about' },
    { label: t('menu.logout'), key: 'logout' }
  )

  return items
})

//当前激活菜单：含子菜单路由归并到父级高亮
const activeKey = computed(() => route.path)

function showJitang(index: number) {
  dialog.success({
    title: t('common.tips'),
    content: t(`menu.jitangText${index}`),
    positiveText: t('common.confirm')
  })
}

async function handleMenuSelect(key: string) {
  if (key === 'logout') {
    //退出登录：服务端 token 失效 + 清理本地状态
    try {
      await logout()
    } finally {
      router.push('/login')
    }
    return
  }

  if (key.startsWith('jitang-')) {
    showJitang(Number(key.split('-')[1]))
    return
  }

  router.push(key)
}

function handleLangChange(value: string) {
  switchLang(value)
}

//用户菜单（占位：仅展示用户名）
const userMenuOptions = [{ label: 'HiDnsLog', key: 'app', disabled: true }]
</script>

<template>
  <n-layout position="absolute">
    <!-- 顶部：菜单栏 -->
    <n-layout-header bordered position="absolute" class="app-header">
      <div class="header-inner">
        <div class="brand-logo header-logo">Hi<span class="dns">Dns</span><span class="log">Log</span></div>

        <n-menu
          mode="horizontal"
          :value="activeKey"
          :options="menuOptions"
          responsive
          class="header-menu"
          @update:value="handleMenuSelect"
        />

        <div class="header-right">
          <n-select
            :value="locale"
            :options="langOptions"
            size="small"
            style="width: 120px"
            @update:value="handleLangChange"
          />
          <n-dropdown :options="userMenuOptions" trigger="hover">
            <span class="user-chip">{{ userName }}</span>
          </n-dropdown>
        </div>
      </div>
    </n-layout-header>

    <!-- 内容区：具体功能操作区 -->
    <n-layout-content position="absolute" class="app-content">
      <div class="page-container">
        <router-view />
      </div>
    </n-layout-content>
  </n-layout>
</template>

<style scoped>
.app-header {
  height: 60px;
  background: #fff;
  z-index: 1000;
}

.header-inner {
  max-width: 1720px;
  margin: 0 auto;
  height: 100%;
  padding: 0 24px;
  display: flex;
  align-items: center;
  gap: 24px;
}

.header-menu {
  flex: 1;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-chip {
  color: #666;
  font-size: 13px;
  cursor: default;
  white-space: nowrap;
}

.app-content {
  top: 60px;
  background: #f5f7f9;
}

.page-container {
  max-width: 1720px;
  margin: 0 auto;
  padding: 20px 24px 32px;
}

@media (max-width: 1366px) {
  .header-inner,
  .page-container {
    padding-left: 12px;
    padding-right: 12px;
  }
}
</style>
