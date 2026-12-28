import assert from 'node:assert/strict';
import test from 'node:test';
import { selectTreeRange, treeAncestors } from '../../pkgs/view/src/collections/tree/navigation.ts';

test('tree ranges preserve visible sibling order and additive selections across loaded pages', () => {
    const order = ['a', 'b', 'c', 'd'];
    assert.deepEqual(selectTreeRange(order, ['remote'], 'b', 'd', { range: true, additive: true }), ['remote', 'b', 'c', 'd']);
    assert.deepEqual(selectTreeRange(order, ['a', 'b'], 'a', 'b', { toggle: true }), ['a']);
    assert.deepEqual(selectTreeRange(order, ['remote'], 'missing', 'c', { range: true }), ['c']);
    assert.deepEqual(selectTreeRange(order, ['remote'], 'a', 'missing'), ['remote']);
});
test('reveal resolves only loaded ancestors without reordering or mutating remote nodes', () => {
    const tree = [{ id: 'a', children: [{ id: 'b', children: [{ id: 'c' }] }] }, { id: 'd' }];
    assert.deepEqual(treeAncestors(tree, 'c', item => item.id, item => item.children).map(item => item.id), ['a', 'b']);
    assert.equal(treeAncestors(tree, 'missing', item => item.id, item => item.children), undefined);
    assert.equal(tree[0].children[0].id, 'b');
});
