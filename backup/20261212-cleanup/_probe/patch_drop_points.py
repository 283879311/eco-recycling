import io
import sys

ROOT = '/home/hp/go-admin'


def patch(path, pairs):
    full = ROOT + '/' + path
    t = io.open(full, encoding='utf-8').read()
    for old, new in pairs:
        n = t.count(old)
        if n != 1:
            print('FAIL %s: count=%d for %r' % (path, n, old[:70]))
            sys.exit(1)
        t = t.replace(old, new)
    io.open(full, 'w', encoding='utf-8').write(t)
    print('patched', path)


# 1) 站点页：删「积分」列 + 那条已经过时的注释
patch('web/src/views/biz/setting/community.vue', [
    ('    <el-table-column :label="$t(\'biz.setting.stationPoints\')" prop="points" min-width="70" align="right" />\n', ''),
    ('    // 积分不再由表单维护：提交体不带 points，后端指针字段编辑时保持原值、新增落 0\n', ''),
])

# 2) 语言包：删 stationPoints 词条
patch('web/src/lang/zh-CN/biz.ts', [
    ("    stationPoints: '积分',\n", ''),
])
patch('web/src/lang/en-US/biz.ts', [
    ("    stationPoints: 'Points',\n", ''),
])

# 3) 前端类型：删两个死字段
patch('web/src/api/bizSetting.ts', [
    ('  /** 后端是 *int，空值序列化成 null */\n  points?: number | null\n', ''),
    ('  points?: number\n', ''),
])

# 4) 后端模型：删 Points 字段
patch('backend/app/biz/models/biz_community.go', [
    ('	// 以下字段对应后台「站点管理」列表截图：类型 / 编号 / 积分 / 区域 / 地址。\n',
     '	// 以下字段对应后台「站点管理」列表截图：类型 / 编号 / 区域 / 地址。\n'),
    ('	// Points 用指针：GORM Updates(struct) 会跳过 Go 零值，积分归零必须能写进库。\n	Points       *int     `json:"points" gorm:"default:0;comment:积分"`\n', ''),
])

# 5) DTO：删 Points 字段与赋值
patch('backend/app/biz/dto/community_dto.go', [
    ('	Points       *int     `json:"points" comment:"积分"`\n', ''),
    ('		Points:       s.Points,\n', ''),
])

print('ALL_OK')
