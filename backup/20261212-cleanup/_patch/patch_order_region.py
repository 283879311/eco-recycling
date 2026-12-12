import io, os, shutil, time

ROOT = "/home/hp/go-admin/backend"
STAMP = ".bak-20261203-0640"

def backup(p):
    b = p + STAMP
    if not os.path.exists(b):
        shutil.copy2(p, b)
    return b

def read(p):
    return io.open(p, encoding="utf-8").read()

def write(p, s):
    io.open(p, "w", encoding="utf-8", newline="\n").write(s)

def sub(s, old, new, label):
    if s.count(old) != 1:
        raise SystemExit("MATCH FAIL [%s]: found %d" % (label, s.count(old)))
    return s.replace(old, new)

# ---------- 1) 订单模型加 5 个区域字段 ----------
p = ROOT + "/app/biz/models/biz_order.go"
s = read(p)
backup(p)
old = '''	Images      *string    `json:"images" gorm:"column:images;type:varchar(2000)"`
	TotalWeight *float64   `json:"totalWeight" gorm:"column:total_weight;type:decimal(10,2)"`
'''
new = '''	Images      *string    `json:"images" gorm:"column:images;type:varchar(2000)"`
	TotalWeight *float64   `json:"totalWeight" gorm:"column:total_weight;type:decimal(10,2)"`

	// 区域归属：录单/打卡时按现场站点自动推导，供后台按区县/乡镇筛单、按区域派单。
	// 存 biz_region.id 的字符串形式，与 biz_community.county_id/town_id 同口径。
	ProvinceId *string `json:"provinceId" gorm:"column:province_id;type:varchar(32)"`
	CityId     *string `json:"cityId" gorm:"column:city_id;type:varchar(32)"`
	CountyId   *string `json:"countyId" gorm:"column:county_id;type:varchar(32)"`
	TownId     *string `json:"townId" gorm:"column:town_id;type:varchar(32)"`
	RegionName *string `json:"regionName" gorm:"column:region_name;type:varchar(256)"`
'''
s = sub(s, old, new, "model fields")
write(p, s)

# ---------- 2) 后台录单：写完现场后推导区域 ----------
p = ROOT + "/app/biz/service/admin_service.go"
s = read(p)
backup(p)
old = '''		if err := replaceAdminSites(tx, int64(o.Id), sites, createBy); err != nil {
			return err
		}
'''
new = '''		if err := replaceAdminSites(tx, int64(o.Id), sites, createBy); err != nil {
			return err
		}
		// 现场站点确定后推导区域归属（第一个站点的区县/乡镇）。
		// 推导不出时订单区域留空，不阻断录单。
		if err := refreshOrderRegion(tx, int64(o.Id)); err != nil {
			return err
		}
'''
s = sub(s, old, new, "CreateOrder hook")

# ---------- 3) 后台改单：站点/司机可能变了，重算区域 ----------
old2 = '''		if req.Settle != nil {
			if err := upsertOrderSettle(tx, id, req.Settle, stationName, op.UserId); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
'''
new2 = '''		if req.Settle != nil {
			if err := upsertOrderSettle(tx, id, req.Settle, stationName, op.UserId); err != nil {
				return err
			}
		}
		// 现场或司机变了，区域归属跟着重算；解析不出区域时保留原值（不清空）
		if err := refreshOrderRegion(tx, id); err != nil {
			return err
		}
		return nil
	}); err != nil {
'''
s = sub(s, old2, new2, "UpdateOrder hook")
write(p, s)

# ---------- 4) 司机打卡：订单区域为空时补齐 ----------
p = ROOT + "/app/biz/service/clock_service.go"
s = read(p)
backup(p)
old = '''		// 首次打卡 10→20
'''
new = '''		// 订单还没有区域归属时，用本次（或首个）打卡站点的区域补上；
		// 已有归属则不动——后台录单时按计划站点定的区域是真意图，不被现场改掉。
		if err := fillOrderRegion(tx, int64(order.Id)); err != nil {
			return err
		}

		// 首次打卡 10→20
'''
s = sub(s, old, new, "clock hook")
write(p, s)

print("PATCH OK")
print("backups:")
for f in ["/app/biz/models/biz_order.go", "/app/biz/service/admin_service.go", "/app/biz/service/clock_service.go"]:
    print(" ", f + STAMP)
