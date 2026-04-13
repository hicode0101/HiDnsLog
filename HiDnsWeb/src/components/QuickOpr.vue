<template>
  <div class="container">
    <n-layout>
      <!-- 顶部导航栏 -->
      <n-layout-header bordered position="absolute" class="header">
        <Menus menuSelected="quick-opr"/>
      </n-layout-header>

      <!-- 内容区域 -->
      <n-layout-content class="content">
        <div class="main-content">

          <n-divider title-placement="left">
            {{ t('QuickOpr.form.title') }}
          </n-divider>

          <n-space vertical>
            <n-table striped>
              <tbody>
              <tr>
                <td style="text-align: right;width: 600px;height: 60px;">{{ t('QuickOpr.form.total-dnslogs') }}：</td>
                <td>
                  {{ totalDnsLogs }}
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;width: 600px;height: 60px;">{{ t('QuickOpr.form.clear-dnslogs') }}：</td>
                <td>
                  <n-button type="error" @click="clearDnsLogs">
                    {{ t('QuickOpr.form.clear-dnslogs.btn') }}
                  </n-button>
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;width: 600px;height: 60px;">{{ t('QuickOpr.form.dns-forward') }}：</td>
                <td>
                  <n-switch v-model:value="needDnsForward" @update:value="onChangeNeedDnsForward" />

                </td>
                <td>
                  <n-space :vertical="false" >

                    <n-tag type="success" v-for="item in dnsForwardTo" :key="item.DnsServer">
                      {{ item.DnsServer }} : {{ item.DnsPort }}
                    </n-tag>

                  </n-space>

                </td>
              </tr>
              <tr>
                <td style="text-align: right;width: 600px;height: 60px;">{{ t('QuickOpr.form.debug-log') }}：</td>
                <td>
                  <n-switch v-model:value="consoleDebugLog" @update:value="onChangeConsoleDebugLog" />
                </td>
                <td></td>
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
import { useI18n } from 'vue-i18n'
const { t, locale } = useI18n()

import Menus from './Menus.vue';

import {
  doChangeDebugLog,
  doChangeDnsForward,
  doChangePwd,
  doClearAllDnsLog,
  doLoadOtherDnsData,
  doLoadOthersData,
  fetchDnsLogs
} from '../utils/api.ts';
import {useDialog, useMessage} from "naive-ui";
import {ref,onMounted} from "vue";

const message = useMessage()
const dialog = useDialog()

const totalDnsLogs = ref<number>(0);
const needDnsForward = ref<boolean>(true);
const consoleDebugLog = ref<boolean>(true);

const dnsForwardTo = ref<any[]>([]);


const clearDnsLogs = () => {
  console.log('清空所有DNS日志');

  dialog.warning({
    title: t('QuickOpr.msg.clear.tips'),
    content: t('QuickOpr.msg.clear.notice'),
    positiveText: t('QuickOpr.msg.clear.suc-btn'),
    onPositiveClick: () => {
      doClearAllDnsLog().then((resp) => {
        if(resp.code==0){
          queryData();
          message.info(t('QuickOpr.msg.clear.success'));
        }else{
          message.error(resp.msg);
        }
      });

    }
  });


};

const queryData = async () => {
  doLoadOtherDnsData().then((fetchResp) => {
    console.log(fetchResp);

    totalDnsLogs.value = fetchResp.CountDnsLog;
    needDnsForward.value = fetchResp.NeedDnsForward;
    consoleDebugLog.value = fetchResp.ConsoleDebugLog;
    dnsForwardTo.value = fetchResp.DnsForwardTo;

  });
}

function onChangeNeedDnsForward(value: boolean){
  console.log(value);
  needDnsForward.value = value;
  doChangeDnsForward(value).then((resp) => {
    if(resp.code==0){
      message.info(t('QuickOpr.msg.opr.success'));
    }else{
      message.error(resp.msg);
    }
    queryData();
  });

}

function onChangeConsoleDebugLog(value: boolean){
  console.log(value);
  consoleDebugLog.value = value;
  doChangeDebugLog(value).then((resp) => {
    if(resp.code==0){
      message.info(t('QuickOpr.msg.opr.success'));
    }else{
      message.error(resp.msg);

    }
    queryData();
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