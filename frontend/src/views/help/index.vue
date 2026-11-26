<script setup>
import versionInfo from '@/version.json';

const shots = {
  login: '/tutorial/01-login.png',
  dashboard: '/tutorial/02-dashboard.png',
  proposals: '/tutorial/03-proposals.png',
  detail: '/tutorial/04-detail.png',
  editBasic: '/tutorial/05-edit-basic.png',
  editPackaging: '/tutorial/06-edit-packaging.png',
  editImages: '/tutorial/07-edit-images.png',
  report: '/tutorial/08-report.png',
  masterdata: '/tutorial/09-masterdata.png',
};

const toc = [
  { id: 'login', title: '1. 登录系统' },
  { id: 'dashboard', title: '2. 工作台' },
  { id: 'list', title: '3. 包装方案列表' },
  { id: 'detail', title: '4. 方案详情' },
  { id: 'edit', title: '5. 编辑方案' },
  { id: 'review', title: '6. 评审方案' },
  { id: 'archive', title: '7. 归档与变更' },
  { id: 'export', title: '8. 导出 Excel' },
  { id: 'report', title: '9. 全量详细方案' },
  { id: 'masterdata', title: '10. 主数据维护' },
  { id: 'faq', title: '11. 常见问题' },
];
</script>

<template>
  <div class="tutorial-page">
    <div class="tutorial-hero">
      <div>
        <h2>PackSubmit 使用教程</h2>
        <p>从登录、填报、评审到归档与导出，按角色说明每一步操作。</p>
      </div>
      <el-tag type="info" effect="plain">前端 v{{ versionInfo.version }}</el-tag>
    </div>

    <el-alert type="info" :closable="false" show-icon class="tutorial-tip"
      title="建议先阅读「编辑方案」章节：供应商填报的必填项、图片上传和提交校验都在这里。" />

    <div class="tutorial-layout">
      <aside class="toc">
        <div class="toc-title">目录</div>
        <a v-for="item in toc" :key="item.id" :href="`#${item.id}`">{{ item.title }}</a>
      </aside>

      <div class="tutorial-content">
        <section id="login" class="tutorial-section">
          <h3>1. 登录系统</h3>
          <ol class="steps">
            <li>浏览器打开 <code>https://package.msign.cn</code>。</li>
            <li>输入管理员分配的 <b>登录账号</b> 和 <b>登录密码</b>，点击「登录」。</li>
            <li>登录后默认进入「工作台」；如需修改密码，点击右上角用户名 →「修改密码」。</li>
            <li>忘记密码请联系管理员重置；连续输错会触发登录限流。</li>
          </ol>
          <figure>
            <el-image :src="shots.login" :preview-src-list="[shots.login]" fit="contain" class="shot" />
            <figcaption>图 1：登录页，使用管理员分配的账号登录</figcaption>
          </figure>
        </section>

        <section id="dashboard" class="tutorial-section">
          <h3>2. 工作台</h3>
          <ol class="steps">
            <li>顶部统计卡展示草稿、待评审、评审通过、已归档、已作废和方案总数。</li>
            <li>点击统计卡可跳转到对应状态的方案列表。</li>
            <li>下方「最近方案」列出最近更新的记录，点击「查看全部」进入完整列表。</li>
          </ol>
          <figure>
            <el-image :src="shots.dashboard" :preview-src-list="[shots.dashboard]" fit="contain" class="shot" />
            <figcaption>图 2：工作台统计与最近方案</figcaption>
          </figure>
        </section>

        <section id="list" class="tutorial-section">
          <h3>3. 包装方案列表</h3>
          <ol class="steps">
            <li>左侧导航点击「包装方案」进入列表。</li>
            <li>支持按关键词（方案编号 / 零件名称 / 零件号）、零件号模糊、客户、供应商、项目车型筛选。</li>
            <li>「状态」支持多选；还可按是否带托盘、日期字段（创建 / 提交 / 评审 / 归档）+ 日期区间筛选。</li>
            <li>点击「零件号」或「零件名称」进入方案详情。</li>
            <li>操作列按钮按角色与方案状态显示：编辑、提交评审、撤回、评审、发起变更、删除、导出。</li>
          </ol>
          <figure>
            <el-image :src="shots.proposals" :preview-src-list="[shots.proposals]" fit="contain" class="shot" />
            <figcaption>图 3：方案列表与筛选条件</figcaption>
          </figure>
        </section>

        <section id="detail" class="tutorial-section">
          <h3>4. 方案详情</h3>
          <ol class="steps">
            <li>头部展示「项目车型 · 零件号 · 零件名称」、状态与版本号。</li>
            <li>基本信息、客户 / 供应商资料、包装信息、托盘信息、四类图片、流程日志和版本记录分区展示。</li>
            <li>右上角按权限显示：返回列表、编辑、提交评审、撤回、评审、发起变更、删除、导出确认单。</li>
            <li>状态为「草稿」或「驳回」时可编辑；「待评审」时可撤回；「评审通过」后可归档。</li>
          </ol>
          <figure>
            <el-image :src="shots.detail" :preview-src-list="[shots.detail]" fit="contain" class="shot" />
            <figcaption>图 4：方案详情</figcaption>
          </figure>
        </section>

        <section id="edit" class="tutorial-section">
          <h3>5. 编辑方案（供应商重点）</h3>
          <ol class="steps">
            <li>详情页点击「编辑」进入编辑页；页面按「基本信息 / 供应商资料 / 包装信息 / 包装操作说明 / 包装图片」分区。</li>
            <li>客户、项目车型、零件名称等灰色字段来自主数据，不可修改；供应商地址默认带出档案地址，可自行修改，提交时必须非空。</li>
            <li>包装信息中：
              <ul>
                <li><b>规格尺寸</b>由「包装箱外尺寸」自动计算，不需要填写；</li>
                <li><b>包装数量</b>由用户填写，必须大于 0；</li>
                <li><b>产品外形尺寸 / 包装箱外尺寸 / 满托盘外尺寸</b>按「长 × 宽 × 高 mm」三格填写；</li>
                <li>「存放数量(件/箱)」用于计算每托盘零件数量和毛重校验；</li>
                <li>「包装箱是否返回 / 内衬是否返回 / 是否带托盘交付」三项必须选择。</li>
              </ul>
            </li>
            <li>「保存草稿」只保存不校验完整性；「保存并提交」会执行完整校验。</li>
          </ol>
          <figure>
            <el-image :src="shots.editBasic" :preview-src-list="[shots.editBasic]" fit="contain" class="shot" />
            <figcaption>图 5：编辑页基本信息与供应商资料</figcaption>
          </figure>
          <figure>
            <el-image :src="shots.editPackaging" :preview-src-list="[shots.editPackaging]" fit="contain" class="shot" />
            <figcaption>图 6：包装信息与三个「是否」项</figcaption>
          </figure>

          <h4>5.1 上传 / 粘贴图片</h4>
          <ol class="steps">
            <li>四个图片位：零件图片、内部排列、整体包装、包装图片，每类只能有 1 张。</li>
            <li>点击「上传图片」选择文件；支持 png / jpg / webp / gif / bmp / tiff，系统统一转为 PNG 保存。</li>
            <li>也可以点击目标图片框后按 <code>Ctrl/⌘ + V</code> 粘贴截图或复制的图片文件。</li>
            <li>单张保存上限 2MB，超过会自动等比压缩；透明背景会保留。</li>
            <li>如果图片位已有图片，<b>必须先点「删除」再粘贴或重新上传</b>，不能直接覆盖。</li>
          </ol>
          <figure>
            <el-image :src="shots.editImages" :preview-src-list="[shots.editImages]" fit="contain" class="shot" />
            <figcaption>图 7：四类包装图片与保存 / 提交按钮</figcaption>
          </figure>
        </section>

        <section id="review" class="tutorial-section">
          <h3>6. 评审方案（评审员 / 管理员）</h3>
          <ol class="steps">
            <li>供应商提交后，方案状态变为「待评审」。</li>
            <li>评审员打开方案详情，点击「评审」。</li>
            <li>选择「通过」或「驳回」，填写评审意见后确认。</li>
            <li>驳回的方案回到供应商侧修改，修改后可重新提交。</li>
            <li>评审通过后，管理员可执行归档。</li>
          </ol>
        </section>

        <section id="archive" class="tutorial-section">
          <h3>7. 归档与变更（管理员）</h3>
          <ol class="steps">
            <li>「包装方案 → 全量方案」可勾选多条已通过方案，点击「批量归档」。</li>
            <li>已归档方案可点击「发起变更」，系统生成版本 +1 的新草稿，旧版本保留。</li>
            <li>变更版本归档生效后，原方案自动置为「已归档-已变更-作废」，新旧两版均可追溯。</li>
          </ol>
        </section>

        <section id="export" class="tutorial-section">
          <h3>8. 导出 Excel 确认单</h3>
          <ol class="steps">
            <li>方案详情页点击「导出确认单」，或在列表操作列点击「导出」。</li>
            <li>导出使用标准模板，自动填入方案字段、尺寸、托盘信息、四类图片和包装说明。</li>
            <li>图片会按模板单元格等比缩放并居中；模板左上角 logo 以模板内为准。</li>
            <li>如果某类图片未上传，对应图片框为空，请先补齐再导出。</li>
          </ol>
        </section>

        <section id="report" class="tutorial-section">
          <h3>9. 全量详细方案（管理员）</h3>
          <ol class="steps">
            <li>左侧「系统管理 → 全量详细方案」进入报表。</li>
            <li>筛选条件与方案列表一致，单页最多 500 条。</li>
            <li>点击「列设置」可勾选需要展示的字段，配置保存在当前浏览器。</li>
            <li>表头边界可拖拽调整列宽，刷新后保持；列设置中可恢复默认列宽。</li>
            <li>点击「导出明细」会显示加载进度，导出当前筛选条件下的全部字段。</li>
          </ol>
          <figure>
            <el-image :src="shots.report" :preview-src-list="[shots.report]" fit="contain" class="shot" />
            <figcaption>图 8：全量详细方案报表</figcaption>
          </figure>
        </section>

        <section id="masterdata" class="tutorial-section">
          <h3>10. 主数据维护（管理员）</h3>
          <ol class="steps">
            <li>「系统管理」下维护用户、客户、供应商、零件号。</li>
            <li>客户 / 供应商 / 零件号支持 Excel 导入和名称查重；删除为软删，名称会释放以便重新创建。</li>
            <li>零件号按「供应商 + 零件号」维护；导入零件号后，如无有效方案会自动生成草稿。</li>
            <li>修改客户 / 供应商 / 零件名称会同步相关方案快照，历史日志可在页面内查看。</li>
          </ol>
          <figure>
            <el-image :src="shots.masterdata" :preview-src-list="[shots.masterdata]" fit="contain" class="shot" />
            <figcaption>图 9：主数据维护页面</figcaption>
          </figure>
        </section>

        <section id="faq" class="tutorial-section">
          <h3>11. 常见问题</h3>
          <el-collapse>
            <el-collapse-item title="为什么「规格尺寸」不能填写？" name="spec">
              规格尺寸由「包装箱外尺寸」自动计算，值形如 <code>1000*700*800mm</code>，不需要也不能手工填写。
            </el-collapse-item>
            <el-collapse-item title="为什么粘贴图片没有反应？" name="paste">
              先点击目标图片框再按 <code>Ctrl/⌘ + V</code>。如果该图片位已有图片，会提示「请先删除后再粘贴」。
            </el-collapse-item>
            <el-collapse-item title="图片太大怎么办？" name="size">
              源文件允许 20MB，系统会统一转 PNG；保存时超过 2MB 会自动等比压缩，不需要手工处理。
            </el-collapse-item>
            <el-collapse-item title="供应商地址可以修改吗？" name="address">
              可以。新建时默认带出供应商档案地址，编辑时可自行修改或清空；但提交时不能为空。
            </el-collapse-item>
            <el-collapse-item title="包装数量怎么填？" name="quantity">
              包装数量由用户填写，必须大于 0；它不再自动等于「存放数量(件/箱)」。
            </el-collapse-item>
            <el-collapse-item title="提交时提示缺少内容怎么办？" name="submit">
              按提示补齐文本、数值、尺寸、三个是否项和四类图片，并确保毛重大于单件净重 × 存放件数。
            </el-collapse-item>
            <el-collapse-item title="页面显示异常或本地配置错乱？" name="cache">
              点击右上角用户名 →「清理缓存」，会清除列设置、列宽等本地配置并自动刷新，不会退出登录。
            </el-collapse-item>
            <el-collapse-item title="变更后原方案去哪了？" name="change">
              原方案保留为「已归档-已变更-作废」，新版本为独立记录，可在详情页通过「变更来源 / 变更中」互相跳转。
            </el-collapse-item>
          </el-collapse>
        </section>

        <div class="tutorial-footer">
          <span>仍有问题？请联系系统管理员。</span>
          <el-button text type="primary" @click="$router.push('/dashboard')">返回工作台</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tutorial-page {
  max-width: 1180px;
}

.tutorial-hero {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 12px;
}

.tutorial-hero h2 {
  margin: 0 0 6px;
  font-size: 20px;
}

.tutorial-hero p {
  margin: 0;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.tutorial-tip {
  margin-bottom: 16px;
}

.tutorial-layout {
  display: grid;
  grid-template-columns: 180px minmax(0, 1fr);
  gap: 24px;
  align-items: start;
}

.toc {
  position: sticky;
  top: 16px;
  padding: 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: #fbfcfe;
}

.toc-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 600;
}

.toc a {
  display: block;
  padding: 4px 0;
  color: var(--el-text-color-regular);
  font-size: 13px;
  text-decoration: none;
}

.toc a:hover {
  color: var(--el-color-primary);
}

.tutorial-content {
  min-width: 0;
}

.tutorial-section {
  scroll-margin-top: 16px;
  margin-bottom: 28px;
  padding-bottom: 20px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.tutorial-section:last-of-type {
  border-bottom: none;
}

.tutorial-section h3 {
  margin: 0 0 12px;
  font-size: 17px;
}

.tutorial-section h4 {
  margin: 18px 0 10px;
  font-size: 14px;
}

.steps {
  margin: 0 0 14px;
  padding-left: 22px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  line-height: 1.9;
}

.steps ul {
  margin: 4px 0;
  padding-left: 18px;
}

.steps code {
  padding: 1px 5px;
  border-radius: 4px;
  background: #f2f5fa;
  color: #4a5b73;
  font-size: 12px;
}

figure {
  margin: 12px 0 16px;
}

.shot {
  width: 100%;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: #f7f9fc;
}

figcaption {
  margin-top: 6px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  text-align: center;
}

.tutorial-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 8px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

@media (max-width: 1000px) {
  .tutorial-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .toc {
    position: static;
  }
}
</style>
