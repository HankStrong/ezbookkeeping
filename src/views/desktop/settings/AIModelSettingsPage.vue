<template>
    <v-container class="ai-model-settings">
        <h1 class="text-h5 mb-2">{{ tr('AI Models', '大模型') }}</h1>
        <p class="text-body-2 mb-5">
            {{ tr('Receipt screenshots and the names of your accounts, categories and tags are sent to the selected provider when you use image recognition.',
                  '使用 AI 识图时，付款截图以及账户、分类和标签名称会发送给当前选择的提供商。') }}
        </p>

        <v-alert v-if="loadError" type="error" variant="tonal" class="mb-4">
            {{ tr('Could not load model settings.', '无法加载模型配置。') }}
            <v-btn variant="text" @click="load">{{ tr('Retry', '重试') }}</v-btn>
        </v-alert>
        <v-progress-linear v-if="loading" indeterminate />
        <template v-if="state">
            <v-alert v-if="!state.available" type="info" variant="tonal" class="mb-4">
                {{ tr('The server does not have a model credential encryption key configured.', '服务端尚未配置用于保护模型密钥的加密文件。') }}
            </v-alert>
            <v-alert v-if="error" type="error" variant="tonal" class="mb-4" role="alert">{{ error }}</v-alert>
            <v-alert v-if="test" type="success" variant="tonal" class="mb-4" role="status">
                {{ tr('Sample receipt recognized', '模拟截图识别成功') }}
                <div>{{ test.amount }} · {{ test.time }} · {{ test.description }}</div>
            </v-alert>

            <div class="d-flex flex-wrap ga-2 mb-4 align-center">
                <v-btn color="primary" :disabled="!state.available || busy" @click="edit()">{{ tr('Add model', '新增模型') }}</v-btn>
                <v-btn variant="text" :disabled="!state.available || busy || state.selection === 'off'"
                       @click="update({ action: 'disable' })">{{ tr('Disable image recognition', '关闭识图') }}</v-btn>
                <v-btn variant="text" :disabled="!state.available || busy || !state.selection"
                       @click="update({ action: 'default' })">{{ tr('Use server default', '使用服务器默认配置') }}</v-btn>
                <span class="text-body-2">{{ selectionText }}</span>
            </div>

            <v-card v-if="!state.models.length" variant="outlined">
                <v-card-text>{{ tr('Add an OpenAI-compatible vision model to get started.', '添加一套支持图片输入的 OpenAI 兼容模型。') }}</v-card-text>
            </v-card>
            <v-card v-for="entry in state.models" :key="entry.id" variant="outlined" class="mb-3">
                <v-card-title class="d-flex flex-wrap align-center ga-2">
                    <span>{{ entry.name }}</span>
                    <v-chip v-if="state.selection === entry.id" color="success" size="small">{{ tr('In use', '使用中') }}</v-chip>
                </v-card-title>
                <v-card-text class="pt-0">
                    <div>{{ entry.model }} · {{ entry.hasKey ? tr('Key saved', '密钥已保存') : tr('Missing key', '缺少密钥') }}
                        · {{ entry.tested ? tr('Tested', '已测试') : tr('Untested', '待测试') }}</div>
                    <div class="text-medium-emphasis endpoint">{{ entry.url }}</div>
                </v-card-text>
                <v-card-actions class="flex-wrap">
                    <v-btn :disabled="!state.available || busy" @click="edit(entry)">{{ tr('Edit', '编辑') }}</v-btn>
                    <v-btn :disabled="!state.available || busy" :loading="testing === entry.id"
                           @click="update({ action: 'test', id: entry.id })">{{ tr('Test image recognition', '测试识图') }}</v-btn>
                    <v-btn :disabled="!state.available || busy || !entry.tested || state.selection === entry.id" color="primary"
                           @click="update({ action: 'select', id: entry.id })">{{ tr('Use for image recognition', '设为当前模型') }}</v-btn>
                    <v-btn :disabled="!state.available || busy || state.selection === entry.id"
                           @click="confirmDelete(entry)">{{ tr('Delete', '删除') }}</v-btn>
                </v-card-actions>
            </v-card>

            <v-dialog v-model="editing" max-width="580" :persistent="busy">
                <v-card>
                    <v-form @submit.prevent="save">
                        <v-card-title>{{ form.id ? tr('Edit model', '编辑模型') : tr('Add model', '新增模型') }}</v-card-title>
                        <v-card-text>
                            <div v-if="!form.id" class="d-flex flex-wrap ga-2 mb-4">
                                <v-btn variant="outlined" size="small" @click="fillDeepSeek">DeepSeek</v-btn>
                                <v-btn variant="outlined" size="small" @click="fillBailian">{{ tr('Alibaba Model Studio', '阿里云百炼') }}</v-btn>
                            </div>
                            <div class="model-fields">
                                <label>
                                    <span>{{ tr('Configuration name', '配置名称') }}</span>
                                    <input v-model.trim="form.name" required maxlength="80">
                                </label>
                                <p class="text-body-2 text-medium-emphasis">{{ tr('OpenAI-compatible interface', '使用 OpenAI 兼容接口') }}</p>
                                <label>
                                    <span>{{ tr('HTTPS base URL', 'HTTPS API 地址') }}</span>
                                    <input v-model.trim="form.url" required maxlength="512" type="url" :disabled="editingActive">
                                </label>
                                <label>
                                    <span>{{ tr('Model ID', '模型 ID') }}</span>
                                    <input v-model.trim="form.model" required maxlength="128" :disabled="editingActive">
                                </label>
                                <label>
                                    <span>{{ tr('API Key', 'API 密钥') }}</span>
                                    <input v-model.trim="form.apiKey" type="password" autocomplete="new-password" maxlength="512"
                                           :required="!form.id" :disabled="editingActive"
                                           :aria-describedby="form.id ? 'ai-model-key-hint' : undefined">
                                    <small v-if="form.id" id="ai-model-key-hint">{{ tr('Leave blank to keep the saved key.', '留空保留原密钥。') }}</small>
                                </label>
                            </div>
                            <p v-if="editingActive" class="text-body-2">
                                {{ tr('To change the endpoint, model or key, first switch to another profile or disable image recognition.',
                                      '要更换地址、模型或密钥，请先切换到其他配置或关闭识图。') }}
                            </p>
                            <v-alert v-if="error" type="error" variant="tonal">{{ error }}</v-alert>
                        </v-card-text>
                        <v-card-actions>
                            <v-spacer />
                            <v-btn :disabled="busy" @click="editing = false">{{ tr('Cancel', '取消') }}</v-btn>
                            <v-btn type="submit" color="primary" :loading="busy">{{ tr('Save', '保存') }}</v-btn>
                        </v-card-actions>
                    </v-form>
                </v-card>
            </v-dialog>
        </template>
    </v-container>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';

import services from '@/lib/services.ts';
import { setUserAIImageRecognitionEnabled } from '@/lib/userAIModels.ts';
import type { UserAIModel, UserAIModelSettings, UserAIModelUpdate } from '@/lib/userAIModels.ts';
import { useUserStore } from '@/stores/user.ts';

const userStore = useUserStore();
const state = ref<UserAIModelSettings>();
const loading = ref(false);
const loadError = ref(false);
const busy = ref(false);
const editing = ref(false);
const testing = ref('');
const error = ref('');
const test = ref<UserAIModelSettings['test']>();
const form = ref({ id: '', name: '', url: '', model: '', apiKey: '' });
const editingActive = computed(() => !!form.value.id && state.value?.selection === form.value.id);

function tr(en: string, zh: string): string {
    return /^zh/i.test(userStore.currentUserLanguage) ? zh : en;
}

const selectionText = computed(() => {
    if (!state.value || state.value.selection === 'off') {
        return tr('Image recognition is off', '识图已关闭');
    }
    return state.value.models.find(entry => entry.id === state.value?.selection)?.name ??
        (state.value.imageEnabled ? tr('Server default in use', '正在使用服务器默认配置') : tr('No active model', '尚未启用模型'));
});

function apply(settings: UserAIModelSettings): void {
    state.value = settings;
    setUserAIImageRecognitionEnabled(settings.imageEnabled);
}

async function load(): Promise<void> {
    loading.value = true;
    loadError.value = false;
    try {
        const { data } = await services.getUserAIModels();
        if (!data.success || !data.result) {
            throw new Error('Settings load failed');
        }
        apply(data.result);
    } catch {
        loadError.value = true;
    } finally {
        loading.value = false;
    }
}

async function update(request: UserAIModelUpdate): Promise<boolean> {
    if (busy.value) {
        return false;
    }
    busy.value = true;
    error.value = '';
    test.value = undefined;
    testing.value = request.action === 'test' ? request.id ?? '' : '';
    try {
        const { data } = await services.updateUserAIModels(request);
        if (!data.success || !data.result) {
            throw new Error('Model update failed');
        }
        apply(data.result);
        test.value = data.result.test;
        if (data.result.testFailure) {
            const reasons = {
                connection: tr('Could not connect to the model API. Check its HTTPS base URL.', '无法连接模型 API，请检查 HTTPS 基础地址。'),
                authentication: tr('The model API rejected the key or permission.', '模型 API 拒绝了密钥或权限。'),
                unavailable: tr('The endpoint or model was not found.', '找不到该接口或模型。'),
                rateLimit: tr('The provider is rate limiting requests.', '提供商限制了请求频率或额度。'),
                response: tr('The provider did not return a valid image recognition response.', '提供商未返回可用的识图结果，请检查模型是否支持图片和 JSON。'),
                timeout: tr('The model request timed out.', '模型请求超时。'),
                receipt: tr('The model could not extract the expected fields from the sample receipt.', '模型未正确识别样例的金额、时间和商户。')
            };
            error.value = reasons[data.result.testFailure];
            return false;
        }
        return true;
    } catch {
        error.value = request.action === 'test'
            ? tr('The sample test failed. Check the API URL, key and model ID, and confirm that the model accepts images and returns JSON.',
                 '测试未通过。请检查 API 地址、密钥和模型 ID，并确认模型支持图片输入和 JSON 输出。')
            : tr('Could not update the model settings. Check the fields or refresh and try again.', '无法更新模型配置。请检查填写内容，或刷新后重试。');
        return false;
    } finally {
        testing.value = '';
        busy.value = false;
    }
}

function edit(entry?: UserAIModel): void {
    error.value = '';
    form.value = { id: entry?.id ?? '', name: entry?.name ?? '', url: entry?.url ?? '', model: entry?.model ?? '', apiKey: '' };
    editing.value = true;
}

function fillDeepSeek(): void {
    form.value.name = 'DeepSeek';
    form.value.url = 'https://api.deepseek.com/v1/';
    form.value.model = 'deepseek-flash';
}

function fillBailian(): void {
    form.value.name = tr('Alibaba Model Studio', '阿里云百炼');
    form.value.url = '';
    form.value.model = 'qwen3-vl-plus';
}

async function save(): Promise<void> {
    if (await update({ action: 'save', ...form.value })) {
        editing.value = false;
    }
}

function confirmDelete(entry: UserAIModel): void {
    if (window.confirm(tr('Delete this model configuration?', '删除这套模型配置？'))) {
        void update({ action: 'delete', id: entry.id });
    }
}

watch(editing, isEditing => {
    if (!isEditing) {
        form.value.apiKey = '';
        error.value = '';
    }
});

onMounted(load);
</script>

<style scoped>
.ai-model-settings { max-width: 920px; }
.endpoint { overflow-wrap: anywhere; }
.model-fields { display: grid; gap: 14px; }
.model-fields label { display: grid; min-width: 0; gap: 5px; }
.model-fields input {
    width: 100%;
    min-width: 0;
    box-sizing: border-box;
    min-height: 42px;
    padding: 8px 12px;
    border: 1px solid rgba(var(--v-theme-on-surface), 0.38);
    border-radius: 6px;
    color: inherit;
    font: inherit;
}
.model-fields input:focus-visible { outline: 2px solid rgb(var(--v-theme-primary)); outline-offset: 1px; }
.model-fields input:disabled { opacity: 0.55; }
</style>
