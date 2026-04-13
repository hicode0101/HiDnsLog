<template>
  <div class="container">
    <n-layout>
      <!-- 顶部导航栏 -->
      <n-layout-header bordered position="absolute" class="header">
        <Menus menuSelected="about"/>
      </n-layout-header>

      <!-- 内容区域 -->
      <n-layout-content class="content">
        <div class="main-content">
          <n-space vertical>
            <n-table striped>
              <tbody>
              <tr text="xxxxx">
                <td style="text-align: right;">{{ t('About.project.url') }}：</td>
                <td>
                  <a target="_blank"
                     href="https://github.com/hicode0101/HiTools">https://github.com/hicode0101/HiTools</a>
                </td>
              </tr>
              <tr>
                <td style="text-align: right;">{{ t('About.ui.lang') }}：</td>
                <td>
                  {{ locale }}
                </td>
              </tr>
              <tr>
                <td style="text-align: right;">{{ t('About.backend.ver') }}：</td>
                <td>{{ apiServerVersion }}</td>
              </tr>
              <tr>
                <td style="text-align: right;">{{ t('About.front.ver') }}：</td>
                <td>{{ uiVersion }}</td>
              </tr>
              <tr>
                <td style="text-align: right;">{{ t('About.author.weixin') }}：</td>
                <td>{{ authWX }}</td>
              </tr>

              </tbody>
            </n-table>
          </n-space>
        </div>
      </n-layout-content>
    </n-layout>
  </div>
</template>

<script setup lang="ts">
import Menus from './Menus.vue';
import {onMounted, ref} from "vue";
import {doLoadVersionInfo} from "@/utils/api.ts";
import { useI18n } from 'vue-i18n'
const { t, locale } = useI18n()

const apiServerVersion = ref<string>("v1.0.0");
const uiVersion = ref<string>("v1.2.2");
const authWX = ref<string>("hicode0101");


const queryData = async () => {
  doLoadVersionInfo().then((fetchResp) => {
    console.log(fetchResp);

    apiServerVersion.value = fetchResp.ApiServerVersion;
    authWX.value = fetchResp.AuthWX;

  });
}

// 组件挂载时获取数据
onMounted(() => {
  queryData();

});

</script>

<style scoped>
/* 外层容器 */
.container {
  max-width: 1900px;
  margin: 0 auto;
  width: 1200px;
  min-height: 100vh;
}

/* 导航栏 */
.header {
  height: 64px;
  width: 100%;
  background: #fff;
  box-shadow: 0 2px 8px #f0f1f2;
  z-index: 1000;
}

.nav-container {
  max-width: 1900px;
  margin: 0 auto;
  padding: 0 24px;
  height: 100%;
  display: flex; /* 让 logo 和菜单水平排列 */
  align-items: center; /* 垂直居中 */
}

/* logo 样式 */
.logo {
  height: 40px; /* 根据实际情况调整 logo 高度 */
  margin-right: 20px; /* logo 与菜单之间的间距 */
}

/* 内容区域 */
.content {
  padding: 88px 24px 24px;
  min-height: calc(100vh - 88px);
  background-color: #f5f7f9;
}

.main-content {
  max-width: 1900px;
  margin: 0 auto;
}

/* 卡片样式 */
.n-card {
  border-radius: 8px;
  box-shadow: 0 2px 8px #0000000d;
  overflow: hidden;
}

/* 占位页面 */
.placeholder {
  padding: 24px;
  background: #fff;
  border-radius: 8px;
  text-align: center;
  min-height: 300px;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 8px #0000000d;
}

/* 响应式调整 */
@media (max-width: 1920px) {
  .container {
    padding: 0 20px;
  }

  .nav-container {
    padding: 0 20px;
  }

  .content {
    padding: 88px 20px 20px;
  }
}

@media (max-width: 1600px) {
  .container {
    padding: 0 16px;
  }

  .nav-container {
    padding: 0 16px;
  }

  .n-card {
    margin: 0 8px;
  }
}

@media (max-width: 1366px) {
  .nav-container {
    padding: 0 12px;
  }

  .content {
    padding: 88px 12px 12px;
  }
}

</style>