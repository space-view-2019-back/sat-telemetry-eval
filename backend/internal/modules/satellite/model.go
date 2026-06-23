package satellite

// Satellite 对应 G_SATELITE 表
type Satellite struct {
	ID        int64  `db:"SATELITE_GUID"`
	ParentID  int64  `db:"PARENT_GUID"`
	Name      string `db:"SATELITE_NAME"`
	Code      string `db:"SATELITE_CODE"`
	SerialNum int64  `db:"SATELITE_SERIALNUM"`
	DbName    string `db:"SATELITE_DB_NAME"`
}

// Style 对应 G_STYLE 表
// 注意: SYTLE_DB_PASS 列名存在拼写错误（数据库原始列名），必须保持一致
type Style struct {
	ID          int64  `db:"STYLE_GUID"`
	Name        string `db:"STYLE_NAME"`
	Code        string `db:"STYLE_CODE"`
	SerialNum   int    `db:"STYLE_SERIALNUM"`
	Desc        string `db:"STYLE_DESC"`
	DbName      string `db:"STYLE_DB_NAME"`
	DbIP        string `db:"STYLE_DB_IP"`
	DbPort      int    `db:"STYLE_DB_PORT"`
	DbUser      string `db:"STYLE_DB_USER"`
	SytleDBPass string `db:"SYTLE_DB_PASS"`
}

// Bath 对应 G_BATH 表
type Bath struct {
	ID        int64  `db:"BATH_GUID"`
	StyleID   int64  `db:"STYLE_GUID"`
	Name      string `db:"BATH_NAME"`
	Code      string `db:"BATH_CODE"`
	SerialNum int    `db:"BATH_SERIALNUM"`
}
