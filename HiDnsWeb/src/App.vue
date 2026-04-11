<script setup lang="ts">
import { onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { useI18n } from 'vue-i18n'

const { t, locale } = useI18n()

const basePath = import.meta.env.VITE_APP_BASE_PATH;

const router = useRouter();

//
const jwtToken = localStorage.getItem('jwtToken');
if (jwtToken && jwtToken.length > 0) {
  //console.log('jwtToken 是有效值');

  const currentPath = router.currentRoute.value.path
  console.log(router.currentRoute)
  //console.log(currentPath)

  //如果执行这个，任何页面只要F5刷新，都会回到下面页面
  //router.push(basePath+'/main');

} else {
  //console.log('jwtToken 无效或不存在');
  //router.push('/login');
  router.push({ path: basePath+'/login', replace: true });
}

onMounted(() => {
  //document.title = 'HiDnsLog';
  document.title = t('AppName');
  console.log('cur lang：', locale.value)
});

</script>

<template>
  <n-config-provider>
    <n-message-provider placement="bottom-right">
      <n-dialog-provider>
        <router-view></router-view>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>

</template>

<style scoped>
#app{
    display:block;
}
</style>
