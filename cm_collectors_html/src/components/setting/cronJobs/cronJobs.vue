<template>
  <div class="cron-jobs-modern">
    <div class="container">
      <div class="header-section">
        <el-button type="success" plain icon="Plus" @click="createHandle" class="create-btn">
          创建新任务
        </el-button>
      </div>

      <div class="content-wrapper" v-loading="loading">
        <div class="jobs-grid">
          <div v-for="job in cronJobsList" :key="job.id" class="job-card"
            :class="{ 'job-card--failed': !isJobRunning(job) && !job.last_exec_status && job.last_exec_at }">
            <div class="job-card__header">
              <div class="job-info">
                <span class="job-type" :class="getJobTypeClass(job.jobs_type)">
                  {{ getJobTypeName(job.jobs_type) }}
                </span>
                <h3 class="job-name">{{ getJobScopeName(job) }}
                </h3>
              </div>

              <div class="status-indicator">
                <el-tag :type="getStatusType(job)" size="small" effect="dark">
                  {{ getStatusText(job) }}
                </el-tag>
              </div>
            </div>

            <div class="job-card__body">
              <template v-if="job.jobs_type === 'autoAppend'">
                <div class="job-detail">
                  <span class="detail-label">执行周期</span>
                  <span>{{ appendPeriods.find(([v]) => v === job.cron_expression)?.[1] }}</span>
                </div>
                <el-tooltip placement="top" :content="appendConfig(job.configJsonData).paths.join('、')">
                  <div class="job-detail">扫描目录 · {{ appendConfig(job.configJsonData).paths.length }} 个</div>
                </el-tooltip>
                <template v-for="report in [appendReport(job.last_exec_summary)]" :key="job.id">
                  <div v-if="report" class="append-result">
                    <div>扫描 {{ report.scanned }} · 已有 {{ report.existing }} · 新增资源 {{ report.created }} · 追加分集 {{ report.episodes }}</div>
                    <div>等待稳定 {{ report.waiting }} · 延后 {{ report.deferred }} · 异常 {{ report.failed }} · 提醒 {{ report.warnings }}</div>
                    <details v-if="report.issues?.length">
                      <summary>查看异常（最多 5 项）</summary>
                      <div v-for="(issue, index) in report.issues" :key="index">{{ issue }}</div>
                    </details>
                  </div>
                </template>
              </template>
              <div v-else class="job-detail">
                <span class="detail-label">Cron表达式</span>
                <span class="detail-value">{{ job.cron_expression }}</span>
              </div>

              <div class="job-detail">
                <span class="detail-label">上次执行</span>
                <span class="detail-value">
                  {{ job.last_exec_at ? formatDate(job.last_exec_at) : '从未执行' }}
                </span>
              </div>

              <div v-if="job.last_exec_error" class="job-detail error-detail">
                <span class="detail-label">错误信息</span>
                <el-tooltip :content="job.last_exec_error" placement="top">
                  <span class="detail-value error-text">
                    {{ truncateText(job.last_exec_error, 40) }}
                  </span>
                </el-tooltip>
              </div>
            </div>

            <div class="job-card__footer">
              <div>
                <el-button type="primary" size="small" @click="execJob(job)" class="action-btn"
                  :loading="executingJobIds.has(job.id)" :disabled="isJobRunning(job) || paused(job)">
                  <el-icon>
                    <Bell />
                  </el-icon>
                  立刻执行
                </el-button>
              </div>
              <div class="action-btn">
                <el-button type="primary" link size="small" @click="editJob(job)">
                  <el-icon>
                    <Edit />
                  </el-icon>
                  编辑
                </el-button>
                <el-button type="danger" link size="small" @click="deleteJob(job)">
                  <el-icon>
                    <Delete />
                  </el-icon>
                  删除
                </el-button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <createCronJobsDrawer :jobs="cronJobsList" ref="createCronJobsDrawerRef" @success="getCronJobsList"></createCronJobsDrawer>
</template>

<script setup lang="ts">
import { appendConfig, appendReport, appendPeriods } from './autoAppend';
import { onMounted, onUnmounted, reactive, ref } from 'vue';
import createCronJobsDrawer from './createCronJobsDrawer.vue';
import { messageBox, messageBoxConfirm } from '@/common/messageBox';
import { cronJobsServer } from '@/server/cronJobs.server';
import type { I_cronJobs_info } from '@/dataType/cronJobs.dataType';
import { filesBasesStoreData } from '@/storeData/filesBases.storeData'

const store = {
  filesBasesStoreData: filesBasesStoreData(),
}


const createCronJobsDrawerRef = ref<InstanceType<typeof createCronJobsDrawer>>();
const loading = ref(false);
const cronJobsList = ref<I_cronJobs_info[]>([]);
const executingJobIds = reactive(new Set<string>());
let refreshTimer: ReturnType<typeof setInterval> | undefined;

const init = async () => {
  await getCronJobsList();
}

const getCronJobsList = async (showLoading = true) => {
  try {
    if (showLoading) loading.value = true;
    const result = await cronJobsServer.list();
    if (result && result.status) {
      cronJobsList.value = result.data.map(item => ({
        ...item,
        filesBasesName: '文件库名称' // 这里应该通过filesBasesId查询实际的文件库名称
      }));
    } else {
      if (showLoading) messageBox({ text: result.msg, type: 'error' });
    }
  } catch (error) {
    if (showLoading) messageBox({ text: String(error), type: 'error' });
  } finally {
    if (showLoading) loading.value = false;
  }
};

const createHandle = () => {
  createCronJobsDrawerRef.value?.open();
};

const execJob = (job: I_cronJobs_info) => {
  if (isJobRunning(job)) return;
  messageBoxConfirm({
    text: `确定要执行该任务吗？`,
    type: 'warning',
    successCallBack: async () => {
      if (isJobRunning(job)) return;
      executingJobIds.add(job.id);
      try {
        const result = await cronJobsServer.exec(job.id);
        if (result && result.status) {
          messageBox({ text: job.jobs_type === 'autoAppend' ? '已启动后台追加任务' : '执行成功', type: 'success' });
        } else {
          messageBox({ text: result.msg, type: 'error' });
        }
      } finally {
        executingJobIds.delete(job.id);
        await getCronJobsList(false);
      }
    },
    failCallBack: () => {
      // 取消
    }
  })
}

// 编辑任务
const editJob = (job: I_cronJobs_info) => {
  createCronJobsDrawerRef.value?.open('edit', job);
};

// 删除任务
const deleteJob = (job: I_cronJobs_info) => {
  messageBoxConfirm({
    text: `确定要删除该任务吗？`,
    type: 'warning',
    successCallBack: async () => {
      // 删除任务
      const result = await cronJobsServer.delete(job.id);
      if (result && result.status) {
        messageBox({ text: '删除成功', type: 'success' });
        getCronJobsList();
      } else {
        messageBox({ text: result.msg, type: 'error' });
      }
    },
    failCallBack: () => {
      // 取消
    }
  })
};

// 获取任务类型名称
const getJobTypeName = (type: string): string => {
  switch (type) {
    case 'autoAppend': return '自动追加导入';
    case 'import': return '导入';
    case 'scraperResource': return '刮削资源';
    case 'scraperPerformer': return '刮削演员';
    case 'clear': return '清理';
    case 'videoFingerprint': return '视频指纹';
    case 'aiTag': return 'AI 自动标签';
    case 'videoMetadata': return '视频信息补齐';
    case 'clearPerformerAvatarCache': return '清理演员头像缓存';
    default: return type;
  }
};

// 获取任务类型样式类
const getJobTypeClass = (type: string): string => {
  switch (type) {
    case 'autoAppend':
    case 'import': return 'job-type--import';
    case 'scraperResource': return 'job-type--scraper';
    case 'scraperPerformer': return 'job-type--performer';
    case 'clear': return 'job-type--clear';
    case 'videoFingerprint': return 'job-type--fingerprint';
    case 'aiTag': return 'job-type--ai-tag';
    case 'videoMetadata': return 'job-type--video-metadata';
    case 'clearPerformerAvatarCache': return 'job-type--avatar-cache';
    default: return '';
  }
};

const getJobScopeName = (job: I_cronJobs_info): string => {
  if (job.jobs_type === 'clearPerformerAvatarCache') return '全局任务';
  if (job.scopeMode === 'all') return '全部文件库';
  if (job.filesBasesList && job.filesBasesList.length > 0) {
    return job.filesBasesList.map(item => item.name).join('、');
  }
  return store.filesBasesStoreData.getFilesBasesNameById(job.filesBases_id) || '文件库名称';
};

// 获取状态文本
const getStatusText = (job: I_cronJobs_info): string => {
  if (isJobRunning(job)) return '执行中';
  if (paused(job)) return '已暂停';
  if (job.jobs_type === 'autoAppend' && appendReport(job.last_exec_summary)?.state) return appendReport(job.last_exec_summary)!.state;
  if (job.last_exec_status) return '成功';
  if (job.last_exec_at) return '失败';
  return '未执行';
};

// 获取状态标签类型
const getStatusType = (job: I_cronJobs_info): 'success' | 'warning' | 'danger' | 'info' => {
  if (isJobRunning(job)) return 'warning';
  if (paused(job)) return 'info';
  if (job.last_exec_status) return 'success';
  if (job.last_exec_at) return 'danger';
  return 'info';
};

const paused = (job: I_cronJobs_info) => job.jobs_type === 'autoAppend' && appendConfig(job.configJsonData).paused;
const isJobRunning = (job: I_cronJobs_info): boolean => {
  return job.running || executingJobIds.has(job.id);
};

// 格式化日期时间
const formatDate = (dateString: string): string => {
  const date = new Date(dateString);
  return date.toLocaleString('zh-CN');
};

// 截取文本
const truncateText = (text: string, length: number): string => {
  if (text.length > length) {
    return text.substring(0, length) + '...';
  }
  return text;
};

onMounted(() => {
  init();
  refreshTimer = setInterval(() => getCronJobsList(false), 2000);
});

onUnmounted(() => {
  if (refreshTimer) clearInterval(refreshTimer);
});
</script>

<style lang="scss" scoped>
@use '../settingsModules' as modules;

.append-result {
  font-size: 13px;
  line-height: 1.8;
  overflow-wrap: anywhere;
  color: var(--el-text-color-regular);
  summary { cursor: pointer; color: var(--el-color-warning); }
}

.cron-jobs-modern {
  .container {

    .header-section {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 10px 0;

      .create-btn {
        padding: 12px 24px;
        font-size: 14px;
      }
    }

    .content-wrapper {
      min-height: 400px;

      .empty-state {
        background: white;
        border-radius: 8px;
        padding: 60px 20px;
        box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.05);
      }

      .jobs-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(380px, 1fr));
        gap: 12px;

        .job-card {
          background: white;
          border-radius: 6px;
          overflow: hidden;
          box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.05);
          transition: all 0.3s ease;


          &--failed {
            border-left: 4px solid #f56c6c;
          }

          .job-card__header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            padding: 10px;
            border-bottom: 1px solid #f0f2f5;

            .job-info {
              .job-type {
                display: inline-block;
                padding: 4px 10px;
                font-size: 12px;
                border-radius: 4px;
                font-weight: 500;
                margin-bottom: 8px;

                &.job-type--import {
                  background-color: #e8f4ff;
                  color: #1890ff;
                }

                &.job-type--scraper {
                  background-color: #fff7e6;
                  color: #fa8c16;
                }

                &.job-type--performer {
                  background-color: #f9f0ff;
                  color: #722ed1;
                }

                &.job-type--clear {
                  background-color: #f6ffed;
                  color: #52c41a;
                }

                &.job-type--fingerprint {
                  background-color: #f0f9ff;
                  color: #0ea5e9;
                }

                &.job-type--ai-tag {
                  background-color: #f0fdf4;
                  color: #15803d;
                }

                &.job-type--avatar-cache {
                  background-color: #fff1f0;
                  color: #cf1322;
                }
              }

              .job-name {
                margin: 0;
                font-size: 16px;
                font-weight: 400;
                color: #303133;
              }
            }

            .status-indicator {
              flex-shrink: 0;
            }
          }

          .job-card__body {
            padding: 20px;

            .job-detail {
              display: flex;
              margin-bottom: 16px;

              &:last-child {
                margin-bottom: 0;
              }

              .detail-label {
                width: 90px;
                font-size: 12px;
                color: #606266;
                flex-shrink: 0;
              }

              .detail-value {
                flex: 1;
                font-size: 12px;
                color: #303133;
                word-break: break-all;
              }

              &.error-detail {
                .detail-value {
                  color: #f56c6c;
                }
              }
            }
          }

          .job-card__footer {
            display: flex;
            justify-content: space-between;
            padding: 16px 20px;
            border-top: 1px solid #f0f2f5;
            gap: 12px;

            .action-btn {
              display: flex;
              align-items: center;
              gap: 4px;
            }
          }
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .cron-jobs-modern {
    padding: 15px;

    .container {
      .header-section {
        flex-direction: column;
        gap: 12px;
        align-items: stretch;
      }

      .content-wrapper {
        .jobs-grid {
          grid-template-columns: 1fr;
        }
      }
    }
  }
}

.cron-jobs-modern {
  overflow: auto;
  .container .content-wrapper .jobs-grid { grid-template-columns: repeat(auto-fill, minmax(min(100%, 360px), 1fr)); gap: 12px; }
  .container .content-wrapper .jobs-grid .job-card { background: var(--el-bg-color); border: 1px solid var(--el-border-color-lighter); border-radius: 8px; box-shadow: none; }
  .container .content-wrapper .jobs-grid .job-card--failed { border-left: 3px solid var(--el-color-danger); }
  .container .content-wrapper .empty-state { background: var(--el-bg-color); box-shadow: none; }
  .container .content-wrapper .jobs-grid .job-card {
    .job-card__header { padding: 16px; border-color: var(--el-border-color-lighter); }
    .job-card__header .job-info .job-name { color: var(--el-text-color-primary); }
    .job-card__body { padding: 16px; .job-detail .detail-label { color: var(--el-text-color-secondary); } .job-detail .detail-value { color: var(--el-text-color-regular); } .error-detail .detail-value { color: var(--el-color-danger); } }
    .job-card__footer { @include modules.actions; padding: 8px 16px; border-color: var(--el-border-color-lighter); }
  }
}

</style>
