<script setup lang="ts">
import { onMounted } from 'vue';
import { useRouter } from 'vue-router';

const basePath = import.meta.env.VITE_APP_BASE_PATH;

const router = useRouter();

//
const jwtToken = localStorage.getItem('jwtToken');
if (jwtToken && jwtToken.length > 0) {
  //console.log('jwtToken 是有效值');
  router.push(basePath+'/main');
} else {
  //console.log('jwtToken 无效或不存在');
  //router.push('/login');
  router.push({ path: basePath+'/login', replace: true });
}

onMounted(() => {
  document.title = 'HiDnsLog';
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
