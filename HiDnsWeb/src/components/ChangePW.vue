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
            {{ t('ChangePW.form.title') }}
          </n-divider>

          <n-space vertical>
            <n-table striped>
              <tbody>
              <tr>
                <td style="text-align: right;">{{ t('ChangePW.form.username') }}：</td>
                <td>
                  {{ userName }}
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;">{{ t('ChangePW.form.curPwd') }}：</td>
                <td>
                  <n-input type="password" show-password-on="mousedown" :placeholder="t('ChangePW.form.curPwd.tips')" :maxlength="32" v-model:value="curPassword" />
                </td>
              </tr>
              <tr>
                <td style="text-align: right;">{{ t('ChangePW.form.newPwd') }}：</td>
                <td>
                  <n-input type="password" show-password-on="mousedown" :placeholder="t('ChangePW.form.newPwd.tips')" :maxlength="32" v-model:value="newPassword" />
                </td>
                <td></td>
              </tr>
              <tr>
                <td style="text-align: right;">{{ t('ChangePW.form.rePwd') }}：</td>
                <td>

                  <n-input type="password" show-password-on="mousedown" :placeholder="t('ChangePW.form.rePwd.tips')" :maxlength="32" v-model:value="newPassword2" />
                </td>
              </tr>
              <tr>
                <td colspan="2" style="text-align: center;">
                  <n-button type="error" @click="changePassword">
                    {{ t('ChangePW.form.btn') }}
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
import { useI18n } from 'vue-i18n'
const { t, locale } = useI18n()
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
    message.error(t('ChangePW.msg.pwd.notmatch'));
    return;
  }

  doChangePwd(curPassword.value, newPassword.value).then((resp) => {

    if (resp.code == 0) {
      //message.success("修改成功！");
      dialog.success({
        title: t('ChangePW.msg.pwd.tips'),
        content: t('ChangePW.msg.pwd.notice'),
        positiveText: t('ChangePW.msg.pwd.suc-btn'),
        onPositiveClick: () => {

        }
      });
    } else {
      message.error(t('ChangePW.msg.opr.fail')+resp.msg);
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