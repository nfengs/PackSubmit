<script setup>
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue';

import { getImageLibrary } from '@/api/admin';
import { downloadAttachment, fetchAttachmentBlob } from '@/api/attachment';
import { formatDateTime, formatSize } from '@/utils/format';

const loading = ref(false);
const rows = ref([]);
const total = ref(0);
const thumbs = ref({});
const thumbLoading = ref({});
const previewVisible = ref(false);
const previewUrl = ref('');
const previewTitle = ref('');

const categories = [
  { label: '全部', value: '' },
  { label: '零件图片', value: 'part' },
  { label: '内部排列', value: 'inner' },
  { label: '整体包装', value: 'final' },
  { label: '包装图片', value: 'packaging' },
];

const query = reactive({
  page: 1,
  page_size: 20,
  keyword: '',
  attach_type: '',
});

function clearThumbs() {
  Object.values(thumbs.value).forEach((url) => {
    if (url) URL.revokeObjectURL(url);
  });

  thumbs.value = {};
  thumbLoading.value = {};
}

async function loadThumb(row) {
  thumbLoading.value = { ...thumbLoading.value, [row.id]: true };

  try {
    const url = await fetchAttachmentBlob(row.id, 'preview');
    thumbs.value = { ...thumbs.value, [row.id]: url };
  } catch (e) {
    thumbs.value = { ...thumbs.value, [row.id]: '' };
  } finally {
    thumbLoading.value = { ...thumbLoading.value, [row.id]: false };
  }
}

async function load() {
  loading.value = true;
  clearThumbs();

  try {
    const data = await getImageLibrary({
      page: query.page,
      page_size: query.page_size,
      keyword: query.keyword || undefined,
      attach_type: query.attach_type || undefined,
    });

    rows.value = data.list || [];
    total.value = data.total || 0;
    rows.value.forEach(loadThumb);
  } finally {
    loading.value = false;
  }
}

function search() {
  query.page = 1;
  load();
}

function changeCategory() {
  query.page = 1;
  load();
}

function openPreview(row) {
  if (!thumbs.value[row.id]) return;
  previewUrl.value = thumbs.value[row.id];
  previewTitle.value = row.file_name;
  previewVisible.value = true;
}

function download(row) {
  downloadAttachment(row.id, row.file_name);
}

onMounted(load);
onBeforeUnmount(clearThumbs);
</script>

<template>
  <div class="page-card">
    <div class="page-toolbar">
      <h2 style="margin: 0; font-size: 18px">图片库</h2>
      <el-tag type="info" effect="plain">仅管理员可见</el-tag>
      <div class="spacer"></div>
      <el-input v-model="query.keyword" placeholder="文件名 / 项目车型 / 零件号 / 零件名称" clearable
        style="width: 300px" @keyup.enter="search" @clear="search" />
      <el-button type="primary" @click="search">查询</el-button>
    </div>

    <el-radio-group v-model="query.attach_type" style="margin-bottom: 14px" @change="changeCategory">
      <el-radio-button v-for="item in categories" :key="item.value" :value="item.value">
        {{ item.label }}
      </el-radio-button>
    </el-radio-group>

    <el-table :data="rows" v-loading="loading" size="small">
      <el-table-column label="图片" width="112">
        <template #default="{ row }">
          <div class="thumb" @click="openPreview(row)">
            <el-image v-if="thumbs[row.id]" :src="thumbs[row.id]" fit="cover" />
            <span v-else-if="thumbLoading[row.id]" class="thumb-tip">加载中</span>
            <span v-else class="thumb-tip">无文件</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="file_name" label="文件名" min-width="280" show-overflow-tooltip />
      <el-table-column prop="attach_type_label" label="分类" width="100" />
      <el-table-column prop="project_model" label="项目车型" width="140" show-overflow-tooltip />
      <el-table-column prop="part_no" label="零件号" width="130" show-overflow-tooltip />
      <el-table-column prop="part_name" label="零件名称" min-width="150" show-overflow-tooltip />
      <el-table-column prop="supplier_name" label="供应商" width="150" show-overflow-tooltip />
      <el-table-column label="引用次数" width="90">
        <template #default="{ row }">{{ row.usage_count || 1 }}</template>
      </el-table-column>
      <el-table-column label="大小" width="90">
        <template #default="{ row }">{{ formatSize(row.file_size) }}</template>
      </el-table-column>
      <el-table-column label="上传时间" width="170">
        <template #default="{ row }">{{ formatDateTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="120" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" :disabled="!thumbs[row.id]" @click="openPreview(row)">预览</el-button>
          <el-button link type="primary" @click="download(row)">下载</el-button>
        </template>
      </el-table-column>
      <template #empty>
        <div class="empty">暂无图片</div>
      </template>
    </el-table>

    <div style="display: flex; justify-content: flex-end; margin-top: 14px">
      <el-pagination v-model:current-page="query.page" v-model:page-size="query.page_size"
        :page-sizes="[20, 50, 100]" :total="total" layout="total, sizes, prev, pager, next" background
        @current-change="load" @size-change="search" />
    </div>

    <el-dialog v-model="previewVisible" :title="previewTitle" width="760px" append-to-body>
      <img v-if="previewUrl" :src="previewUrl" style="width: 100%" />
    </el-dialog>
  </div>
</template>

<style scoped>
.thumb {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 84px;
  height: 56px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  background: #f7f9fc;
  cursor: pointer;
  overflow: hidden;
}

.thumb .el-image {
  width: 100%;
  height: 100%;
}

.thumb-tip {
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.empty {
  padding: 24px 0;
  color: var(--el-text-color-placeholder);
}
</style>
