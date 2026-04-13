<template>
    <div class="login-container">
      <div class="login-box">
        <!-- 添加 logo 图标 -->
        <img src="@/assets/logo.png" alt="Logo" class="login-logo">

        <h2>{{ t('Login.title') }}</h2>
        <form @submit.prevent="login">
          <div class="form-group">
            <label for="username">{{ t('Login.username') }}:</label>
            <input
              type="text"
              id="username"
              v-model="formData.username"
              :class="{ 'is-invalid': usernameError }"
            />
            <div v-if="usernameError" class="invalid-feedback">{{ usernameError }}</div>
          </div>
          <div class="form-group">
            <label for="password">{{ t('Login.password') }}:</label>
            <input
              type="password"
              id="password"
              v-model="formData.password"
              :class="{ 'is-invalid': passwordError }"
            />
            <div v-if="passwordError" class="invalid-feedback">{{ passwordError }}</div>
          </div>
          <div class="form-group">

          <button type="submit" :disabled="isSubmitting">{{ t('Login.loginbtn') }}</button>
          </div>
          <div class="form-group">
            <n-select
                v-model:value="selectedLocale"
                :options="localeOptions"
                style="width: 160px;"
                placeholder="Select Language"
                @update:value="handleLocaleChange"
            />
          </div>
        </form>
      </div>
    </div>
  </template>
  
  <script setup lang="ts">
  import {onMounted, ref, watch} from 'vue';
  import { useRouter } from 'vue-router';
  import {authLogin} from '../utils/api.ts';

  import { useI18n } from 'vue-i18n'
  const { t, locale } = useI18n()

  const router = useRouter();

  const basePath = import.meta.env.VITE_APP_BASE_PATH;


  const localeOptions = [
    { label: '中文', value: 'zh-CN' },
    { label: 'English', value: 'en-US' },
  ];

  // 响应式绑定选中的语言
  const selectedLocale = ref<string>('');

  // 关键：获取浏览器语言
  const getBrowserLang = () => {
    const lang = navigator.language || 'zh-CN'
    return lang.startsWith('zh') ? 'zh-CN' : 'en-US'
  }


  const handleLocaleChange = (newLocale: 'zh-CN' | 'en-US') => {
    if (!newLocale) return;
    locale.value = newLocale;
    localStorage.setItem('uilang', newLocale);
    selectedLocale.value = newLocale;
  }

  // 表单数据
  const formData = ref({
    username: '',
    password: ''
  });
  
  // 用户名错误信息
  const usernameError = ref('');
  // 密码错误信息
  const passwordError = ref('');
  // 提交状态
  const isSubmitting = ref(false);
  
  // 验证用户名
  const validateUsername = () => {
    if (formData.value.username.trim() === '') {
      usernameError.value = t('Login.err.username');
      return false;
    }
    usernameError.value = '';
    return true;
  };
  
  // 验证密码
  const validatePassword = () => {
    if (formData.value.password.trim() === '') {
      passwordError.value = t('Login.err.password');
      return false;
    }
    passwordError.value = '';
    return true;
  };
  
  // 登录方法

  const login = async () => {
    isSubmitting.value = true;
    if (!validateUsername() ||!validatePassword()) {
      isSubmitting.value = false;
      return;
    }


    const result = await authLogin(formData.value.username.trim(),formData.value.password.trim());
    console.log(result);
    if(result.code == 0){
      // 登录成功，跳转到首页
      console.log('登录成功，跳转到首页');
      router.push(basePath+'/main');
      //window.open('https://www.baidu.com', '_blank');
    }else{
      // 登录失败，显示错误信息
      passwordError.value = result.msg;
    }

    // 这里可以添加实际调用登录 API 的逻辑，假设是一个模拟的异步操作
    //await new Promise((resolve) => setTimeout(resolve, 1500));
    console.log('登录请求', formData.value);
    isSubmitting.value = false;



  };
  
  // 监听表单数据变化，清除错误信息
  watch(
    () => formData.value,
    () => {
      usernameError.value = '';
      passwordError.value = '';
    },
    { deep: true }
  );

  onMounted(() => {
    selectedLocale.value = locale.value;

  });

  </script>
  
  <style scoped>
  .login-container {
    display: flex;
    justify-content: center;
    align-items: center;
    min-height: 100vh;
    background-color: #f4f4f4;
    min-width: 1000px;
  }
  
  .login-box {
    background-color: white;
    padding: 30px;
    border-radius: 5px;
    box-shadow: 0 0 10px rgba(0, 0, 0, 0.1);
    width: 350px;
  }
  
  h2 {
    text-align: center;
    margin-bottom: 20px;
  }
  
  .form-group {
    margin-bottom: 20px;
  }
  
  label {
    display: block;
    margin-bottom: 5px;
    font-weight: bold;
  }
  
  input {
    width: 100%;
    padding: 10px;
    border: 1px solid #ccc;
    border-radius: 3px;
  }
  
  input.is-invalid {
    border-color: #dc3545;
  }
  
  .invalid-feedback {
    color: #dc3545;
    font-size: 12px;
  }
  
  button {
    width: 100%;
    padding: 12px;
    background-color: #007bff;
    color: white;
    border: none;
    border-radius: 3px;
    cursor: pointer;
  }
  
  button:disabled {
    background-color: #ccc;
    cursor: not-allowed;
  }

  /* logo 图片样式 */
  .login-logo {
    display: block;
    margin: 0 auto 20px;
  }
  </style>