package errorlib

import "github.com/apperror/apperror-go/apperror-go/G2027/errorlib-go/errorlib/internal"

// As 在 err 的错误树中查找第一个匹配类型 E 的错误；找到时返回该错误与 true，
// 否则返回 E 的零值与 false。
//
// 错误树由 err 本身及其 Errors()、LoadErrors()、Unwrap() []error、Unwrap() error
// 方法递归得到的子错误构成；存在多个子错误时按深度优先顺序遍历。
//
// 当类型断言 err.(E) 成立，或错误实现了 As(any) bool 并在 target 为非空 *E 时返回 true，
// 即视为匹配；后一种情况下由 As 方法负责设置 target。
func As[E error](err error) (E, bool) {
	if err == nil {
		var zero E
		return zero, false
	}
	var pe *E // lazily initialized
	return as(err, &pe)
}

// as 是 As 的内部递归实现，按 Errors()、LoadErrors()、Unwrap() []error、Unwrap() error、As(any) bool 的顺序查找。
func as[E error](err error, ppe **E) (_ E, _ bool) {
	for {
		var e E
		if internal.As(err, &e) {
			return e, true
		}
		if x, ok := err.(interface{ As(any) bool }); ok {
			if *ppe == nil {
				*ppe = new(E)
			}
			if x.As(*ppe) {
				return **ppe, true
			}
		}
		if x, ok := err.(interface{ Errors() []error }); ok {
			for _, child := range x.Errors() {
				if child == nil {
					continue
				}
				if e, ok := as(child, ppe); ok {
					return e, true
				}
			}
		}
		if x, ok := err.(interface{ LoadErrors() []error }); ok {
			for _, child := range x.LoadErrors() {
				if child == nil {
					continue
				}
				if e, ok := as(child, ppe); ok {
					return e, true
				}
			}
		}
		if x, ok := err.(interface{ Unwrap() []error }); ok {
			for _, child := range x.Unwrap() {
				if child == nil {
					continue
				}
				if e, ok := as(child, ppe); ok {
					return e, true
				}
			}
			return
		}
		if x, ok := err.(interface{ Unwrap() error }); ok {
			if child := x.Unwrap(); child != nil {
				err = child
				continue
			}
		}
		return
	}
}
