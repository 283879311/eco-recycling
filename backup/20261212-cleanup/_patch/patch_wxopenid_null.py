import io, os, shutil

PATH = "/home/hp/go-admin/backend/app/admin/models/sys_user.go"
BAK = PATH + ".bak-20261202-2308"

OLD = (
    '\tWxOpenid    string     `json:"-" gorm:"column:wx_openid;size:64;comment:微信openid"`\n'
    '\tWxUnionid   string     `json:"-" gorm:"column:wx_unionid;size:64;comment:微信unionid"`\n'
)
NEW = (
    '\t// default:null 不能省：wx_openid 上是单列唯一索引，普通账号的零值会被写成\n'
    '\t// 空串，建第二个非微信账号就撞 Duplicate entry \'\'。带 default 后 GORM 对零值\n'
    '\t// 直接省略该列，由数据库补 NULL，而唯一索引允许多个 NULL。\n'
    '\tWxOpenid    string     `json:"-" gorm:"column:wx_openid;size:64;default:null;comment:微信openid"`\n'
    '\tWxUnionid   string     `json:"-" gorm:"column:wx_unionid;size:64;default:null;comment:微信unionid"`\n'
)

with io.open(PATH, "r", encoding="utf-8") as f:
    src = f.read()

if src.count(OLD) != 1:
    print("ABORT: anchor matched %d times" % src.count(OLD))
    raise SystemExit(1)

if not os.path.exists(BAK):
    shutil.copy2(PATH, BAK)
    print("backup -> " + BAK)

with io.open(PATH, "w", encoding="utf-8", newline="\n") as f:
    f.write(src.replace(OLD, NEW))
print("patched wx_openid to default:null")
