<template>
    <section class="receipt-grid-section">
        <div class="receipt-grid-summary">已选择 {{ items.length }} 张 · 已分析 {{ items.filter(item => item.status === 'success').length }} / {{ items.length }}<span v-if="busy"> · 分析中</span></div>
        <div class="receipt-image-grid">
            <article v-for="(item, index) in items" :key="item.id" class="receipt-tile" :data-status="item.status">
                <button class="receipt-preview" :aria-label="'放大第' + (index + 1) + '张图片'" @click="expanded = item.preview"><img :src="item.preview" :alt="'图片 ' + (index + 1)" /><span class="receipt-number">{{ index + 1 }}</span></button>
                <button class="receipt-remove" :disabled="busy" :aria-label="'删除第' + (index + 1) + '张图片'" @click="emit('remove', item.id)">×</button>
                <span class="receipt-status" role="status">{{ labels[item.status] }}</span>
            </article>
            <button class="receipt-add" :disabled="busy" @click="emit('add')"><strong>＋</strong><span>{{ items.length ? '追加图片' : '选择图片' }}</span></button>
        </div>
        <p v-if="!busy">点击图片放大；可追加或删除。识别失败后再次开始，将保留已成功的结果。</p>
    </section>
    <Teleport to="body"><div v-if="expanded" class="receipt-lightbox" role="dialog" aria-modal="true" aria-label="图片预览" @click.self="expanded = ''" @keydown.esc="expanded = ''"><button autofocus aria-label="关闭图片预览" @click="expanded = ''">关闭 ×</button><img :src="expanded" alt="原图预览" /></div></Teleport>
</template>
<script setup lang="ts">
import { ref } from 'vue';
import type { ReceiptImageItem } from '@/lib/receiptImageSelection.ts';
defineProps<{ items: ReceiptImageItem[]; busy: boolean }>();
const emit = defineEmits<{ (e: 'add'): void; (e: 'remove', id: string): void }>();
const expanded = ref('');
const labels = { waiting: '等待中', processing: '分析中…', success: '已成功', error: '识别失败，可重试' };
</script>
<style scoped>
.receipt-grid-section{padding:16px}.receipt-grid-summary{font-size:14px;margin-bottom:12px}.receipt-image-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(120px,1fr));gap:12px}.receipt-tile{position:relative;border:1px solid #bbb;border-radius:10px;overflow:hidden;background:#f5f6f8;min-width:0}.receipt-preview{display:block;width:100%;height:140px;padding:6px;border:0;cursor:zoom-in;background:transparent;position:relative}.receipt-preview img{width:100%;height:100%;object-fit:contain}.receipt-number{position:absolute;left:6px;top:6px;background:#000b;color:white;border-radius:12px;padding:2px 7px;font-size:12px}.receipt-remove{position:absolute;right:4px;top:4px;background:#fff;color:#333;border:1px solid #bbb;border-radius:50%;width:28px;height:28px;font-size:20px;cursor:pointer}.receipt-status{display:block;padding:6px;font-size:12px;text-align:center;background:#e9edf2;color:#333}.receipt-tile[data-status=processing]{border-color:#2563eb}.receipt-tile[data-status=processing] .receipt-status{background:#dbeafe;color:#1742a0}.receipt-tile[data-status=success] .receipt-status{background:#dcfce7;color:#166534}.receipt-tile[data-status=error] .receipt-status{background:#fee2e2;color:#991b1b}.receipt-add{min-height:174px;border:1px dashed #999;border-radius:10px;display:flex;align-items:center;justify-content:center;flex-direction:column;background:transparent;color:inherit;cursor:pointer;font:inherit}.receipt-add strong{font-size:32px}.receipt-grid-section p{font-size:12px;line-height:1.5;margin:12px 0 0;opacity:.75}button:disabled{opacity:.4;cursor:default}.receipt-lightbox{position:fixed;inset:0;background:#000e;z-index:26000;display:flex;align-items:center;justify-content:center;padding:56px 12px 12px}.receipt-lightbox>img{max-width:100%;max-height:100%;object-fit:contain}.receipt-lightbox>button{position:absolute;right:16px;top:12px;color:#111;background:white;border:0;border-radius:8px;padding:10px 16px;cursor:pointer}@media(max-width:600px){.receipt-grid-section{padding:12px}.receipt-image-grid{grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}.receipt-preview{height:110px}.receipt-add{min-height:144px}}
</style>
