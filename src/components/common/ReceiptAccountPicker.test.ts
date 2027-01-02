import { describe, expect, it, vi } from 'vitest';
import { createSSRApp, h } from 'vue';
import { renderToString } from 'vue/server-renderer';
import ReceiptAccountPicker from './ReceiptAccountPicker.vue';
vi.mock('@/components/mobile/AccountSelectionSheet.vue', () => ({ default: { render: () => null } }));
const accounts = [
    { id: 'a-wechat', name: '微信零钱', currency: 'CNY' },
    { id: 'b-bank', name: '乙 · 银行卡', currency: 'CNY' },
    { id: 'b-wechat', name: '乙 · 微信零钱', currency: 'CNY' }
];
const groups = [{ name: '甲', accountIds: ['a-wechat'] }, { name: '乙', accountIds: ['b-bank', 'b-wechat'] }];
describe('receipt account picker', () => {
    it('shows recognized ownership and only the selected owners payment accounts', async () => {
        const html = await renderToString(createSSRApp({ render: () => h(ReceiptAccountPicker, {
            accounts, groups, modelValue: 'b-wechat'
        }) }));
        expect(html).toContain('aria-label="账户姓名"');
        expect(html).toContain('aria-label="账户类型"');
        expect(html).toContain('value="乙"');
        expect(html).toContain('value="b-bank"');
        expect(html).toContain('value="b-wechat"');
        expect(html).not.toContain('value="a-wechat"');
        expect(html).toContain('微信 (CNY)');
        expect(html).not.toContain('乙 · 微信零钱');
    });
    it('uses the manual-entry sheet trigger on mobile instead of native dropdowns', async () => {
        const html = await renderToString(createSSRApp({ render: () => h(ReceiptAccountPicker, {
            accounts, groups, modelValue: 'b-wechat', mobile: true
        }) }));
        expect(html).toContain('receipt-account-button');
        expect(html).toContain('乙 · 微信');
        expect(html).not.toContain('<select');
    });
    it('keeps ungrouped accounts accessible and disables both levels for saved rows', async () => {
        const html = await renderToString(createSSRApp({ render: () => h(ReceiptAccountPicker, {
            accounts, groups: [], modelValue: 'b-bank', disabled: true
        }) }));
        expect(html).toContain('未分组账户');
        expect(html).toContain('value="a-wechat"');
        expect(html).toContain('value="b-bank"');
        expect(html.match(/ disabled/g)).toHaveLength(4);
    });
});
