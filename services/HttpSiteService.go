package services

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"HiDnsLog/models"

	"github.com/hicode0101/go-logger"
	"gorm.io/gorm/clause"
)

// HttpSiteService HTTP 站点配置业务服务：
// 所有站点写操作统一经由本服务，controller 禁止直接持有 gorm；
// 写成功后由调用方（HttpApiCtrl）触发 HttpCaptureS.Restart 使配置生效
type HttpSiteService struct {
}

// NormalizeHttpHostName 站点主机头归一化：小写 + 去端口；
// <default> 兜底主机头原样保留
func NormalizeHttpHostName(hostName string) string {
	hostName = strings.ToLower(strings.TrimSpace(hostName))
	if hostName == HttpSiteDefaultHost {
		return hostName
	}
	//HTTP 请求头 Host 可能带端口，配置存储统一去端口
	if strings.Contains(hostName, ":") {
		hostName = strings.Split(hostName, ":")[0]
	}
	return hostName
}

// SaveOrUpdate 新增或更新站点：唯一键为 (ListenType, HostName)，
// 同一主机头可同时存在于 HTTP 与 HTTPS 两个监听上
func (_self *HttpSiteService) SaveOrUpdate(httpSite *models.HttpSite) (*models.HttpSite, error) {
	httpSite.HostName = NormalizeHttpHostName(httpSite.HostName)

	//同一监听（同协议同端口）下只允许一个 <default> 默认站点：
	//已存在且不是当前正在编辑的记录时拒绝保存，避免默认站点被静默覆盖
	if httpSite.HostName == HttpSiteDefaultHost {
		if exist := _self.FindByHost(httpSite.ListenType, HttpSiteDefaultHost); exist != nil && exist.SiteId != httpSite.SiteId {
			return nil, fmt.Errorf("default site already exists for listen %s", httpSite.ListenType)
		}
	}

	entity := _self.FindByHost(httpSite.ListenType, httpSite.HostName)
	if entity == nil {
		//新增
		httpSite.CreateTime = time.Now()
		httpSite.LastUpdate = time.Now()
		if err := DbS.ORM().Create(httpSite).Error; err != nil {
			return nil, err
		}
		entity = httpSite
	} else {
		//更新
		entity.SType = httpSite.SType
		entity.Static = httpSite.Static
		entity.Text = httpSite.Text
		entity.Redirect = httpSite.Redirect
		entity.CertFile = httpSite.CertFile
		entity.KeyFile = httpSite.KeyFile
		entity.NeedLog = httpSite.NeedLog
		entity.Enabled = httpSite.Enabled
		entity.LastUpdate = time.Now()
		if err := DbS.ORM().Save(entity).Error; err != nil {
			return nil, err
		}
	}

	return entity, nil
}

// Delete 按主键删除站点。返回 (是否删除到数据, 错误)
func (_self *HttpSiteService) Delete(siteId int64) (bool, error) {
	result := DbS.ORM().Delete(&models.HttpSite{}, siteId)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

// FindByHost 按 (监听类型, 主机头) 查站点
func (_self *HttpSiteService) FindByHost(listenType string, hostName string) *models.HttpSite {
	if listenType == "" || hostName == "" {
		return nil
	}

	entity := new(models.HttpSite)
	result := DbS.ORM().Take(entity, "ListenType = ? AND HostName = ?", listenType, NormalizeHttpHostName(hostName))
	if result.Error != nil {
		return nil
	}
	return entity
}

// FindById 按主键查站点
func (_self *HttpSiteService) FindById(siteId int64) *models.HttpSite {
	entity := new(models.HttpSite)
	result := DbS.ORM().Take(entity, "SiteId = ?", siteId)
	if result.Error != nil {
		return nil
	}
	return entity
}

// ListByPage 分页查询站点（host 关键字 like 筛选）
func (_self *HttpSiteService) ListByPage(pageParam models.PageParam, host string) *models.PageData {
	var entities []*models.HttpSite

	db := DbS.ORM().Model(&models.HttpSite{})
	if len(host) > 0 {
		db = db.Where("HostName like ?", "%"+host+"%")
	}

	return pageQuery(db, pageParam, "LastUpdate", &entities)
}

// ListEnabled 全量加载启用站点（HTTP 捕获监听启动时的路由数据源）
func (_self *HttpSiteService) ListEnabled() []*models.HttpSite {
	var entities []*models.HttpSite
	DbS.ORM().Model(&models.HttpSite{}).
		Where("Enabled = ?", true).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "SiteId"}}).
		Find(&entities)
	return entities
}

// CountByListenType 按监听类型统计站点数
func (_self *HttpSiteService) CountByListenType(listenType string) int64 {
	var totalRows int64
	DbS.ORM().Model(&models.HttpSite{}).Where("ListenType = ?", listenType).Count(&totalRows)
	return totalRows
}

// ---------- 证书在线选择（sslcert 主目录） ----------

// ListCertFiles 递归列出 sslcert 主目录下的全部文件与子目录，整树一次性返回。
// 列表接口不接受任何路径参数，浏览范围由服务端固定为 sslcert，从源头杜绝目录穿越
func (_self *HttpSiteService) ListCertFiles() []*models.CertFileNode {
	root := resolveDataPath("./" + HttpCertDirName)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		//目录不存在时返回空树，由前端提示
		return []*models.CertFileNode{}
	}
	return walkCertDir(root, root)
}

// walkCertDir 递归构建证书目录树：目录在前文件在后，同级按名称排序
func walkCertDir(root string, dir string) []*models.CertFileNode {
	entries, err := os.ReadDir(dir)
	if err != nil {
		logger.Error("Read cert dir error: ", err)
		return nil
	}

	sort.Slice(entries, func(i, j int) bool {
		//目录优先，其余按名称升序
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return entries[i].Name() < entries[j].Name()
	})

	nodes := make([]*models.CertFileNode, 0, len(entries))
	for _, entry := range entries {
		relPath, err := filepath.Rel(root, filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		node := &models.CertFileNode{
			Name:  entry.Name(),
			Path:  filepath.ToSlash(relPath),
			IsDir: entry.IsDir(),
		}
		if entry.IsDir() {
			node.Children = walkCertDir(root, filepath.Join(dir, entry.Name()))
		}
		nodes = append(nodes, node)
	}
	return nodes
}

// ResolveCertFilePath 将站点证书路径解析为 sslcert 主目录内的绝对路径：
// 仅接受相对路径（统一 / 分隔），拒绝绝对路径与 .. 越界——
// 在线选择写入的路径与运行时证书加载共用此约束，保证证书只能从 sslcert 下加载
func ResolveCertFilePath(relPath string) (string, error) {
	relPath = strings.TrimSpace(relPath)
	if relPath == "" {
		return "", errors.New("cert path is empty")
	}
	if filepath.IsAbs(relPath) || strings.HasPrefix(relPath, "/") || strings.HasPrefix(relPath, "\\") {
		return "", errors.New("cert path must be relative to the sslcert dir")
	}

	cleaned := path.Clean(filepath.ToSlash(relPath))
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", errors.New("cert path must stay inside the sslcert dir")
	}

	return filepath.Join(resolveDataPath("./"+HttpCertDirName), filepath.FromSlash(cleaned)), nil
}

// ValidateSiteForm 校验站点表单：监听类型 + 主机头格式 + 按 SType 校验子配置 + HTTPS 证书对
func (_self *HttpSiteService) ValidateSiteForm(httpSite *models.HttpSite) error {
	//监听类型
	if httpSite.ListenType != HttpSiteListenHTTP && httpSite.ListenType != HttpSiteListenHTTPS {
		return errors.New("listen type must be HTTP or HTTPS")
	}

	//主机头：<default> 兜底 / *.example.com 泛主机头 / 普通域名
	hostName := NormalizeHttpHostName(httpSite.HostName)
	if hostName == "" {
		return errors.New("host name is empty")
	}
	if hostName != HttpSiteDefaultHost {
		domain := strings.TrimPrefix(hostName, "*.")
		if !utilsString.IsDomain(domain) {
			return errors.New("invalid host name format")
		}
	}

	//站点形态子配置
	switch httpSite.SType {
	case HttpSiteTypeStatic:
		if httpSite.Static == nil || strings.TrimSpace(httpSite.Static.WebRoot) == "" {
			return errors.New("static site requires web root")
		}
	case HttpSiteTypeText:
		if httpSite.Text == nil || httpSite.Text.TextContent == "" {
			return errors.New("text site requires text content")
		}
	case HttpSiteTypeRedirect:
		if httpSite.Redirect == nil {
			return errors.New("redirect site requires redirect config")
		}
		targetUrl := httpSite.Redirect.TargetUrl
		if !strings.HasPrefix(targetUrl, "http://") && !strings.HasPrefix(targetUrl, "https://") {
			return errors.New("redirect target url must start with http:// or https://")
		}
		switch httpSite.Redirect.RedirectCode {
		case 0, 302: //0 由运行时兜底为 302
		default:
			return errors.New("redirect code must be 302")
		}
	default:
		return errors.New("site type must be static, text or redirect")
	}

	//HTTPS 证书：必填且成对填写，文件须真实存在（保存时快速失败，避免监听启动后才暴露证书问题）；
	//SNI 未命中时的兜底仍由 sslcert/default.crt|key 提供
	if httpSite.ListenType == HttpSiteListenHTTPS {
		if httpSite.CertFile == "" || httpSite.KeyFile == "" {
			return errors.New("https site requires cert file and key file")
		}
		for _, certPath := range []string{httpSite.CertFile, httpSite.KeyFile} {
			absPath, err := ResolveCertFilePath(certPath)
			if err != nil {
				return err
			}
			if info, statErr := os.Stat(absPath); statErr != nil || info.IsDir() {
				return fmt.Errorf("cert file not found in sslcert dir: %s", certPath)
			}
		}
	}

	return nil
}
