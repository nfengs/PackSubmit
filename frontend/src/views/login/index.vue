<script setup>
import { computed, onMounted, reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import { Lock, User } from '@element-plus/icons-vue';

import { getCaptcha } from '@/api/auth';
import { useSiteStore } from '@/store/site';
import { useUserStore } from '@/store/user';

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const site = useSiteStore();

const formRef = ref(null);
const loading = ref(false);
const captchaLoading = ref(false);
const captcha = reactive({ id: '', image: '' });

const form = reactive({
  username: '',
  password: '',
  captcha_code: '',
});

const rules = computed(() => {
  const base = {
    username: [{ required: true, message: '请输入登录账号', trigger: 'blur' }],
    password: [{ required: true, message: '请输入登录密码', trigger: 'blur' }],
  };

  if (site.captchaEnabled) {
    base.captcha_code = [{ required: true, message: '请输入验证码', trigger: 'blur' }];
  }

  return base;
});

async function loadCaptcha() {
  if (!site.captchaEnabled) return;

  captchaLoading.value = true;

  try {
    const data = await getCaptcha();
    captcha.id = data?.captcha_id || '';
    captcha.image = data?.image || '';
  } catch (e) {
    captcha.id = '';
    captcha.image = '';
  } finally {
    captchaLoading.value = false;
    form.captcha_code = '';
  }
}

async function submit() {
  if (!formRef.value) return;

  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  loading.value = true;

  try {
    const payload = { username: form.username.trim(), password: form.password };
    if (site.captchaEnabled) {
      payload.captcha_id = captcha.id;
      payload.captcha_code = form.captcha_code.trim();
    }

    await userStore.login(payload);
    ElMessage.success('登录成功');
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard';
    router.replace(redirect);
  } catch (e) {
    if (site.captchaEnabled) {
      loadCaptcha();
    } else if (String(e?.message || '').includes('验证码')) {
      // 设置缓存过期时（例如管理员刚开启验证码）重新拉取并展示验证码
      await site.load(true);
      loadCaptcha();
    }
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  await site.load(true);
  loadCaptcha();
});
</script>

<template>
  <div class="login-page">
    <div class="panel">
      <aside class="intro">
        <div class="logo">{{ site.brandMark }}</div>
        <h1>{{ site.subtitle || site.title }}</h1>
        <p>受控建单 · 在线填报 · 严格评审 · 全程留痕 · 变更可追溯</p>
        <ul>
          <li>供应商只需填报，方案草稿由零件号清单自动生成</li>
          <li>四类包装图片在线管理，一键导出标准包装确认单</li>
          <li>归档方案发起变更，新旧两版并存互不覆盖</li>
        </ul>
      </aside>

      <div class="form-wrap">
        <h2>账号登录</h2>

        <el-form ref="formRef" :model="form" :rules="rules" label-position="top"
          :validate-on-rule-change="false" @keyup.enter="submit">
          <el-form-item label="登录账号" prop="username">
            <el-input v-model="form.username" size="large" placeholder="请输入账号" :prefix-icon="User" />
          </el-form-item>
          <el-form-item label="登录密码" prop="password">
            <el-input v-model="form.password" size="large" type="password" show-password
              placeholder="请输入密码" :prefix-icon="Lock" />
          </el-form-item>
          <el-form-item v-if="site.captchaEnabled" label="登录验证码" prop="captcha_code">
            <div class="captcha-row">
              <el-input v-model="form.captcha_code" size="large" maxlength="6"
                placeholder="请输入右侧验证码" autocomplete="off" />
              <button type="button" class="captcha-image" title="点击刷新验证码" @click="loadCaptcha">
                <img v-if="captcha.image" :src="captcha.image" alt="登录验证码" />
                <span v-else>{{ captchaLoading ? '加载中' : '点击刷新' }}</span>
              </button>
            </div>
          </el-form-item>
          <el-button type="primary" size="large" class="submit" :loading="loading" @click="submit">
            登 录
          </el-button>
        </el-form>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: radial-gradient(circle at 20% 20%, #1b3b66, #0b1a2e 60%);
  padding: 24px;
}

.panel {
  width: 980px;
  max-width: 100%;
  min-height: 520px;
  display: grid;
  grid-template-columns: 1.05fr 1fr;
  background: #fff;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 30px 60px rgba(4, 15, 32, 0.4);
}

.intro {
  background: linear-gradient(150deg, #10233f, #1c3f70);
  color: #fff;
  padding: 48px 40px;
}

.logo {
  width: 46px;
  height: 46px;
  border-radius: 12px;
  background: linear-gradient(135deg, #2f7ae5, #1f5fbf);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  margin-bottom: 28px;
}

.intro h1 {
  font-size: 24px;
  margin: 0 0 12px;
}

.intro p {
  color: rgba(255, 255, 255, 0.72);
  line-height: 1.7;
  margin: 0 0 26px;
}

.intro ul {
  margin: 0;
  padding-left: 18px;
  color: rgba(255, 255, 255, 0.82);
  line-height: 2;
  font-size: 13px;
}

.form-wrap {
  padding: 56px 48px;
}

.form-wrap h2 {
  margin: 0 0 24px;
  font-size: 22px;
}

.submit {
  width: 100%;
  margin-top: 8px;
}

.captcha-row {
  display: flex;
  gap: 10px;
  width: 100%;
}

.captcha-row .el-input {
  flex: 1;
}

.captcha-image {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 124px;
  height: 40px;
  padding: 0;
  border: 1px solid var(--el-border-color);
  border-radius: 6px;
  background: #f6f8fc;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
  cursor: pointer;
  overflow: hidden;
}

.captcha-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

@media (max-width: 860px) {
  .panel {
    grid-template-columns: 1fr;
  }

  .intro {
    display: none;
  }
}
</style>
