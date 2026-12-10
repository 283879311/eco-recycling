package models

import (
	"time"

	"go-admin/common/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 用户归属类型。只决定该账号在「用户管理」还是「员工管理」里维护，
// 不参与鉴权——能不能登后台看角色 + Casbin，能不能打卡看回收人员端角色闸。
const (
	UserTypeSystem  = 1 // 系统用户：平台/后台管理账号
	UserTypeCompany = 2 // 公司员工：站点与现场人员
)

type SysUser struct {
	UserId   int    `gorm:"primaryKey;autoIncrement;comment:编码"  json:"userId"`
	Username string `json:"username" gorm:"size:64;comment:用户名"`
	Password string `json:"-" gorm:"size:128;comment:密码"`
	NickName string `json:"nickName" gorm:"size:128;comment:昵称"`
	Phone    string `json:"phone" gorm:"size:11;comment:手机号"`
	RoleId   int    `json:"roleId" gorm:"size:20;comment:角色ID"`
	// UserType 归属类型：1 系统用户（平台/后台管理账号）、2 公司员工（站点与现场人员）。
	//
	// 它只决定这个人在「用户管理」还是「员工管理」里维护，不参与任何鉴权：
	// 能不能登后台由角色 + Casbin 决定，能不能打卡由回收人员端角色闸决定。加这个
	// 字段是为了让两个页面的可见范围不重叠，而不是再造一套权限体系。
	//
	// default:2 仅作兜底；后台账号在写入侧显式写 1，员工一律显式写 2。
	UserType int    `json:"userType" gorm:"column:user_type;type:tinyint;not null;default:2;comment:1系统用户 2公司员工"`
	Salt     string `json:"-" gorm:"size:255;comment:加盐"`
	Avatar   string `json:"avatar" gorm:"size:255;comment:头像"`
	Sex      string `json:"sex" gorm:"size:255;comment:性别"`
	Email    string `json:"email" gorm:"size:128;comment:邮箱"`
	DeptId   int    `json:"deptId" gorm:"size:20;comment:部门"`
	PostId   int    `json:"postId" gorm:"size:20;comment:岗位"`
	Remark   string `json:"remark" gorm:"size:255;comment:备注"`
	Status   string `json:"status" gorm:"size:4;comment:状态"`
	// StaffNo 员工编号（YG001），只给回收员分配，后台账号为空。
	//
	// 姓名改为选填后，后台审核、选取员工、口头对人都需要一个不依赖姓名的标识；
	// 它同时是回收人员端的第三种登录标识（账号 / 手机号 / 员工编号）。
	// 编号由 createWithStaffNo 生成，不可手工指定，也不随账号删除而回收。
	StaffNo string `json:"staffNo" gorm:"column:staff_no;size:16;comment:员工编号"`
	// 微信身份与审核状态：小程序端自助注册的回收员走这两组字段。
	//
	// WxOpenid / WxUnionid 打 json:"-" 是刻意的：openid 是身份凭据，出现在任何
	// 后台响应里都等于把一个可顶替登录的标识交给前端缓存。审核状态的读取一律
	// 走专门的白名单 DTO（dto.BizStaffItem）。
	//
	// audit_status 的 default:1 是为了让后台「员工管理」新建的账号仍然直接可用：
	// GORM 在 Create 时对带 default 的零值字段会从 INSERT 里省略，由数据库补 1；
	// 否则后台每加一个员工都会变成「待审核」，登录被审核中间件挡掉。
	// default:null 不能省：wx_openid 上是单列唯一索引，普通账号的零值会被写成
	// 空串，建第二个非微信账号就撞 Duplicate entry ''。带 default 后 GORM 对零值
	// 直接省略该列，由数据库补 NULL，而唯一索引允许多个 NULL。
	// WxNickName 微信昵称。与 NickName（姓名）是并存关系，不是替代关系：
	// 姓名由后台维护（审核、选取员工、对账以它为准），昵称由回收人员在小程序个人中心
	// 用「头像昵称填写能力」（input type="nickname"）自助填写——微信自 2022-10-25
	// 起不再允许静默获取昵称，只能由用户点一下确认。展示时姓名优先，姓名空才用它。
	WxNickName  string     `json:"wxNickName" gorm:"column:wx_nick_name;size:64;default:null;comment:微信昵称"`
	WxOpenid    string     `json:"-" gorm:"column:wx_openid;size:64;default:null;comment:微信openid"`
	WxUnionid   string     `json:"-" gorm:"column:wx_unionid;size:64;default:null;comment:微信unionid"`
	AuditStatus int        `json:"auditStatus" gorm:"column:audit_status;default:1;comment:审核状态 0待审核 1通过 2驳回"`
	AuditRemark string     `json:"auditRemark" gorm:"column:audit_remark;size:255;comment:审核意见"`
	AuditAt     *time.Time `json:"auditAt" gorm:"column:audit_at;comment:审核时间"`
	AuditBy     int        `json:"auditBy" gorm:"column:audit_by;comment:审核人ID"`
	DeptIds     []int      `json:"deptIds" gorm:"-"`
	PostIds     []int      `json:"postIds" gorm:"-"`
	RoleIds     []int      `json:"roleIds" gorm:"-"`
	Dept        *SysDept   `json:"dept"`
	models.ControlBy
	models.ModelTime
}

func (*SysUser) TableName() string {
	return "sys_user"
}

func (e *SysUser) Generate() models.ActiveRecord {
	o := *e
	return &o
}

func (e *SysUser) GetId() interface{} {
	return e.UserId
}

// Encrypt hashes Password, unless it already holds a hash.
//
// The hooks below run on whatever is in the struct, and a user read from the
// database carries the stored hash in that field. Hashing it again produces a
// hash of a hash, and the password that user knows no longer matches anything:
// they cannot log in, and nothing reports an error. The only thing preventing
// that today is an Omit("password") on the one update that loads a user first,
// which makes every other write to this model one line away from destroying
// credentials.
//
// bcrypt.Cost parses a hash and fails on anything else, so it distinguishes
// the two cases without the call site having to say which it is. The cost is
// that a password which is itself a well-formed bcrypt hash would be stored
// unchanged - a 60-character string beginning "$2a$", not something a person
// types, and it grants whoever set it no access they did not already have.
func (e *SysUser) Encrypt() error {
	if e.Password == "" {
		return nil
	}
	if _, err := bcrypt.Cost([]byte(e.Password)); err == nil {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(e.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	e.Password = string(hash)
	return nil
}

func (e *SysUser) BeforeCreate(_ *gorm.DB) error {
	return e.Encrypt()
}

func (e *SysUser) BeforeUpdate(_ *gorm.DB) error {
	return e.Encrypt()
}

func (e *SysUser) AfterFind(_ *gorm.DB) error {
	e.DeptIds = []int{e.DeptId}
	e.PostIds = []int{e.PostId}
	e.RoleIds = []int{e.RoleId}
	return nil
}
