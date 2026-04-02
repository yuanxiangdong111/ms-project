// Package common 包定义了一个通用的结果结构体 Result，
// 用于在项目中统一返回结果。
// Result 包含一个业务码（BusinessCode）、一个消息（Message）和一个可选的数据字段（Data）。
// 通过 Success 方法可以设置成功的结果，而通过 Fail 方法可以设置失败的结果。这样可以在整个项目中保持一致的返回格式，方便前端处理和调试。
package common

type BusinessCode int

// Result 定义一个通用的结果结构体，包含业务码、消息和数据
type Result struct {
	Code    BusinessCode `json:"code"`
	Message string       `json:"message"`
	Data    any          `json:"data,omitempty"`
}

// Success 设置成功的业务码、消息和数据
func (r *Result) Success(data any) *Result {
	r.Code = 0
	r.Message = "success"
	r.Data = data
	return r
}

// Fail 设置失败的业务码和消息
func (r *Result) Fail(code BusinessCode, message string) *Result {
	r.Code = code
	r.Message = message
	return r
}
