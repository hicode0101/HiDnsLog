<template>

  <div class="nav-container">
    <!-- 添加 logo 图片 {{menuSelected}} -->
    <img src="@/assets/logo.png" alt="Logo" class="logo" />

    <n-menu
        v-model:value="selectedKey"
        mode="horizontal"
        :options="menuItems"
        @update:value="handleMenuSelect"
    />
  </div>

</template>

<script setup lang="ts">

import {NMenu} from "naive-ui";
import { ref} from 'vue';
import { useDialog, useMessage } from 'naive-ui';

import {getMenus, logOut} from '../utils/api.ts';

import { useRouter } from 'vue-router';
import DnsLogs from "@/components/DnsLogs.vue";

const basePath = import.meta.env.VITE_APP_BASE_PATH;

const router = useRouter();

// 菜单配置
const menuItems = getMenus();
// 当前选中菜单
const selectedKey = ref('main')

const message = useMessage()
const dialog = useDialog()

const props = defineProps<{
  menuSelected: string
}>()

selectedKey.value = props.menuSelected;
// 处理菜单选择
const handleMenuSelect = (key: string) => {
  console.log('Selected menu:', key);
  selectedKey.value = key;

  if (key === 'logout'){
    //退出登录
    logOut().then((result) => {
      console.log(result);
      window.open(basePath+'/login?r=3', '_self');
    });

    //
  }else if (key === 'dns-log'){
    router.push(basePath+'/DnsLogs');
    //
  }else if (key === 'domain-list'){
    router.push(basePath+'/DomainList');
    //
  }else if (key === 'sys-user'){
    router.push(basePath+'/SysUsers');
    //
  }else if (key === 'sys-log'){
    router.push(basePath+'/SysLogs');
    //
  }else if (key === 'server-info'){
    router.push(basePath+'/ServerInfo');
    //
  }else if (key === 'change-pw'){
    router.push(basePath+'/ChangePw');
    //
  }else if (key === 'jitang-1'){
    //router.push('/Configs');
    //
    dialog.success({
      title: '提示',
      content: '坚信有输入的地方就有漏洞！',
      positiveText: '我知道了',
      onPositiveClick: () => {
        //message.success('Got it！')
      }
    });

  }else if (key === 'jitang-2'){
    //router.push('/Configs');
    //
    dialog.success({
      title: '提示',
      content: '当你做白帽子时，请切换到“坏”人模式！',
      positiveText: '我知道了',
      onPositiveClick: () => {
        //message.success('Got it！')
      }
    });

  }else if (key === 'jitang-3'){
    //router.push('/Configs');
    //
    dialog.success({
      title: '提示',
      content: '开启你的脑洞，大胆猜想，并验证它！',
      positiveText: '我知道了',
      onPositiveClick: () => {
        //message.success('Got it！')
      }
    });

  }else if (key === 'quick-opr'){
    router.push(basePath+'/QuickOpr');
    //
  }else if (key === 'about'){
    router.push(basePath+'/About');
    //
  }else if (key === 'logs-viewer'){
    //router.push(basePath+'/LogsViewer');
    window.open(basePath+'/LogsViewer', '_blank');
    //
  }else{
    router.push(basePath+'/main');
  }

}

</script>

<style scoped>

</style>