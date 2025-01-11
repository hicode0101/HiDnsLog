package utils

type UtilCollection struct {
}

func (_self *UtilCollection) IntArrayFind(slice []int, value int) int {
	for p, v := range slice {
		if v == value {
			return p
		}
	}
	return -1
}

func (_self *UtilCollection) IntArrayContain(slice []int, value int) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

func (_self *UtilCollection) Int64ArrayFind(slice []int64, value int64) int {
	for p, v := range slice {
		if v == value {
			return p
		}
	}
	return -1
}

func (_self *UtilCollection) Int64ArrayContain(slice []int64, value int64) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

func (_self *UtilCollection) StrArrayContain(slice []string, value string) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}
