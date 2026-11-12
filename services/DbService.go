package services

import (
	"HiDnsLog/models"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hicode0101/go-logger"
	"github.com/hicode0101/go-sqlite"
	"github.com/hicode0101/go-utils/utils"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	gormlogger "gorm.io/gorm/logger"
)

// 数据库类型常量（config.json 的 DbType 取值）
const (
	//DbTypeSQLite SQLite（默认，零配置，文件固定为 data/hidns.db）
	DbTypeSQLite = "sqlite"
	//DbTypeMySQL MySQL
	DbTypeMySQL = "mysql"
	//DbTypePostgres PostgreSQL
	DbTypePostgres = "postgres"
)

// DbService 数据库服务：负责数据库连接（SQLite / MySQL / PostgreSQL，见 DbType 配置）、
// 建表迁移与默认数据初始化。
// 全局连接句柄经 DbS.ORM() 提供给各业务 Service，controller 禁止直接持有 *gorm.DB
type DbService struct {
	orm *gorm.DB
}

// ORM 获取全局 gorm 句柄
func (_self *DbService) ORM() *gorm.DB {
	return _self.orm
}

// maskDsn 日志输出用的 DSN 脱敏：把 user:password@ 中的密码段替换为 ****
func maskDsn(dsn string) string {
	i := strings.Index(dsn, ":")
	j := strings.LastIndex(dsn, "@")
	if i < 0 || j <= i {
		return dsn
	}
	return dsn[:i+1] + "****" + dsn[j:]
}

// NormalizedDbType 归一化数据库类型：空值或未知值统一按 sqlite 处理，
// postgresql 双写归一化为 postgres（展示与日志一致）
func (_self *DbService) NormalizedDbType() string {
	switch strings.ToLower(strings.TrimSpace(ConfigS.DbType)) {
	case DbTypeMySQL:
		return DbTypeMySQL
	case DbTypePostgres, "postgresql":
		return DbTypePostgres
	default:
		return DbTypeSQLite
	}
}

// DbTarget 数据库连接目标描述（日志与系统设置展示用）：mysql/postgres 为脱敏 DSN，sqlite 为文件路径
func (_self *DbService) DbTarget() string {
	if dbType := _self.NormalizedDbType(); dbType != DbTypeSQLite {
		return maskDsn(ConfigS.DbUrl)
	}
	return resolveDataPath(filepath.Join("data", "hidns.db"))
}

// Init 按配置建立数据库连接、迁移表结构并初始化默认数据（在 InitServices.go 的 init() 中调用）。
// 数据库仅由 config.json 的 DbType + DbUrl 控制：默认 SQLite（不识别 DbUrl），
// 切换 MySQL / PostgreSQL 配置标准 DSN 后重启即可，首次启动自动建表
func (_self *DbService) Init() {
	//GORM 默认慢查询日志噪音大，收敛为仅错误级别
	gormConfig := &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Error)}

	dbType := _self.NormalizedDbType()

	var err error
	var readyLog string

	switch dbType {
	case DbTypeMySQL:
		if strings.TrimSpace(ConfigS.DbUrl) == "" {
			logger.Error("DbType=mysql requires DbUrl (e.g. user:pass@tcp(127.0.0.1:3306)/hidns?charset=utf8mb4&parseTime=True&loc=Local)")
			panic("DbType=mysql requires DbUrl (standard DSN)")
		}
		_self.orm, err = gorm.Open(mysql.Open(ConfigS.DbUrl), gormConfig)
		readyLog = DbTypeMySQL + " " + maskDsn(ConfigS.DbUrl)
	case DbTypePostgres:
		if strings.TrimSpace(ConfigS.DbUrl) == "" {
			logger.Error("DbType=postgres requires DbUrl (e.g. postgres://user:pass@127.0.0.1:5432/hidns?sslmode=disable)")
			panic("DbType=postgres requires DbUrl (standard DSN)")
		}
		_self.orm, err = gorm.Open(postgres.Open(ConfigS.DbUrl), gormConfig)
		readyLog = DbTypePostgres + " " + maskDsn(ConfigS.DbUrl)
	default:
		dbPath := resolveDataPath(filepath.Join("data", "hidns.db"))

		//确保数据目录存在
		if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
			if mkErr := os.MkdirAll(dir, os.ModePerm); mkErr != nil {
				logger.Error("Create data dir error: ", mkErr)
				panic(mkErr)
			}
		}

		//SQLite 单写者模型：开启 WAL 提升读写并发，busy_timeout 缓解
		//DNS 日志写入与控制台操作并发时的 database is locked 问题
		dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
		_self.orm, err = gorm.Open(sqlite.Open(dsn), gormConfig)
		readyLog = dbPath
	}

	if err != nil {
		logger.Error("Open database ("+dbType+") error: ", err)
		panic(err)
	}

	if err := _self.orm.AutoMigrate(&models.SysUser{}, &models.SysLog{}, &models.DomainDns{}, &models.DnsLog{}, &models.HttpSite{}, &models.HttpLog{}); err != nil {
		logger.Error("AutoMigrate error: ", err)
		panic(err)
	}

	_self.seedDefaultAdmin()
	_self.seedDefaultHttpSite()
	log.Println("[DbService] database ready: ", readyLog)
}

// seedDefaultAdmin 用户表为空时创建默认超级管理员 hidns / 123456（首次登录后应立即修改密码）
func (_self *DbService) seedDefaultAdmin() {
	var count int64
	_self.orm.Model(&models.SysUser{}).Count(&count)
	if count > 0 {
		return
	}

	now := time.Now()
	admin := &models.SysUser{
		UserName:   "hidns",
		NickName:   "Administrator",
		PassWord:   utils.Crypto.MD5("123456"),
		Status:     1,
		SuperUser:  true,
		CreateTime: now,
		LastUpdate: now,
	}

	if err := _self.orm.Create(admin).Error; err != nil {
		logger.Error("Seed default admin error: ", err)
		return
	}

	logger.Info("Default admin created: hidns / 123456 (change it after first login)")
}

// seedDefaultHttpSite 站点表为空时插入默认兜底站点：<default> 主机头 + HTTP 监听 +
// text 站点（响应 OK / text/plain / 状态码 200），不记录请求日志、默认启用。
// 保证部署后未配置任何站点时，捕获监听也有兜底路由可命中
func (_self *DbService) seedDefaultHttpSite() {
	var count int64
	_self.orm.Model(&models.HttpSite{}).Count(&count)
	if count > 0 {
		return
	}

	now := time.Now()
	site := &models.HttpSite{
		HostName:   HttpSiteDefaultHost,
		ListenType: HttpSiteListenHTTP,
		SType:      HttpSiteTypeText,
		Text: &models.TextConfig{
			TextContent: "OK",
			ContentType: "text/plain",
			StatusCode:  200,
		},
		NeedLog:    true,
		Enabled:    true,
		CreateTime: now,
		LastUpdate: now,
	}

	if err := _self.orm.Create(site).Error; err != nil {
		logger.Error("Seed default http site error: ", err)
		return
	}

	logger.Info("Default http site created: <default> / HTTP text site (200 OK)")
}

// ---------- 系统用户 ----------

// GetSysUserByUserName 按用户名查询用户，未命中返回 nil
func (_self *DbService) GetSysUserByUserName(userName string) *models.SysUser {
	sysUser := new(models.SysUser)
	result := _self.orm.Take(sysUser, "UserName = ?", userName)
	if result.Error != nil {
		return nil
	}
	return sysUser
}

// CountSuperUser 统计超级管理员数量
func (_self *DbService) CountSuperUser() int64 {
	var count int64
	_self.orm.Model(&models.SysUser{}).Where("SuperUser = ?", true).Count(&count)
	return count
}

// ChangePwdByUserName 修改用户密码
func (_self *DbService) ChangePwdByUserName(userName, newPassword string) error {
	result := _self.orm.Model(&models.SysUser{}).Where("UserName = ?", userName).Update("PassWord", newPassword)
	return result.Error
}

// GetSysUserByUserId 按用户 ID 查询用户，未命中返回 nil
func (_self *DbService) GetSysUserByUserId(userId int64) *models.SysUser {
	sysUser := new(models.SysUser)
	result := _self.orm.Take(sysUser, "UserId = ?", userId)
	if result.Error != nil {
		return nil
	}
	return sysUser
}

// SaveSysUser 新增系统用户（调用方须先完成用户名查重与密码 MD5，用户名唯一由索引兜底）
func (_self *DbService) SaveSysUser(entity *models.SysUser) error {
	return _self.orm.Create(entity).Error
}

// UpdateSysUser 编辑用户基础字段（用户名/昵称/密码）；passWord 为空时保持原密码
func (_self *DbService) UpdateSysUser(userId int64, userName, nickName, passWord string) error {
	updates := map[string]interface{}{
		"UserName":   userName,
		"NickName":   nickName,
		"LastUpdate": time.Now(),
	}
	if len(passWord) > 0 {
		updates["PassWord"] = passWord
	}
	result := _self.orm.Model(&models.SysUser{}).Where("UserId = ?", userId).Updates(updates)
	return result.Error
}

// UpdateSysUserStatus 更新用户启用状态（0 禁用 1 启用）
func (_self *DbService) UpdateSysUserStatus(userId int64, status int) error {
	result := _self.orm.Model(&models.SysUser{}).Where("UserId = ?", userId).Updates(map[string]interface{}{
		"Status":     status,
		"LastUpdate": time.Now(),
	})
	return result.Error
}

// DeleteSysUser 删除系统用户（超级管理员在 controller 层拦截，不落库删除）
func (_self *DbService) DeleteSysUser(userId int64) error {
	result := _self.orm.Where("UserId = ?", userId).Delete(&models.SysUser{})
	return result.Error
}

// ListSysUserByPage 分页查询系统用户
func (_self *DbService) ListSysUserByPage(pageParam models.PageParam, userName string) *models.PageData {
	var entities []*models.SysUser

	db := _self.orm.Model(&models.SysUser{})
	if len(userName) > 0 {
		db = db.Where("UserName like ?", "%"+userName+"%")
	}

	pageData := pageQuery(db, pageParam, "UserId", &entities)
	return pageData
}

// ---------- 系统日志 ----------

// SaveSysLog 写入系统操作日志
func (_self *DbService) SaveSysLog(userId int64, userName string, logType int, ip string, logDesc string) {
	sysLog := &models.SysLog{
		UserId:   userId,
		UserName: userName,
		IpAddr:   ip,
		LogDesc:  logDesc,
		LogTime:  time.Now(),
		LogType:  logType,
	}

	if err := _self.orm.Create(sysLog).Error; err != nil {
		logger.Error("SaveSysLog error: ", err)
	}
}

// ListSysLogByPage 分页查询系统日志
func (_self *DbService) ListSysLogByPage(pageParam models.PageParam, logDesc string) *models.PageData {
	var entities []*models.SysLog

	db := _self.orm.Model(&models.SysLog{})
	if len(logDesc) > 0 {
		db = db.Where("LogDesc like ?", "%"+logDesc+"%")
	}

	pageData := pageQuery(db, pageParam, "LogId", &entities)
	return pageData
}

// CleanExpiredLogs 清理超过保留期的日志，防止日志表无限膨胀拖垮 SQLite
func (_self *DbService) CleanExpiredLogs(retentionDays int) {
	if retentionDays <= 0 {
		//未配置时默认保留 30 天
		retentionDays = 30
	}

	cutoff := time.Now().AddDate(0, 0, -retentionDays)

	if err := _self.orm.Where("LogTime < ?", cutoff).Delete(&models.DnsLog{}).Error; err != nil {
		logger.Error("Clean t_dns_log error: ", err)
	}
	if err := _self.orm.Where("LogTime < ?", cutoff).Delete(&models.HttpLog{}).Error; err != nil {
		logger.Error("Clean t_http_log error: ", err)
	}
	if err := _self.orm.Where("LogTime < ?", cutoff).Delete(&models.SysLog{}).Error; err != nil {
		logger.Error("Clean t_sys_log error: ", err)
	}
}

// pageQuery 分页查询的通用收尾：计数、排序、切片，返回统一分页结构
func pageQuery(db *gorm.DB, pageParam models.PageParam, defaultSort string, entities interface{}) *models.PageData {
	var totalRows int64
	db.Count(&totalRows)

	if len(pageParam.Sort) == 0 {
		pageParam.Sort = defaultSort
	}
	db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: pageParam.Sort}, Desc: pageParam.Direction != "ASC"})

	if pageParam.PIndex < 1 {
		pageParam.PIndex = 1
	}
	if pageParam.PSize < 1 {
		pageParam.PSize = 10
	}

	db.Limit(pageParam.PSize).Offset((pageParam.PIndex - 1) * pageParam.PSize).Find(entities)

	return &models.PageData{
		PIndex:    pageParam.PIndex,
		PSize:     pageParam.PSize,
		TotalRows: totalRows,
		Pages:     utils.Page.TotalPage(totalRows, int64(pageParam.PSize)),
		Data:      entities,
	}
}
