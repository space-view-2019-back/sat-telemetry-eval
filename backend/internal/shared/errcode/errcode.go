package errcode

// errcode.go - 错误码集中维护
// 错误码按模块分段

const (
	// 通用错误 1xxxx
	Success = 0
	ParamError = 10001

	// Auth 模块 2xxxx
	AuthInvalidToken = 20001
	AuthTokenExpired = 20002
	AuthUnauthorized = 20003

	// Document 模块 3xxxx
	DocumentNotFound = 30001
	DocumentStatusError = 30002

	// File 模块 4xxxx
	FileNotFound = 40001
	FileUploadError = 40002

	// Review 模块 5xxxx
	ReviewNotFound = 50001
	ReviewStatusError = 50002

	// Archive 模块 6xxxx
	ArchiveNotFound = 60001

	// Template/User 模块 7xxxx
	UserNotFound = 70001
	TemplateNotFound = 70002

	// Audit 模块 8xxxx
	AuditLogError = 80001

	// Judge 模块 10xxxx
	JudgeDatasourceNotFound = 100001
	JudgeQueryFailed        = 100002
	JudgeNotFound           = 100003

	// 系统错误 9xxxx
	InternalError = 90001
	DatabaseError = 90002
)
