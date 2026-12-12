package global

const (
	// Version go-admin version info
	Version = "2.4.0"
)

var (
	// Dialect 数据库方言
	//
	// Deprecated: common/dto.MakeCondition stopped reading this after PRD
	// 006 F2/F5 - it now takes the dialect from the *gorm.DB passed to the
	// scope it returns instead of this process-wide variable. Dialect is
	// still set (common/database/initialize.go) and still readable for fork
	// code that reads it directly, but it is no longer this framework's own
	// path to the current SQL dialect.
	Dialect string
)
