import io

BASE = '/home/hp/go-admin/'


def patch(rel, old, new):
    path = BASE + rel
    with io.open(path, encoding='utf-8', newline='') as f:
        s = f.read()
    n = s.count(old)
    if n != 1:
        raise SystemExit('FAIL %s: expected 1 match, got %d' % (rel, n))
    s = s.replace(old, new)
    with io.open(path, 'w', encoding='utf-8', newline='') as f:
        f.write(s)
    print('OK', rel)


patch('web/src/lang/zh-CN/biz.ts',
      "    statusActive: '作业中',",
      "    statusActive: '收运中',")
patch('web/src/lang/en-US/biz.ts',
      "    statusActive: 'In progress',",
      "    statusActive: 'Collecting',")
patch('miniprogram/pages/index/index.js',
      "const STATUS_TEXT = { 10: '待开始', 20: '作业中', 30: '已结算' };",
      "const STATUS_TEXT = { 10: '待开始', 20: '收运中', 30: '已结算' };")
