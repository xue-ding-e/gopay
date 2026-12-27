package utils

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// 随机生成指定位数的大写字母和数字的组合
func GetRandomString(l int) string {
	result, _ := GenerateRandomString(l)
	return result
}

// 根据JSON字符串返回以键值存在的数组
func getMapFromJson(jsonstr string) map[string]interface{} {
	var jsonBody = []byte(jsonstr)
	var dat map[string]interface{}
	if err := json.Unmarshal(jsonBody, &dat); err == nil {
		return dat
	} else {
		return nil
	}
}

// 根据JSON字符串进行排序后返回顺序拼接字符串
func GetMapSortJson(jsonstr string) (string, error) {
	data := getMapFromJson(jsonstr)
	if data == nil {
		return "", fmt.Errorf("invalid json string")
	}

	// 获取所有键并排序
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	// 使用strings.Builder提高字符串拼接性能
	var builder strings.Builder

	for _, key := range keys {
		value := data[key]
		if err := appendValue(&builder, value); err != nil {
			return "", err
		}
	}

	return builder.String(), nil
}

func appendValue(builder *strings.Builder, value interface{}) error {
	switch v := value.(type) {
	case nil:
		// nil值不添加任何内容
	case int:
		builder.WriteString(strconv.Itoa(v))
		builder.WriteString("#")
	case float64:
		builder.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
		builder.WriteString("#")
	case string:
		if v != "" {
			builder.WriteString(v)
			builder.WriteString("#")
		}
	case bool:
		builder.WriteString(strconv.FormatBool(v))
		builder.WriteString("#")
	case []interface{}:
		for _, item := range v {
			if mapItem, ok := item.(map[string]interface{}); ok {
				// 递归处理嵌套对象
				data, err := json.Marshal(mapItem)
				if err != nil {
					return err
				}
				result, err := GetMapSortJson(string(data))
				if err != nil {
					return err
				}
				builder.WriteString(result)
			} else {
				// 非对象类型直接转换为字符串
				if str, ok := item.(string); ok && str != "" {
					builder.WriteString(str)
					builder.WriteString("#")
				}
			}
		}
	case map[string]interface{}:
		// 递归处理嵌套对象
		data, err := json.Marshal(v)
		if err != nil {
			return err
		}
		result, err := GetMapSortJson(string(data))
		if err != nil {
			return err
		}
		builder.WriteString(result)
	default:
		// 其他类型尝试转换为字符串
		if str := fmt.Sprintf("%v", v); str != "" {
			builder.WriteString(str)
			builder.WriteString("#")
		}
	}
	return nil
}

// 删除JSON中指定字段后重新排序
func GetDelJson(jsonstr string, delname string) (string, error) {
	map2 := getMapFromJson(jsonstr)
	var erro error
	delete(map2, delname)
	b, berror := json.Marshal(map2)
	if berror != nil {
		erro = berror
	}
	sortdata, oerr := GetMapSortJson(string(b))
	if oerr != nil {
		erro = oerr
	}
	return sortdata, erro
}

// 读取测试数据的文件内容
func IsNull(arr []string) string {
	if len(arr) != 0 {
		return arr[0]
	} else {
		return "error"
	}
}
