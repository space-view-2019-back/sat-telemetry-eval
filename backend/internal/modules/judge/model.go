package judge

import "database/sql"

// Judge 对应 B_JUDGE 表（子数据源）— 指令判据
type Judge struct {
	JudgeGUID   int64          `db:"JUDGE_GUID"`
	ParentGUID  int64          `db:"PARENT_GUID"`
	JudgeCode   string         `db:"JUDGE_CODE"`
	StartTime   sql.NullString `db:"START_TIME"`
	TimeOut     sql.NullString `db:"TIME_OUT"`
	ExpText     sql.NullString `db:"EXP_TEXT"`
	IsEftSeq    sql.NullInt64  `db:"IS_EFT_SEQ"`
	InheritType sql.NullInt64  `db:"INHERIT_TYPE"`
	ModifyDate  sql.NullString `db:"MODIFY_DATE"`
	ModifyUser  sql.NullString `db:"MODIFY_USER"`
	ModifyDesc  sql.NullString `db:"MODIFY_DESC"`
	CmdGUID     int64          `db:"CMD_GUID"`
	PrenexFlag  sql.NullInt64  `db:"PRENEXFLAG"` // 前后判标志：0-前判，1-后判
}

// Command 对应 B_COMMAND 表（子数据源）
type Command struct {
	CmdGUID int64  `db:"CMD_GUID"`
	CmdCode string `db:"CMD_CODE"`
	CmdName string `db:"CMD_NAME"`
}

// JudgeItem 对应 B_JUDGE_ITEM 表（子数据源）— 判读项/参数
type JudgeItem struct {
	GUID          int64              `db:"GUID"`
	JudgeGUID     int64              `db:"JUDGE_GUID"`
	AlgorithmGUID int64              `db:"ALGORITHM_GUID"`
	ItemDesc      sql.NullString     `db:"ITEM_DESC"`
	Values        [20]sql.NullString // VALUE01~VALUE20
	OrderBy       sql.NullInt64      `db:"ORDER_BY"`
	InheritType   sql.NullInt64      `db:"INHERIT_TYPE"` // 继承类型：2000-共有，2001-私有
}

// Algorithm 对应 B_ALGORITHM 表（HT2_GLOBAL 主数据源）
type Algorithm struct {
	AlgorithmGUID    int64          `db:"ALGORITHM_GUID"`
	AlgorithmName    string         `db:"ALGORITHM_NAME"`
	AlgorithmFun     sql.NullString `db:"ALGORITHM_FUN"`
	AlgorithmUseType int64          `db:"ALGORITHM_USETYPE"`
	AlgorithmDesc    sql.NullString `db:"ALGORITHM_DESC"`
}

// UsuJudge 对应 B_USU_JUDGE 表（常监视判读-模拟量）
type UsuJudge struct {
	GUID           int64              `db:"GU_ID"`
	ParentGUID     int64              `db:"PARENT_GUID"`
	JugCode        string             `db:"JUG_CODE"`
	AlgGUID        int64              `db:"ALG_GUID"`
	JugDesc        sql.NullString     `db:"JUG_DESC"`
	IsEftSeq       sql.NullInt64      `db:"IS_EFT_SEQ"`
	Values         [20]sql.NullString // VALUE01~VALUE20
	JudgeClassGUID sql.NullInt64      `db:"B_JUDGE_CLASS_GUID"`
}

// NoCmdJudge 对应 B_NOCMD_JUDGE 表（常监视判读-数字量/状态）
type NoCmdJudge struct {
	GUID           int64              `db:"GU_ID"`
	ParentGUID     int64              `db:"PARENT_GUID"`
	JugCode        string             `db:"JUG_CODE"`
	AlgGUID        int64              `db:"ALG_GUID"`
	JugDesc        sql.NullString     `db:"JUG_DESC"`
	IsEftSeq       sql.NullInt64      `db:"IS_EFT_SEQ"`
	TimeOut        sql.NullString     `db:"TIME_OUT"`
	Values         [20]sql.NullString // VALUE01~VALUE20
	JudgeClassGUID sql.NullInt64      `db:"B_JUDGE_CLASS_GUID"`
}

// JudgeClass 对应 B_JUDGE_CLASS 表（判读分类）
type JudgeClass struct {
	GUID      int64  `db:"B_JUDGE_CLASS_GUID"`
	ClassName string `db:"JUDGE_CLASS_NAME"`
	ClassType int64  `db:"JUDGE_CLASS_TYPE"`
}

// StyleInfo 对应 G_STYLE 表（型号信息）
type StyleInfo struct {
	StyleGUID int64  `json:"styleGUID,string"`
	StyleCode string `json:"styleCode"`
	StyleName string `json:"styleName"`
}

// ParaClass 对应 B_PARA_CLASS 表（子数据源）— 参数包
type ParaClass struct {
	ParaClassGUID int64          `db:"PARA_CLASS_GUID"`
	ParentGUID    int64          `db:"PARENT_GUID"` // 关联 B_SYS_CLASS.GU_ID
	StyleGUID     sql.NullInt64  `db:"STYLE_GUID"`
	ClassName     string         `db:"CLASS_NAME"`
	ModifyDesc    sql.NullString `db:"MODIFY_DESC"`
}

// SysClass 对应 B_SYS_CLASS 表（子数据源）— 系统分类
type SysClass struct {
	GUID       int64          `db:"GU_ID"`
	SYSName    string         `db:"SYS_NAME"`
	SYSCode    string         `db:"SYS_CODE"`
	ModifyDesc sql.NullString `db:"MODIFY_DESC"`
}

// CmdClass 对应 B_CMD_CLASS 表（子数据源）— 指令分类（指令判读的参数包）
type CmdClass struct {
	CmdClassGUID     int64          `db:"CMD_CLASS_GUID"`
	ParentGUID       int64          `db:"PARENT_GUID"`      // 关联 B_SYS_CLASS.GU_ID
	StyleGUID        int64          `db:"STYLE_GUID"`
	CmdClassName     sql.NullString `db:"CMD_CLASS_NAME"`    // 分类代号
	InheritType      sql.NullInt64  `db:"INHERIT_TYPE"`
	CmdClassDesc     sql.NullString `db:"CMD_CLASS__DESC"`
	UpdateTime       sql.NullString `db:"UPDATE_TIME"`
	UpdateUserGUID   sql.NullInt64  `db:"UPDATEUSER_GUID"`
	CmdClassOtherName sql.NullString `db:"CMD_CLASS_OTHERNAME"` // 指令分类名称
}
