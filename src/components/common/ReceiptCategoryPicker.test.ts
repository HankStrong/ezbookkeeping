import { describe, expect, it, vi } from 'vitest';
import { createSSRApp, h } from 'vue';
import { renderToString } from 'vue/server-renderer';
import type { TransactionCategory } from '@/models/transaction_category.ts';
import ReceiptCategoryPicker from './ReceiptCategoryPicker.vue';
const sheet = vi.hoisted(() => ({ select: (_value: unknown) => {} }));
vi.mock('@/components/mobile/CategorySelectionSheet.vue', () => ({ default: {
    props: ['items', 'show', 'modelValue'],
    setup(_props: unknown, { emit }: { emit: (name: string, value: unknown) => void }) {
        sheet.select = value => emit('update:modelValue', value);
        return () => null;
    }
} }));
const categories = [
    { id: 'food', name: '餐饮', hidden: false, subCategories: [
        { id: 'meal', name: '正餐', hidden: false }, { id: 'hidden-leaf', name: '隐藏子分类', hidden: true }
    ] },
    { id: 'hidden-parent', name: '隐藏主分类', hidden: true, subCategories: [
        { id: 'hidden-child', name: '隐藏主分类的子分类', hidden: false }
    ] }
] as unknown as TransactionCategory[];
async function render(mobile = true, disabled = false) {
    const changes: string[] = [];
    const html = await renderToString(createSSRApp({ render: () => h(ReceiptCategoryPicker, {
        modelValue: 'meal', categories, mobile, disabled, 'onUpdate:modelValue': value => changes.push(value)
    }) }));
    return { html, changes };
}
describe('receipt category picker', () => {
    it('uses the shared mobile sheet and shows both levels of the recognized category', async () => {
        const { html } = await render();
        expect(html).toContain('餐饮 › 正餐');
        expect(html).not.toContain('<select');
    });
    it('accepts visible secondary categories and rejects parents, hidden categories and stale IDs', async () => {
        const { changes } = await render();
        for (const id of ['food', 'hidden-leaf', 'hidden-child', 'stale', 12, 'meal']) sheet.select(id);
        expect(changes).toEqual(['meal']);
    });
    it('locks saved rows and keeps desktop options consistent with hidden parent rules', async () => {
        const { changes } = await render(true, true);
        sheet.select('meal');
        expect(changes).toEqual([]);
        const { html } = await render(false);
        expect(html).toContain('value="meal"');
        expect(html).not.toContain('value="hidden-leaf"');
        expect(html).not.toContain('value="hidden-child"');
    });
});
