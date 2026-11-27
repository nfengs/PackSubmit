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
  attach_type: '',
  project_model: '',
  part_no: '',
  part_name: '',
  supplier_name: '',
  file_name: '',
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
      attach_type: query.attach_type || undefined,
      project_model: query.project_model || undefined,
      part_no: query.part_no || undefined,
      part_name: query.part_name || undefined,
      supplier_name: query.supplier_name || undefined,
      file_name: query.file_name || undefined,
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

function reset() {
  query.attach_type = '';
  query.project_model = '';
  query.part_no = '';
  query.part_name = '';
  query.supplier_name = '';
  query.file_name = '';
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
      <el-button @click="reset">重置</el-button>
      <el-button type="primary" @click="search">查询</el-button>
    </div>

    <div class="filters">
      <el-select v-model="query.attach_type" placeholder="图片分类" clearable style="width: 150px" @change="search">
        <el-option v-for="item in categories" :key="item.value" :label="item.label" :value="item.value" />
      </el-select>
      <el-input v-model="query.project_model" placeholder="项目车型" clearable
        @keyup.enter="search" />
      <el-input v-model="query.part_no" placeholder="零件号" clearable @keyup.enter="search" />
      <el-input v-model="query.part_name" placeholder="零件名称" clearable @keyup.enter="search" />
      <el-input v-model="query.supplier_name" placeholder="供应商" clearable class="supplier-filter"
        @keyup.enter="search" />
      <el-input v-model="query.file_name" placeholder="文件名" clearable class="file-filter"
        @keyup.enter="search" />
    </div>

    <div v-loading="loading" class="image-grid">
      <div v-for="row in rows" :key="row.id" class="image-card">
        <div class="cover" @click="openPreview(row)">
          <el-image v-if="thumbs[row.id]" :src="thumbs[row.id]" fit="cover" />
          <span v-else-if="thumbLoading[row.id]" class="thumb-tip">加载中</span>
          <span v-else class="thumb-tip">无文件</span>
          <span class="category">{{ row.attach_type_label }}</span>
        </div>

        <div class="card-body">
          <div class="file-name" :title="row.file_name">{{ row.file_name }}</div>

          <div class="meta-grid">
            <div><span>项目车型</span><b>{{ row.project_model || '-' }}</b></div>
            <div><span>零件号</span><b>{{ row.part_no || '-' }}</b></div>
            <div><span>零件名称</span><b>{{ row.part_name || '-' }}</b></div>
            <div><span>供应商</span><b>{{ row.supplier_name || '-' }}</b></div>
          </div>

          <div class="card-foot">
            <span>引用 {{ row.usage_count || 1 }} 次 · {{ formatSize(row.file_size) }}</span>
            <span>{{ formatDateTime(row.created_at) }}</span>
          </div>

          <div class="card-actions">
            <el-button link type="primary" :disabled="!thumbs[row.id]" @click="openPreview(row)">预览</el-button>
            <el-button link type="primary" @click="download(row)">下载</el-button>
          </div>
        </div>
      </div>

      <el-empty v-if="!loading && !rows.length" description="暂无图片" class="empty-grid" />
    </div>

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
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 16px;
}

.filters .el-input {
  width: 160px;
}

.filters .supplier-filter {
  width: 190px;
}

.filters .file-filter {
  width: 220px;
}

.image-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
  min-height: 120px;
}

.image-card {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: #fff;
  transition: box-shadow 0.2s ease, transform 0.2s ease;
}

.image-card:hover {
  box-shadow: 0 6px 18px rgba(30, 60, 100, 0.1);
  transform: translateY(-2px);
}

.cover {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 162px;
  background: #f4f7fb;
  cursor: pointer;
  overflow: hidden;
}

.cover .el-image {
  width: 100%;
  height: 100%;
}

.category {
  position: absolute;
  top: 10px;
  left: 10px;
  padding: 2px 8px;
  border-radius: 4px;
  background: rgba(16, 35, 63, 0.65);
  color: #fff;
  font-size: 12px;
  line-height: 1.5;
}

.card-body {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 10px;
  padding: 12px 14px;
}

.file-name {
  display: -webkit-box;
  overflow: hidden;
  color: var(--el-text-color-primary);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.5;
  word-break: break-all;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.meta-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px 12px;
  font-size: 12px;
}

.meta-grid div {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.meta-grid span {
  color: var(--el-text-color-secondary);
}

.meta-grid b {
  overflow: hidden;
  color: var(--el-text-color-regular);
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-foot {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 4px 8px;
  padding-top: 8px;
  border-top: 1px solid var(--el-border-color-lighter);
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.card-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: auto;
}

.thumb-tip {
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.empty-grid {
  grid-column: 1 / -1;
}
</style>
