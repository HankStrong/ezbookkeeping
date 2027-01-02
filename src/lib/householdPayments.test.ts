import { describe, expect, it } from 'vitest';
import { buildPaymentAccountGroups, paymentOwner, paymentTypeName } from './householdPayments.ts';

describe('household payment accounts', () => {
    const groups = [
        { name: '甲', accountIds: ['a-alipay', 'a-wechat', 'a-bank', 'a-cash'] },
        { name: '乙', accountIds: ['b-alipay', 'b-wechat', 'b-bank', 'b-cash'] }
    ];
    it('keeps the same payment methods in separate personal accounts', () => {
        expect(paymentOwner('a-wechat', groups)).toBe('甲');
        expect(paymentOwner('b-wechat', groups)).toBe('乙');
        expect(paymentOwner('legacy', groups)).toBe('');
    });
    it('keeps ownership when people are reordered or renamed', () => {
        expect(paymentOwner('a-alipay', [...groups].reverse())).toBe('甲');
        expect(paymentOwner('a-alipay', [{ ...groups[0]!, name: '新姓名' }, groups[1]!])).toBe('新姓名');
    });
    it('builds shared picker groups without losing account IDs or changing original names', () => {
        const accounts = [
            { id: 'a-wechat', name: '微信零钱', currency: 'CNY' },
            { id: 'b-wechat', name: '乙 · 微信零钱', currency: 'CNY' },
            { id: 'legacy', name: '现金', currency: 'CNY' }
        ];
        const items = buildPaymentAccountGroups(accounts, groups, '未分组账户');
        expect(items.map(item => item.name)).toEqual(['甲', '乙', '未分组账户']);
        expect(items[1]!.accounts[0]).toEqual({ id: 'b-wechat', name: '微信', currency: 'CNY' });
        expect(accounts[1]!.name).toBe('乙 · 微信零钱');
        expect(buildPaymentAccountGroups(accounts, groups)).toHaveLength(2);
        expect(buildPaymentAccountGroups(accounts, [{ name: '空', accountIds: ['missing'] }])).toEqual([]);
    });
    it('removes legacy name prefixes and normalizes payment method names', () => {
        expect(paymentTypeName('乙 · 微信零钱', '乙')).toBe('微信');
        expect(paymentTypeName('乙 · 支付宝余额', '新姓名')).toBe('支付宝');
        expect(paymentTypeName('支付宝余额', '甲')).toBe('支付宝');
        expect(paymentTypeName('银行卡', '甲')).toBe('银行卡');
        expect(paymentTypeName('现金', '甲')).toBe('现金');
        expect(paymentTypeName('工资卡', '甲')).toBe('工资卡');
    });
});
