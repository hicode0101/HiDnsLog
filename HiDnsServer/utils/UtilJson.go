package utils

import "encoding/json"

type UtilJson struct {
}

func (_self *UtilJson) ToJson(obj interface{}) ([]byte, error) {
	return json.Marshal(obj)
}

func (_self *UtilJson) ToPrettyJson(obj interface{}) ([]byte, error) {
	return json.MarshalIndent(obj, "", "	")
}

func (_self *UtilJson) ToPrettyJsonString(obj interface{}) string {
	jsonBytes, err := json.MarshalIndent(obj, "", "	")
	if err != nil {
		return ""
	}
	return string(jsonBytes)
}

func (_self *UtilJson) FromJson(data []byte, t interface{}) error {
	return json.Unmarshal(data, t)
}
