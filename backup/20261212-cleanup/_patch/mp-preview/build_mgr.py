# -*- coding: utf-8 -*-
"""把 WXSS/WXML 近似渲染成 HTML，用真实接口数据检查布局（非真机）

rpx 按 375 视口换算：1rpx = 0.5px
"""
import io
import json
import os
import re

MP = 'C:/Users/tcmag/WorkBuddy/2026-11-27-13-53-29/miniprogram'
OUT = 'C:/Users/tcmag/WorkBuddy/2026-11-27-13-53-29/_patch/mp-preview'
BASE = 'http://<SERVER_IP>:18000'

RESET = """*{box-sizing:border-box}
body{margin:0;font-family:-apple-system,BlinkMacSystemFont,"PingFang SC","Microsoft YaHei",sans-serif;}
button{display:block;width:auto;margin:0;font-family:inherit;border:none;background:transparent;padding:0;}
image{display:block;}
"""
RESET = RESET.replace('image{display:block;}', 'img{display:block;width:100%;height:100%;object-fit:cover;}')


def wxss(path):
    s = io.open(path, encoding='utf-8').read()
    s = re.sub(r'([\d.]+)rpx', lambda m: ('%g' % (float(m.group(1)) / 2)) + 'px', s)
    s = re.sub(r'(^|\})\s*page\s*\{', lambda m: m.group(1) + '\nbody {', s)
    return s


def css_for(*files):
    base = wxss(os.path.join(MP, 'app.wxss'))
    return base + '\n' + '\n'.join(wxss(os.path.join(MP, f)) for f in files)


def page_html(files, body):
    return (
        '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8">'
        '<meta name="viewport" content="width=device-width,initial-scale=1"><style>'
        + RESET
        + css_for(*files)
        + '</style></head><body>'
        + body
        + '</body></html>'
    )


def esc(v):
    return (str(v) if v is not None else '').replace('&', '&amp;').replace('<', '&lt;').replace('>', '&gt;')


STATUS_TEXT = {10: '待装车', 20: '收运中', 30: '已完成', 90: '已取消'}
STATUS_CLASS = {30: 'tag-done', 20: 'tag-active', 10: 'tag-wait', 90: 'tag-off'}


def fmt_kg(v):
    try:
        n = float(v or 0)
    except (TypeError, ValueError):
        n = 0
    if n <= 0:
        return '0'
    return ('%.1ft' % (n / 1000)) if n >= 1000 else ('%dkg' % round(n))


def fmt_time(v):
    if not v:
        return ''
    m = re.match(r'(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})', v)
    if not m:
        return esc(v)
    return '%s-%s %s:%s' % (m.group(2), m.group(3), m.group(4), m.group(5))


# ---------------- 订单列表 ----------------
orders = json.load(io.open(os.path.join(OUT, 'orders.json'), encoding='utf-8'))['data']['list']

# 补两条不同状态的示例单（真实库只有 2 条已完成的）
demo = [
    dict(orders[0]),
    dict(orders[1]),
]
demo[1]['status'] = 20
demo[1]['pointCount'] = 3
demo[1]['totalWeight'] = None
demo[1]['stationNames'] = '阳光海岸、海湾一号'
demo[1]['loadAddress'] = '上海市奉贤区海湾旅游区海马路 128 弄 6 号'
demo.append(dict(orders[0]))
demo[2].update(id=9101, orderNo='GD20261204090001', status=10, pointCount=1,
               totalWeight=None, driverName='李四', stationNames='',
               planAddress='奉贤区柘林镇新寺社区 3 号楼', loadImages='[]',
               createdAt='2026-12-04T09:02:00+08:00')
demo.append(dict(orders[1]))
demo[3].update(id=9102, orderNo='GD20261203170003', status=90, driverName='王五',
               loadImages='[]', createdAt='2026-12-03T17:40:00+08:00')

cards = []
for o in demo:
    imgs = json.loads(o.get('loadImages') or '[]') or json.loads(o.get('images') or '[]') or []
    thumbs = imgs[:3]
    more = len(imgs) - 3 if len(imgs) > 3 else 0
    addr = o.get('planAddress') or o.get('loadAddress') or ''
    weight = '—' if o.get('totalWeight') is None else fmt_kg(o['totalWeight'])
    station = (('<span class="o-station ellipsis">%s</span>' % esc(o['stationNames']))
               if o.get('stationNames') else '<span class="o-station o-station-empty">未绑定站点</span>')
    thumb_html = ''
    if thumbs:
        thumb_html = '<div class="o-thumbs">' + ''.join(
            '<div class="o-thumb"><img src="%s%s"></div>' % (BASE, esc(p)) for p in thumbs)
        if more:
            thumb_html += '<div class="o-thumb o-thumb-more"><span>+%d</span></div>' % more
        thumb_html += '</div>'
    addr_html = ('<span class="o-addr ellipsis">%s</span>' % esc(addr)) if addr else ''
    cards.append(
        '<div class="o-card">'
        '<div class="o-head"><span class="o-no">%s</span>'
        '<span class="tag %s">%s</span></div>'
        '<div class="o-line"><span class="o-driver ellipsis">%s</span>%s</div>'
        '%s'
        '<div class="o-meta"><span class="o-meta-item">%d 个点位</span>'
        '<span class="o-dot">·</span><span class="o-meta-item">%s</span>'
        '<span class="o-dot">·</span><span class="o-meta-item">%s</span></div>'
        '%s</div>'
        % (esc(o['orderNo']), STATUS_CLASS.get(o['status'], ''), STATUS_TEXT.get(o['status'], '未知'),
           esc(o.get('driverName') or '未指派回收员'), station, addr_html,
           o.get('pointCount') or 0, weight, fmt_time(o.get('createdAt')), thumb_html)
    )

orders_body = (
    '<div class="page">'
    '<div class="filter-row">'
    '<span class="chip on">全部</span><span class="chip">待装车</span>'
    '<span class="chip">收运中</span><span class="chip">已完成</span><span class="chip">已取消</span></div>'
    '<div class="filter-row">'
    '<span class="chip chip-sm on">全部时间</span><span class="chip chip-sm">今日</span>'
    '<span class="chip chip-sm">近 7 天</span><span class="chip chip-sm">近 30 天</span></div>'
    '<div class="total-line"><span class="hint">共 4 条</span>'
    '<span class="hint">点开任意一单可查看作业回溯</span></div>'
    + ''.join(cards)
    + '<span class="hint more-hint">已经到底了</span>'
    '</div>'
)

io.open(os.path.join(OUT, 'orders.html'), 'w', encoding='utf-8').write(
    page_html(['pages/manager/orders/orders.wxss'], orders_body))

# ---------------- 作业回溯 ----------------
t = json.load(io.open(os.path.join(OUT, 'trace.json'), encoding='utf-8'))['data']
order = t['order']
loads = sorted(t['loads'], key=lambda x: x.get('pointSeq') or 0)

# 给点位补货物与照片：真实库里 goods 为空，排版要靠示例才能看出问题
SAMPLE_GOODS = [['旧沙发', '旧床垫', '旧衣柜'], ['旧电视', '旧冰箱']]
SAMPLE_PHOTOS = [
    ['/static/uploadfile/3396aa22-5833-4346-a646-d7d5f0d76f07.jpg',
     '/static/uploadfile/21b17307-f334-4930-b4d6-632b306965f5.jpg'],
    ['/static/uploadfile/3396aa22-5833-4346-a646-d7d5f0d76f07.jpg'],
]

point_cards = []
for i, l in enumerate(loads):
    goods = SAMPLE_GOODS[i % len(SAMPLE_GOODS)]
    photos = SAMPLE_PHOTOS[i % len(SAMPLE_PHOTOS)]
    src = '司机打卡' if l.get('dataSource') != 1 else '后台补录'
    cls = 'tag-active' if l.get('dataSource') != 1 else 'tag-admin'
    goods_html = ('<div class="goods-wrap">' + ''.join(
        '<span class="goods-chip">%s</span>' % esc(g) for g in goods) + '</div>')
    photo_html = ('<div class="photo-grid">' + ''.join(
        '<div class="photo"><img src="%s%s"></div>' % (BASE, esc(p)) for p in photos) + '</div>')
    station_html = ('<span class="p-station">%s</span>' % esc(l['stationName'])
                    if l.get('stationName') else '')
    point_cards.append(
        '<div class="card point-card">'
        '<div class="row-between"><span class="p-seq">第 %d 点位</span>'
        '<span class="tag %s">%s</span></div>%s'
        '<span class="p-addr">%s</span>'
        '<div class="p-meta"><span class="hint">%s</span><span class="hint">%d 张照片</span></div>'
        '%s%s</div>'
        % (l.get('pointSeq') or i + 1, cls, src, station_html,
           esc(l.get('address') or '未记录地址'), fmt_time(l.get('serverTime')),
           len(photos), goods_html, photo_html)
    )

s = t['settle']
settle_html = ''
if s:
    photos = SAMPLE_PHOTOS[0]
    settle_html = (
        '<div class="section-head"><span class="card-title no-mb">回场结算</span>'
        '<span class="hint">收运结束</span></div>'
        '<div class="card point-card">'
        '<div class="row-between"><span class="p-seq">回场 · %s</span>'
        '<span class="tag tag-active">司机打卡</span></div>'
        '<div class="kv"><span class="k">分拣站</span><span class="v">%s</span></div>'
        '<div class="kv"><span class="k">回场总重</span><span class="v strong">%s</span></div>'
        '<div class="photo-grid">%s</div></div>'
        % (fmt_time(s.get('serverTime')), esc(s.get('stationName') or '未记录'),
           fmt_kg(s.get('totalWeight')),
           ''.join('<div class="photo"><img src="%s%s"></div>' % (BASE, esc(p)) for p in photos))
    )

trace_head = (
    '<div class="page">'
    '<div class="t-head"><div class="row-between"><span class="t-no">%s</span>'
    '<span class="tag %s">%s</span></div>'
    '<div class="t-head-sub"><span class="t-driver">%s</span>'
    '<span class="t-dot">·</span><span class="t-time">2026-12-01 22:54</span></div>'
    '<span class="t-readonly">只读视图 · 修改请到后台电脑端操作</span></div>'
    '<div class="card"><span class="card-title">单据信息</span>'
    '<div class="kv"><span class="k">单据来源</span><span class="v">站点记录</span></div>'
    '<div class="kv"><span class="k">收运区域</span><span class="v">%s</span></div>'
    '<div class="kv"><span class="k">收运点位</span><span class="v">2 处</span></div>'
    '<div class="kv"><span class="k">总重量</span><span class="v strong">%s</span></div>'
    '<div class="kv"><span class="k">预约时间</span><span class="v">2026-12-01 15:00</span></div>'
    '<div class="kv"><span class="k">现场照片</span><span class="v">3 张</span></div>'
    '<div class="kv"><span class="k">备注</span><span class="v">编辑后</span></div></div>'
    '<div class="section-head"><span class="card-title no-mb">收运现场</span>'
    '<span class="hint">共 2 个点位</span></div>'
    % (esc(order['orderNo']), STATUS_CLASS.get(order['status'], ''), STATUS_TEXT.get(order['status'], ''),
       esc(t.get('driverName') or ''), esc(order.get('regionName') or ''),
       fmt_kg(s.get('totalWeight') if s else order.get('totalWeight')))
)

trace_body = (
    trace_head
    + ''.join(point_cards)
    + settle_html
    + '<div class="footer-row"><button class="text-btn">返回列表</button></div>'
    + '</div>'
)

io.open(os.path.join(OUT, 'trace.html'), 'w', encoding='utf-8').write(
    page_html(['pages/manager/trace/trace.wxss'], trace_body))

print('ok')
