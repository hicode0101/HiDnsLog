<script setup lang="ts">
// 上下结构布局（核心需求）：顶部为菜单栏，下方为具体功能操作区。
// 所有功能页面共用本布局，替代旧版每页重复 Header/Menus 的写法
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NLayout, NLayoutHeader, NLayoutContent, NMenu, NDropdown, NModal, NForm, NFormItem,
  NInput, NButton, NSpace, useDialog, useMessage
} from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { logout, loadSysInfo, changePwd } from '../api'
import type { MenuMixedOption } from 'naive-ui/es/menu/src/interface'
import type { DropdownOption } from 'naive-ui'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const dialog = useDialog()
const message = useMessage()

const isSuper = localStorage.getItem('isSuper') === 'true'
const userName = ref('-')

//加载当前用户名（顶栏展示）
loadSysInfo().then((resp) => {
  if (resp.code === 0 && resp.UserName) {
    userName.value = resp.UserName
  }
})

//菜单项
const menuOptions = computed<MenuMixedOption[]>(() => {
  const items: MenuMixedOption[] = [
    { label: t('menu.dnsLog'), key: '/dnslogs' },
    { label: t('menu.domainList'), key: '/domains' },
    { label: t('menu.httpSites'), key: '/httpsites' }
  ]

  //服务日志分组：HTTP请求日志已并入 HTTP站点 页的「HTTP请求日志」选项卡，本组现仅剩 DNS-后端日志；
  //后端 /ws/console 仅超管可连接，故整组仅对超管显示
  if (isSuper) {
    items.push({
      label: t('menu.serviceLogs'),
      key: 'serviceLogs',
      children: [{ label: t('menu.consoleLogs'), key: '/console' }]
    })
  }

  items.push({ label: t('menu.quickOps'), key: '/quickops' })

  if (isSuper) {
    items.push({
      label: t('menu.manager'),
      key: 'manager',
      children: [
        { label: t('menu.sysUsers'), key: '/sys/users' },
        { label: t('menu.sysLogs'), key: '/sys/logs' },
        { label: t('menu.sysSettings'), key: '/sys/settings' }
      ]
    })
  }

  items.push(
    {
      label: t('menu.others'),
      key: 'others',
      children: [
        { label: t('menu.serverInfo'), key: '/serverinfo' }
      ]
    },
    { label: t('menu.help'), key: '/help' },
    { label: t('menu.about'), key: '/about' }
  )

  return items
})

//当前激活菜单：含子菜单路由归并到父级高亮
const activeKey = computed(() => route.path)

//退出登录：服务端 token 失效 + 清理本地状态，回到登录页
async function doLogout() {
  try {
    await logout()
  } finally {
    router.push('/login')
  }
}

async function handleMenuSelect(key: string) {
  router.push(key)
}

//心灵鸡汤：顶栏每 5 秒自动轮播一句，淡入淡出循环切换
const jitangList = computed(() => [t('menu.jitangText1'), t('menu.jitangText2'), t('menu.jitangText3')])
const jitangIndex = ref(0)
let jitangTimer: number | null = null

onMounted(() => {
  jitangTimer = window.setInterval(() => {
    jitangIndex.value = (jitangIndex.value + 1) % jitangList.value.length
  }, 5000)
})

onBeforeUnmount(() => {
  if (jitangTimer !== null) {
    clearInterval(jitangTimer)
  }
})

//用户子菜单：右上角当前登录用户下拉（修改密码对话框 / 退出系统确认）
const userMenuOptions = computed<DropdownOption[]>(() => [
  { label: t('menu.changePwd'), key: 'changepwd' },
  { type: 'divider', key: 'user-div' },
  { label: t('menu.logout'), key: 'logout' }
])

//修改密码对话框
const showChangePwd = ref(false)
const currPwd = ref('')
const newPwd = ref('')
const rePwd = ref('')
const submitting = ref(false)

function handleUserMenuSelect(key: string) {
  if (key === 'changepwd') {
    currPwd.value = ''
    newPwd.value = ''
    rePwd.value = ''
    showChangePwd.value = true
    return
  }

  if (key === 'logout') {
    //退出前二次确认，避免误触；确认后令牌失效并跳转登录页
    dialog.warning({
      maskClosable: false,
      title: t('common.tips'),
      content: t('menu.logoutConfirm'),
      positiveText: t('common.confirm'),
      negativeText: t('common.cancel'),
      onPositiveClick: () => doLogout()
    })
  }
}

async function handleChangePwd() {
  if (!currPwd.value) {
    message.warning(t('changePwd.currPwdTips'))
    return
  }
  if (!newPwd.value) {
    message.warning(t('changePwd.newPwdTips'))
    return
  }
  if (newPwd.value !== rePwd.value) {
    message.warning(t('changePwd.notMatch'))
    return
  }

  submitting.value = true
  try {
    const resp = await changePwd(currPwd.value, newPwd.value)
    if (resp.code === 0) {
      message.success(t('changePwd.success'))
      showChangePwd.value = false
    } else {
      message.error(`${t('changePwd.failed')}: ${resp.msg}`)
    }
  } finally {
    submitting.value = false
  }
}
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

        <!-- 心灵鸡汤：自动轮播，淡入淡出 -->
        <Transition name="jitang-fade" mode="out-in">
          <span :key="jitangIndex" class="jitang" :title="jitangList[jitangIndex]">{{ jitangList[jitangIndex] }}</span>
        </Transition>

        <div class="header-right">
          <n-dropdown :options="userMenuOptions" trigger="hover" @select="handleUserMenuSelect">
            <span class="user-chip">
              <!-- 当前登录用户人形图标 -->
              <svg class="user-icon" viewBox="0 0 24 24" aria-hidden="true">
                <path d="M12 12c2.21 0 4-1.79 4-4s-1.79-4-4-4-4 1.79-4 4 1.79 4 4 4zm0 2c-2.67 0-8 1.34-8 4v2h16v-2c0-2.66-5.33-4-8-4z" />
              </svg>
              {{ userName }}
            </span>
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

    <!-- 修改密码对话框（不显示当前用户名） -->
    <!-- 遮罩不可点击关闭：避免密码输入一半误点遮罩导致数据丢失 -->
    <n-modal v-model:show="showChangePwd" preset="card" :title="t('changePwd.title')" :mask-closable="false" style="width: 480px">
      <n-form label-placement="left" label-width="auto" @keyup.enter="handleChangePwd">
        <n-form-item :label="t('changePwd.currPwd')">
          <n-input v-model:value="currPwd" type="password" show-password-on="click" :placeholder="t('changePwd.currPwdTips')" />
        </n-form-item>
        <n-form-item :label="t('changePwd.newPwd')">
          <n-input v-model:value="newPwd" type="password" show-password-on="click" :placeholder="t('changePwd.newPwdTips')" />
        </n-form-item>
        <n-form-item :label="t('changePwd.rePwd')">
          <n-input v-model:value="rePwd" type="password" show-password-on="click" :placeholder="t('changePwd.rePwdTips')" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-space justify="end">
          <n-button :disabled="submitting" @click="showChangePwd = false">{{ t('common.cancel') }}</n-button>
          <n-button type="primary" :loading="submitting" @click="handleChangePwd">{{ t('changePwd.btn') }}</n-button>
        </n-space>
      </template>
    </n-modal>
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

/* 心灵鸡汤轮播文字：完整显示、不截断，颜色与 Logo 深绿色一致 */
.jitang {
  color: #4caf50;
  font-size: 13px;
  font-style: italic;
  white-space: nowrap;
  flex-shrink: 0;
  cursor: default;
  /* 与右侧用户区域拉开更大距离 */
  margin-right: 20px;
}

/* 淡入淡出过渡：旧句先渐没，新句再淡入 */
.jitang-fade-enter-active,
.jitang-fade-leave-active {
  transition: opacity 0.6s ease;
}

.jitang-fade-enter-from,
.jitang-fade-leave-to {
  opacity: 0;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-chip {
  color: #666;
  font-size: 13px;
  cursor: pointer; /* 悬停显示手形指针，提示可交互（展开用户子菜单） */
  white-space: nowrap;
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.user-icon {
  width: 15px;
  height: 15px;
  fill: currentColor;
  flex-shrink: 0;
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
