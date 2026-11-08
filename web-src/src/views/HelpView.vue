<script setup lang="ts">
// 帮助页：DNS 解析验证命令速查（示例统一用 example.com）。
// 命令为通用内容不进 i18n，仅标题与说明文案走多语言
import { NAlert, NCard } from 'naive-ui'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<template>
  <n-card :title="t('help.title')" class="page-card">
    <!-- 随机子域名绕过强制缓存：置于最前（强缓存机房下的核心测试技巧） -->
    <n-card embedded :title="t('help.bypassTitle')" class="section-card">
      <p class="block-desc">{{ t('help.bypassDesc') }}</p>
      <pre class="cmd">dR71.test.example.com
uCj7.test.example.com
8amI.test.example.com
prVh.test.example.com</pre>
      <p class="block-desc tail">{{ t('help.bypassTail') }}</p>
    </n-card>

    <!-- TTL 说明：对应「域名解析」新增/编辑弹窗的 TTL 输入项 -->
    <n-card embedded :title="t('help.ttlTitle')" class="section-card">
      <ul class="ttl-list">
        <li>{{ t('domainList.ttlHelpUnit') }}</li>
        <li>{{ t('domainList.ttlHelpRange') }}</li>
        <li>{{ t('domainList.ttlHelpZero') }}</li>
        <li>{{ t('domainList.ttlHelpForceCache') }}</li>
      </ul>
    </n-card>

    <!-- 多目标轮询与 DNS 重绑定：对应「域名解析」多目标 + TTL 0 的组合用法 -->
    <n-card embedded :title="t('help.rebindTitle')" class="section-card">
      <p class="block-desc">{{ t('help.rebindDesc') }}</p>

      <h4 class="group-title">{{ t('help.rebindCfgTitle') }}</h4>
      <pre class="cmd">rebind.example.com
  Type   : A
  TTL    : 0
  Targets:
    1.1.1.1
    2.2.2.2
    3.3.3.3
    4.4.4.4</pre>

      <h4 class="group-title">{{ t('help.rebindQueryTitle') }}</h4>
      <pre class="cmd">query #1  rebind.example.com  ->  1.1.1.1
query #2  rebind.example.com  ->  2.2.2.2
query #3  rebind.example.com  ->  3.3.3.3
query #4  rebind.example.com  ->  4.4.4.4
query #5  rebind.example.com  ->  1.1.1.1
...  (round-robin, in order)</pre>

      <h4 class="group-title">{{ t('help.rebindDupTitle') }}</h4>
      <p class="block-desc">{{ t('help.rebindDupDesc') }}</p>
      <pre class="cmd">1.1.1.1
1.1.1.1
2.2.2.2
2.2.2.2
3.3.3.3
3.3.3.3
4.4.4.4
4.4.4.4</pre>

      <h4 class="group-title">{{ t('help.rebindCacheTitle') }}</h4>
      <p class="block-desc">{{ t('help.rebindCacheDesc') }}</p>
      <pre class="cmd">round 1:  dR71.rebind.example.com
            resolve #1  ->  1.1.1.1
            resolve #2  ->  2.2.2.2
round 2:  uCj7.rebind.example.com
            resolve #1  ->  1.1.1.1
            resolve #2  ->  2.2.2.2
round 3:  8amI.rebind.example.com ...
</pre>

      <ul class="ttl-list">
        <li>{{ t('help.rebindTipTtl') }}</li>
        <li>{{ t('help.rebindTipFlow') }}</li>
        <li>{{ t('help.rebindTipLog') }}</li>
        <li>{{ t('help.rebindTipResolver') }}</li>
        <li>{{ t('help.rebindTipRandom') }}</li>
      </ul>
    </n-card>

    <p class="desc">{{ t('help.intro') }}</p>

    <!-- Linux / macOS：dig -->
    <n-card embedded :title="t('help.linuxTitle')" class="section-card">
      <h4 class="group-title">{{ t('help.nsTitle') }}</h4>
      <pre class="cmd">dig -t ns example.com</pre>

      <h4 class="group-title">{{ t('help.queryTitle') }}</h4>
      <pre class="cmd">dig a t.example.com
dig -t a t.example.com</pre>

      <h4 class="group-title">{{ t('help.assignTitle') }}</h4>
      <pre class="cmd">dig @127.0.0.1 t.example.com
dig @8.8.8.8 t.example.com
dig @你部署的服务器IP t.example.com
dig @你部署的服务器IP -p 端口号 a t.example.com</pre>

      <h4 class="group-title">{{ t('help.dnssecTitle') }}</h4>
      <pre class="cmd">dig t.example.com +dnssec
dig @8.8.8.8 -p 53 a t.example.com +dnssec
dig @你部署的服务器IP -p 端口号 a t.example.com +dnssec
      </pre>
    </n-card>

    <!-- Windows：nslookup -->
    <n-card embedded :title="t('help.winTitle')" class="section-card">
      <h4 class="group-title">{{ t('help.nsTitle') }}</h4>
      <pre class="cmd">nslookup -type=NS example.com</pre>

      <h4 class="group-title">{{ t('help.cnameTitle') }}</h4>
      <pre class="cmd">nslookup -type=cname c.example.com</pre>

      <h4 class="group-title">{{ t('help.queryTitle') }}</h4>
      <pre class="cmd">nslookup t.example.com
nslookup -type=a t.example.com</pre>

      <h4 class="group-title">{{ t('help.assignTitle') }}</h4>
      <pre class="cmd">nslookup t.example.com 8.8.8.8
nslookup t.example.com 你部署的服务器IP
nslookup t.example.com a.iana-servers.net
nslookup -debug t.example.com 127.0.0.1
nslookup -debug -type=a t.example.com 127.0.0.1</pre>
    </n-card>


    <n-alert type="warning" :show-icon="true" class="replace-tip">
      <span class="replace-tip-text">
        {{ t('help.localTip') }}
      </span>
    </n-alert>
  </n-card>
</template>

<style scoped>
.page-card {
  border-radius: 8px;
}

.desc {
  color: #555;
  line-height: 1.7;
  margin: 0 0 16px;
}

/* 特别提示：红色告警加粗，确保第一眼看到 */
.replace-tip {
  margin-bottom: 16px;
}

.replace-tip-text {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.7;
}

.section-card {
  border-radius: 8px;
  margin-bottom: 16px;
}

/* TTL 说明列表：与页面文案同色系，行距放宽便于阅读 */
.ttl-list {
  margin: 0;
  padding-left: 18px;
  line-height: 2;
  color: #555;
}

/* 小节内说明段落 */
.block-desc {
  color: #555;
  line-height: 1.7;
  margin: 0 0 8px;
}

.block-desc.tail {
  margin: 8px 0 0;
}

.group-title {
  margin: 12px 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: #4caf50;
}

.group-title:first-child {
  margin-top: 0;
}

/* 命令块：等宽字体 + 浅灰底，横向滚动避免长命令折行 */
.cmd {
  background: #f6f8fa;
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  padding: 10px 14px;
  font-family: Consolas, Monaco, 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.8;
  overflow-x: auto;
  margin: 0;
}

.tip {
  color: #999;
  font-size: 12px;
  line-height: 1.8;
  margin: 0;
}
</style>
