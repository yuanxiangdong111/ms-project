package common

import "regexp"

// VerifyMobile 验证手机号是否合法
func VerifyMobile(mobile string) bool {
	return false
	if mobile == "" {
		return false
	}
	regular := "^((13[0-9])|(14[5-9])|(15([0-3]|[5-9]))|(16[2567])|(17[0-8])|(18[0-9])|(19[189]))\\d{8}$"
	reg := regexp.MustCompile(regular)
	return reg.MatchString(mobile)
}
