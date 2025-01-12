package models

import "HiDnsServer/utils"

type PageParam struct {
	PIndex int
	PSize  int
	// 要排序的字段名
	Sort string
	// ASC 或 DESC
	Direction string
}

func (this *PageParam) PageSize() int {

	return int(this.PSize)

}

// 分页, 排序处理
func (this *PageParam) SkipRows() int {
	this.PIndex = utils.Sys.If(this.PIndex < 1, 1, this.PIndex).(int)
	this.PSize = utils.Sys.If(this.PSize < 1, 5, this.PSize).(int)

	skipRows := (this.PIndex - 1) * this.PSize
	return skipRows
}

func (this *PageParam) SortField() string {

	return this.Sort
}

type PageData struct {
	PIndex    int
	PSize     int
	TotalRows int64
	Pages     int64
	Data      interface{}
}
