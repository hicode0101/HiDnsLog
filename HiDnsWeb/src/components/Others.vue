<template>
  <div class="container">
    <n-layout>
      <!-- 顶部导航栏 -->
      <n-layout-header bordered position="absolute" class="header">
        <Menus menuSelected="others"/>
      </n-layout-header>

      <!-- 内容区域 -->
      <n-layout-content class="content">
        <div class="main-content">

          <n-divider title-placement="left">
            数据功能
          </n-divider>

          <n-space vertical>
            <n-table striped>
              <tbody>
              <tr>
                <td style="text-align: right;">后端服务版本：</td>
                <td>
                  {{ apiServerVersion }}
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;">当前DNS日志数：</td>
                <td>
                  {{ totalDnsLogs }}
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;">清理所有DNS日志：</td>
                <td>
                  <n-button type="error" @click="clearDnsLogs">
                    清空所有日志
                  </n-button>
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;">转发DNS给上游服务器：</td>
                <td>
                  <n-switch v-model:value="needDnsForward" @update:value="onChangeNeedDnsForward" />
                </td>
                <td></td>
              </tr>


              </tbody>
            </n-table>
          </n-space>

          <n-divider title-placement="left">
            用户密码修改
          </n-divider>

          <n-space vertical>
            <n-table striped>
              <tbody>
              <tr>
                <td style="text-align: right;">当前用户：</td>
                <td>
                  {{ userName }}
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;">原密码：</td>
                <td>
                  <n-input type="password" show-password-on="mousedown" placeholder="请输入原密码" :maxlength="32" v-model:value="curPassword" />
                </td>
              </tr>
              <tr>
                <td style="text-align: right;">新密码：</td>
                <td>
                  <n-input type="password" show-password-on="mousedown" placeholder="请输入新的密码" :maxlength="32" v-model:value="newPassword" />
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;">确认新密码：</td>
                <td>

                  <n-input type="password" show-password-on="mousedown" placeholder="请再次输入新的密码" :maxlength="32" v-model:value="newPassword2" />
                </td>
              </tr>
              <tr>
                <td colspan="2" style="text-align: center;">
                  <n-button type="error" @click="changePassword">
                    修改密码
                  </n-button>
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
import Menus from './Menus.vue';

import {doChangeDnsForward, doChangePwd, doClearAllDnsLog, doLoadOthersData, fetchDnsLogs} from '../utils/api.ts';
import {useDialog, useMessage} from "naive-ui";
import {ref,onMounted} from "vue";

const message = useMessage()
const dialog = useDialog()

const apiServerVersion = ref<string>("v1.0.5");
const userName = ref<string>("");
const totalDnsLogs = ref<number>(0);
const needDnsForward = ref<boolean>(true);

const curPassword = ref<string>("");
const newPassword = ref<string>("");
const newPassword2 = ref<string>("");

const clearDnsLogs = () => {
  console.log('清空所有DNS日志');

  dialog.warning({
    title: '提示',
    content: '您确定要清空所有DNS的请求日志吗？',
    positiveText: '确定',
    onPositiveClick: () => {
      doClearAllDnsLog().then((resp) => {
        if(resp.result){
          queryData();
          message.info("清除成功！");
        }else{
          message.error("清除失败！");
        }
      });

    }
  });


};

const queryData = async () => {
  doLoadOthersData().then((fetchResp) => {
    console.log(fetchResp);

    apiServerVersion.value = fetchResp.ApiServerVersion;
    userName.value = fetchResp.UserName;
    totalDnsLogs.value = fetchResp.CountDnsLog;
    needDnsForward.value = fetchResp.NeedDnsForward;

  });
}

function onChangeNeedDnsForward(value: boolean){
  console.log(value);
  needDnsForward.value = value;
  doChangeDnsForward(value).then((resp) => {
    if(resp.code==0){
      message.info("操作成功！");
    }else{
      message.error("操作失败！");
    }
  });

}

const changePassword = () => {
  console.log('修改密码');

  if (newPassword.value != newPassword2.value) {
    message.error("两次输入的密码不一致！");
    return;
  }

  doChangePwd(curPassword.value, newPassword.value).then((resp) => {

    if (resp.code == 0) {
      //message.success("修改成功！");
      dialog.success({
        title: '提示',
        content: '密码修改成功！',
        positiveText: '确定',
        onPositiveClick: () => {

        }
      });
    } else {
      message.error("修改失败："+resp.msg);
    }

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