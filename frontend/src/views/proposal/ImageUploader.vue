<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { ElMessage } from 'element-plus';

import { deleteAttachment, fetchAttachmentBlob, uploadAttachment } from '@/api/attachment';

const props = defineProps({
  label: { type: String, default: '图片' },
  hint: { type: String, default: '' },
  attachType: { type: String, required: true },
  attachment: { type: Object, default: null },
  proposalId: { type: String, default: '' },
  editable: { type: Boolean, default: false },
});

const emit = defineEmits(['changed', 'removed']);

const uploading = ref(false);
const previewUrl = ref('');
const previewVisible = ref(false);
const slotRef = ref(null);

const hasAttachment = computed(() => !!props.attachment);

async function loadPreview() {
  if (previewUrl.value) {
    URL.revokeObjectURL(previewUrl.value);
    previewUrl.value = '';
  }

  if (!props.attachment) return;

  try {
    previewUrl.value = await fetchAttachmentBlob(props.attachment.id, 'preview');
  } catch (e) {
    previewUrl.value = '';
  }
}

watch(() => props.attachment?.id, loadPreview, { immediate: true });

onBeforeUnmount(() => {
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value);
});

async function doUpload(options) {
  if (!props.proposalId) {
    ElMessage.warning('请先保存方案后再上传图片');
    return;
  }

  uploading.value = true;

  try {
    if (props.attachment) {
      await deleteAttachment(props.attachment.id);
      emit('removed', props.attachment);
    }

    const data = await uploadAttachment({
      file: options.file,
      proposalId: props.proposalId,
      attachType: props.attachType,
    });

    emit('changed', data.attachment);
    ElMessage.success(data.reused ? '上传成功（已复用服务器上的相同文件）' : '上传成功');
  } catch (e) {
    // 错误提示由 request 拦截器统一处理
  } finally {
    uploading.value = false;
  }
}

async function remove() {
  if (!props.attachment) return;

  await deleteAttachment(props.attachment.id);
  emit('removed', props.attachment);
  ElMessage.success('已删除');
}

function openPreview() {
  if (previewUrl.value) previewVisible.value = true;
}

function focusSlot() {
  if (props.editable) slotRef.value?.focus();
}

// 支持 Ctrl/⌘+V 粘贴截图或从文件管理器复制的图片文件
function onPaste(event) {
  if (!props.editable || uploading.value) return;

  // 已有图片时不允许粘贴替换，必须先删除
  if (hasAttachment.value) {
    ElMessage.warning('该图片位已上传，请先删除后再粘贴');
    return;
  }

  const clipboard = event.clipboardData;
  if (!clipboard) return;

  let file = null;

  for (const item of clipboard.items || []) {
    if (item.kind === 'file' && item.type.startsWith('image/')) {
      file = item.getAsFile();
      if (file) break;
    }
  }

  if (!file && clipboard.files?.length) {
    file = Array.from(clipboard.files).find((item) => item.type.startsWith('image/')) || null;
  }

  if (!file) {
    ElMessage.warning('剪贴板中没有图片');
    return;
  }

  event.preventDefault();

  const extMap = {
    'image/png': 'png',
    'image/jpeg': 'jpg',
    'image/webp': 'webp',
    'image/gif': 'gif',
    'image/bmp': 'bmp',
    'image/tiff': 'tiff',
  };
  const type = extMap[file.type] || '';

  if (!type) {
    ElMessage.warning('仅支持 png、jpg、webp、gif、bmp、tiff 格式的图片');
    return;
  }

  const named = new File([file], `粘贴图片-${Date.now()}.${type}`, { type: file.type });
  doUpload({ file: named });
}
</script>

<template>
  <div ref="slotRef" class="image-slot" :tabindex="editable ? 0 : undefined" @paste="onPaste" @click="focusSlot">
    <div class="slot-title">
      <span>{{ label }}</span>
      <el-tag v-if="hasAttachment" size="small" type="success" effect="plain">已上传</el-tag>
      <el-tag v-else size="small" type="info" effect="plain">待上传</el-tag>
    </div>

    <div class="preview" @click="openPreview">
      <img v-if="previewUrl" :src="previewUrl" :alt="label" />
      <span v-else class="muted" style="font-size: 12px">暂无图片</span>
    </div>

    <div class="slot-hint">{{ hint }}</div>

    <div v-if="editable" style="margin-top: 8px; display: flex; gap: 8px">
      <el-upload :show-file-list="false" :http-request="doUpload"
        accept=".png,.jpg,.jpeg,.webp,.gif,.bmp,.tif,.tiff" :disabled="uploading">
        <el-button size="small" :loading="uploading">{{ hasAttachment ? '重新上传' : '上传图片' }}</el-button>
      </el-upload>
      <el-button v-if="hasAttachment" size="small" type="danger" plain @click="remove">删除</el-button>
    </div>

    <div v-if="editable && !hasAttachment" class="paste-hint">
      可以使用 Ctrl/⌘+V 粘贴上传
    </div>


    <el-dialog v-model="previewVisible" :title="label" width="760px" append-to-body>
      <img v-if="previewUrl" :src="previewUrl" style="width: 100%" />
    </el-dialog>
  </div>
</template>

<style scoped>
.image-slot:focus {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
}

.paste-hint {
  margin-top: 6px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.5;
}

</style>
