<script setup>
import { onMounted, reactive, ref } from 'vue';
import { ElMessage } from 'element-plus';

import { getSystemSettings, updateSystemSettings } from '@/api/admin';
import { useSiteStore } from '@/store/site';

const site = useSiteStore();

const formRef = ref(null);
const loading = ref(false);
const saving = ref(false);

const form = reactive({
  site_title: '',
  site_subtitle: '',
  brand_mark: '',
  login_captcha: false,
  login_max_attempts: 5,
  login_max_ip_attempts: 20,
  login_lock_minutes: 15,
});

const rules = {
  site_title: [{ required: true, message: '请输入网站标题', trigger: 'blur' }],
  brand_mark: [{ max: 8, message: '品牌标识最多 8 个字符', trigger: 'blur' }],
};

async function load() {
  loading.value = true;

  try {
    const data = await getSystemSettings();
    Object.assign(form, data || {});
  } finally {
    loading.value = false;
  }
}

async function submit() {
  if (!formRef.value) return;

  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;

  saving.value = true;

  try {
    const data = await updateSystemSettings({
      site_title: form.site_title.trim(),
      site_subtitle: form.site_subtitle.trim(),
      brand_mark: form.brand_mark.trim(),
      login_captcha: form.login_captcha,
      login_max_attempts: form.login_max_attempts,
      login_max_ip_attempts: form.login_max_ip_attempts,
      login_lock_minutes: form.login_lock_minutes,
    });

    Object.assign(form, data || {});
    site.apply(data);
    ElMessage.success('系统设置已保存，新的登录安全规则立即生效');
  } finally {
    saving.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="page-card">
    <div class="page-toolbar">
      <h2 style="margin: 0; font-size: 18px">系统设置</h2>
      <el-tag type="info" effect="plain">仅管理员可见</el-tag>
      <div class="spacer"></div>
      <el-button :loading="loading" @click="load">刷新</el-button>
      <el-button type="primary" :loading="saving" @click="submit">保存设置</el-button>
    </div>

    <el-alert type="info" :closable="false" show-icon class="settings-tip"
      title="站点信息用于浏览器标题、左上角品牌区、登录页与使用教程；登录安全参数保存后立即生效。" />

    <el-form ref="formRef" v-loading="loading" :model="form" :rules="rules" label-width="160px"
      class="settings-form">
      <div class="section-title">站点信息</div>
      <div class="section-desc">修改后对当前用户立即生效，其他已登录用户刷新页面后生效。</div>

      <el-form-item label="网站标题" prop="site_title">
        <el-input v-model="form.site_title" maxlength="60" show-word-limit style="width: 360px"
          placeholder="例如：PackSubmit" />
        <span class="hint">浏览器标签页显示为「页面名称 · 网站标题」。</span>
      </el-form-item>

      <el-form-item label="系统全称" prop="site_subtitle">
        <el-input v-model="form.site_subtitle" maxlength="100" show-word-limit style="width: 460px"
          placeholder="例如：YFPOQC包装方案提交评审系统" />
        <span class="hint">显示在侧边栏品牌区与登录页标题，留空则不显示。</span>
      </el-form-item>

      <el-form-item label="品牌标识" prop="brand_mark">
        <el-input v-model="form.brand_mark" maxlength="8" show-word-limit style="width: 180px"
          placeholder="PS" />
        <span class="hint">左上角与登录页的方形标识，建议 1-4 个字符。</span>
      </el-form-item>

      <div class="section-title">登录与安全</div>
      <div class="section-desc">限制登录失败频率，降低暴力破解与撞库风险；参数对全部账号生效。</div>

      <el-form-item label="登录验证码" prop="login_captcha">
        <el-switch v-model="form.login_captcha" />
        <span class="hint">开启后登录页需输入 4 位图形验证码，验证码 5 分钟内有效且一次使用。</span>
      </el-form-item>

      <el-form-item label="账号失败上限" prop="login_max_attempts">
        <el-input-number v-model="form.login_max_attempts" :min="1" :max="100" controls-position="right"
          style="width: 160px" />
        <span class="hint">同一账号 + IP 在锁定时长内允许的失败次数。</span>
      </el-form-item>

      <el-form-item label="同 IP 失败上限" prop="login_max_ip_attempts">
        <el-input-number v-model="form.login_max_ip_attempts" :min="1" :max="1000" controls-position="right"
          style="width: 160px" />
        <span class="hint">同一 IP 在锁定时长内允许的失败次数，防止多账号轮询爆破。</span>
      </el-form-item>

      <el-form-item label="锁定时长（分钟）" prop="login_lock_minutes">
        <el-input-number v-model="form.login_lock_minutes" :min="1" :max="1440" controls-position="right"
          style="width: 160px" />
        <span class="hint">达到失败上限后需等待的时间，范围 1-1440 分钟。</span>
      </el-form-item>

      <div class="section-title">品牌预览</div>
      <div class="preview-brand">
        <span class="preview-mark">{{ form.brand_mark || 'PS' }}</span>
        <div class="preview-text">
          <b>{{ form.site_title || 'PackSubmit' }}</b>
          <small v-if="form.site_subtitle">{{ form.site_subtitle }}</small>
        </div>
      </div>
    </el-form>
  </div>
</template>

<style scoped>
.settings-tip {
  margin-bottom: 18px;
}

.settings-form {
  max-width: 860px;
}

.section-title {
  margin: 8px 0 4px;
  font-size: 15px;
  font-weight: 600;
  color: var(--ps-text);
}

.section-title:not(:first-child) {
  margin-top: 26px;
  padding-top: 18px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.section-desc {
  margin-bottom: 16px;
  color: var(--ps-muted);
  font-size: 12px;
}

.hint {
  margin-left: 12px;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
  line-height: 1.6;
}

.preview-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  max-width: 360px;
  padding: 14px 18px;
  border-radius: 10px;
  background: var(--ps-sidebar);
  color: #fff;
}

.preview-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  background: linear-gradient(135deg, #2f7ae5, #1f5fbf);
  font-size: 13px;
  font-weight: 700;
  flex: none;
}

.preview-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.preview-text b {
  font-size: 14px;
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.preview-text small {
  color: rgba(255, 255, 255, 0.6);
  font-size: 11px;
  line-height: 1.5;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
