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

import {doChangePwd, doLoadOthersData} from '../utils/api.ts';
import {useDialog, useMessage} from "naive-ui";
import {ref,onMounted} from "vue";

const message = useMessage()
const dialog = useDialog()

const apiServerVersion = ref<string>("v1.0.5");
const userName = ref<string>("");

const curPassword = ref<string>("");
const newPassword = ref<string>("");
const newPassword2 = ref<string>("");


const queryData = async () => {
  doLoadOthersData().then((fetchResp) => {
    console.log(fetchResp);

    apiServerVersion.value = fetchResp.ApiServerVersion;
    userName.value = fetchResp.UserName;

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


</style>