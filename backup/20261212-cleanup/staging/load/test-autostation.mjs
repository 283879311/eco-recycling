// 自动选中最近站点逻辑 sanity 测试（与 pages/load/load.js 中 fetchNearby 的决策块同逻辑）
const AUTO_SELECT_MAX_M = 3000;
function decide(items, prevSelected) {
  let selectedId = prevSelected;
  let auto = false;
  if (!selectedId && items.length > 0) {
    const nearest = Number(items[0].distance);
    if (isFinite(nearest) && nearest <= AUTO_SELECT_MAX_M) {
      selectedId = items[0].id;
      auto = true;
    }
  }
  return { selectedId, auto };
}

const cases = [
  { name: '最近485m 无选中 → 自动选中第一条', items: [{ id: '14', distance: '485.1234' }, { id: '15', distance: '1200' }], prev: '', wantId: '14', wantAuto: true },
  { name: '最近3200m 无选中 → 不自动', items: [{ id: '16', distance: '3200.5' }], prev: '', wantId: '', wantAuto: false },
  { name: '已手动选15 → 不覆盖', items: [{ id: '14', distance: '485.1' }, { id: '15', distance: '1200' }], prev: '15', wantId: '15', wantAuto: false },
  { name: '边界3000m → 自动', items: [{ id: '17', distance: '3000' }], prev: '', wantId: '17', wantAuto: true },
  { name: '空列表 → 不自动', items: [], prev: '', wantId: '', wantAuto: false },
  { name: 'distance 非法 → 不自动', items: [{ id: '18', distance: 'abc' }], prev: '', wantId: '', wantAuto: false },
];

let failed = 0;
for (const c of cases) {
  const got = decide(c.items, c.prev);
  const ok = got.selectedId === c.wantId && got.auto === c.wantAuto;
  console.log((ok ? 'PASS' : 'FAIL') + ' | ' + c.name + ' | got ' + JSON.stringify(got));
  if (!ok) failed++;
}
console.log(failed === 0 ? 'ALL-PASS' : 'FAILED=' + failed);
process.exit(failed === 0 ? 0 : 1);
