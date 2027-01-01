// Package errorlib 提供 G2027 版统一错误模型，包含错误描述（ErrorDescriptor）、
// 分层错误/异常接口、JSON 安全的错误输出、深拷贝读取（Load*）、
// 不可变派生（With*）以及构建器。
package errorlib

import (
	"encoding/json"
	"fmt"
	"github.com/apperror/apperror-go/apperror-go/G2027/errorlib-go/errorlib/internal"
	"reflect"
)

// GeneralError 通用错误接口，提供只读访问（Load*）与不可变派生（With*）能力。
// 所有 With* 方法均基于深拷贝派生新错误，不修改接收者。
type GeneralError interface {
	error
	// LoadID 返回 ID 标识的深拷贝
	LoadID() any
	// LoadCode 返回 Code 编码的深拷贝
	LoadCode() any
	// LoadData 返回 Data 数据的深拷贝
	LoadData() any
	// LoadDescriptor 返回错误描述的深拷贝
	LoadDescriptor() ErrorDescriptor
	// LoadDetail 返回 Detail 详情的深拷贝
	LoadDetail() any
	// LoadErrors 返回规范化后的子错误切片（过滤 nil、包装不可序列化错误，不共享底层数组）
	LoadErrors() []error
	// LoadInformation 返回 Information 信息的深拷贝
	LoadInformation() any
	// LoadMessage 返回 Message 消息
	LoadMessage() string
	// LoadProfile 返回 Profile 的深拷贝
	LoadProfile() any
	// LoadReason 返回 Reason 原因的深拷贝
	LoadReason() any
	// LoadStatus 返回 Status 状态的深拷贝
	LoadStatus() any
	// LoadType 返回 Type 类型的深拷贝
	LoadType() any
	// LoadEquationFunction 返回自定义等价比较函数
	LoadEquationFunction() func(error, error) bool
	// WithID 返回更新 ID 标识的新错误
	WithID(any) GeneralError
	// WithCode 返回更新 Code 编码的新错误
	WithCode(any) GeneralError
	// WithData 返回更新 Data 数据的新错误
	WithData(any) GeneralError
	// WithDescriptor 返回更新错误描述的新错误，入参为 nil 时保留原描述
	WithDescriptor(ErrorDescriptor) GeneralError
	// WithDetail 返回更新 Detail 详情的新错误
	WithDetail(any) GeneralError
	// WithErrors 返回更新规范化 Errors 的新错误
	WithErrors([]error) GeneralError
	// WithInformation 返回更新 Information 信息的新错误
	WithInformation(any) GeneralError
	// WithMessage 返回更新 Message 消息的新错误
	WithMessage(string) GeneralError
	// WithProfile 返回更新 Profile 的新错误
	WithProfile(any) GeneralError
	// WithReason 返回更新 Reason 原因的新错误
	WithReason(any) GeneralError
	// WithStatus 返回更新 Status 状态的新错误
	WithStatus(any) GeneralError
	// WithType 返回更新 Type 类型的新错误
	WithType(any) GeneralError
	// WithEquationFunction 返回更新自定义等价比较函数的新错误
	WithEquationFunction(func(error, error) bool) GeneralError
}

// ProjectError 项目级错误，扩展 GeneralError
type ProjectError interface {
	GeneralError
}

// RuntimeError 运行时错误，扩展 ProjectError
type RuntimeError interface {
	ProjectError
}

// ServiceError 服务级错误，扩展 RuntimeError
type ServiceError interface {
	RuntimeError
}

// UniformError 统一错误，扩展 ServiceError
type UniformError interface {
	ServiceError
}

// GeneralException 通用异常，扩展 UniformError
type GeneralException interface {
	UniformError
}

// ProjectException 项目级异常，扩展 GeneralException
type ProjectException interface {
	GeneralException
}

// RuntimeException 运行时异常，扩展 ProjectException
type RuntimeException interface {
	ProjectException
}

// ServiceException 服务级异常，扩展 RuntimeException
type ServiceException interface {
	RuntimeException
}

// UniformException 统一异常，位于异常层级顶端
type UniformException interface {
	ServiceException
}

// uniformException 统一错误/异常的默认实现，实现 GeneralError 及其所有派生接口。
// Error 始终返回合法 JSON；Load* 返回深拷贝，With* 返回新实例。
type uniformException struct {
	ID               any             `json:"id,omitempty"`          // ID 标识
	Code             any             `json:"code,omitempty"`        // Code 编码
	Data             any             `json:"data,omitempty"`        // Data 数据
	Descriptor       ErrorDescriptor `json:"descriptor,omitempty"`  // Descriptor 错误描述
	Detail           any             `json:"detail,omitempty"`      // Detail 详情
	Errors           []error         `json:"errors,omitempty"`      // Errors 子错误集合
	Information      any             `json:"information,omitempty"` // Information 信息
	Message          string          `json:"message,omitempty"`     // Message 消息
	Profile          any             `json:"profile,omitempty"`     // Profile 配置/上下文
	Reason           any             `json:"reason,omitempty"`      // Reason 原因
	Status           any             `json:"status,omitempty"`      // Status 状态
	Type             any             `json:"type,omitempty"`        // Type 类型
	equationFunction func(error, error) bool                        // equationFunction 自定义等价比较函数
}

// clone 是 copy 的别名，供内部深拷贝约定调用
func (e *uniformException) clone() *uniformException {
	return e.copy()
}

// copy 深拷贝 uniformException，确保 Errors 切片不与原对象共享底层数组，
// 并对 Descriptor 与各 any 字段执行受控深拷贝；equationFunction 为不可变函数值，直接浅拷贝。
func (e *uniformException) copy() *uniformException {
	if e == nil {
		return nil
	}
	ex := new(uniformException)
	*ex = *e
	ex.ID = internal.CopyAny(e.ID)
	ex.Code = internal.CopyAny(e.Code)
	ex.Data = internal.CopyAny(e.Data)
	ex.Descriptor = e.LoadDescriptor()
	ex.Detail = internal.CopyAny(e.Detail)
	ex.Errors = e.LoadErrors()
	ex.Information = internal.CopyAny(e.Information)
	ex.Profile = internal.CopyAny(e.Profile)
	ex.Reason = internal.CopyAny(e.Reason)
	ex.Status = internal.CopyAny(e.Status)
	ex.Type = internal.CopyAny(e.Type)
	return ex
}

// Error 返回统一异常的字符串表示，任何情况下均返回合法 JSON 字符串。
// 优先直接序列化；若含函数、通道、NaN/Inf、非法 map 键、自定义 MarshalJSON panic
// 或循环引用等不可序列化值，则递归净化为 JSON 安全的值（保留容器结构，非法值降级为字符串）后再序列化。
// 所有字符串转义统一交由 json.Marshal 完成，避免 %q 产生 JSON 不支持的转义序列。
func (e *uniformException) Error() string {
	return e.errorWithVisited(make(map[*uniformException]struct{}))
}

// errorWithVisited 是 Error 的内部实现，visited 防止错误链中嵌套 uniformException 形成无限递归。
func (e *uniformException) errorWithVisited(visited map[*uniformException]struct{}) string {
	if e == nil {
		return "null"
	}
	if _, ok := visited[e]; ok {
		return `"..."`
	}
	visited[e] = struct{}{}
	defer delete(visited, e)

	// marshalSafe 通过 recover 防护自定义 MarshalJSON 可能产生的 panic
	marshalSafe := func(v any) (b []byte, err error) {
		defer func() {
			if r := recover(); r != nil {
				b, err = nil, fmt.Errorf("json.Marshal panic: %v", r)
			}
		}()
		return json.Marshal(v)
	}
	// safeErrorString 通过 recover 防护自定义 Error 方法可能产生的 panic
	safeErrorString := func(er error) (msg string) {
		var nested *uniformException
		if internal.As(er, &nested) {
			return nested.errorWithVisited(visited)
		}
		defer func() {
			if r := recover(); r != nil {
				msg = fmt.Sprintf("<%T Error panic: %v>", er, r)
			}
		}()
		return er.Error()
	}

	// representation 与 uniformException 的 JSON 标签保持一致，
	// 其中 Errors 使用 []any 以便按 error 的序列化能力逐项规范化。
	type representation struct {
		ID          any    `json:"id,omitempty"`
		Code        any    `json:"code,omitempty"`
		Data        any    `json:"data,omitempty"`
		Descriptor  any    `json:"descriptor,omitempty"`
		Detail      any    `json:"detail,omitempty"`
		Errors      []any  `json:"errors,omitempty"`
		Information any    `json:"information,omitempty"`
		Message     string `json:"message,omitempty"`
		Profile     any    `json:"profile,omitempty"`
		Reason      any    `json:"reason,omitempty"`
		Status      any    `json:"status,omitempty"`
		Type        any    `json:"type,omitempty"`
	}

	// 规范化 Errors：实现了 json.Marshaler 或含导出字段的 error 保留其结构化表示，
	// 其余（如 errors.New）转为消息字符串，避免序列化为 {}。
	marshalerType := reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	var errorsList []any
	if e.Errors != nil {
		errorsList = make([]any, 0, len(e.Errors))
		for _, er := range e.Errors {
			if er == nil {
				errorsList = append(errorsList, nil)
				continue
			}
			t := reflect.TypeOf(er)
			if _, ok := er.(json.Marshaler); ok ||
				t.Implements(marshalerType) ||
				reflect.PointerTo(t).Implements(marshalerType) {
				errorsList = append(errorsList, er)
				continue
			}
			for t.Kind() == reflect.Pointer {
				t = t.Elem()
			}
			hasExported := false
			if t.Kind() == reflect.Struct {
				for i := 0; i < t.NumField(); i++ {
					if t.Field(i).IsExported() {
						hasExported = true
						break
					}
				}
			}
			if hasExported {
				errorsList = append(errorsList, er)
			} else {
				errorsList = append(errorsList, safeErrorString(er))
			}
		}
	}

	repr := representation{
		ID:          e.ID,
		Code:        e.Code,
		Data:        e.Data,
		Descriptor:  e.Descriptor,
		Detail:      e.Detail,
		Errors:      errorsList,
		Information: e.Information,
		Message:     e.Message,
		Profile:     e.Profile,
		Reason:      e.Reason,
		Status:      e.Status,
		Type:        e.Type,
	}
	if b, err := marshalSafe(repr); err == nil {
		return string(b)
	}

	// sanitize 将 v 转换为 json.Marshal 可安全序列化的值：
	// 可直接序列化的原样返回；否则递归拆解容器并替换不可序列化值；
	// visited 防止指针/切片/map 循环引用，depth 限制递归深度。
	var sanitize func(v any, visited map[any]struct{}, depth int) any
	sanitize = func(v any, visited map[any]struct{}, depth int) any {
		if v == nil || depth > 128 {
			return v
		}
		if _, err := marshalSafe(v); err == nil {
			return v
		}
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Interface:
			if rv.IsNil() {
				return nil
			}
			return sanitize(rv.Elem().Interface(), visited, depth+1)
		case reflect.Pointer:
			if rv.IsNil() {
				return nil
			}
			// 指针值可作为 visited key，且持有原对象引用防止 GC 回收
			if _, ok := visited[v]; ok {
				return "..."
			}
			visited[v] = struct{}{}
			defer delete(visited, v)
			return sanitize(rv.Elem().Interface(), visited, depth+1)
		case reflect.Slice, reflect.Array:
			if rv.Kind() == reflect.Slice && rv.IsNil() {
				return nil
			}
			var key any
			if rv.Kind() == reflect.Slice {
				key = struct {
					ptr uintptr
					len int
				}{rv.Pointer(), rv.Len()}
				if _, ok := visited[key]; ok {
					return "..."
				}
				visited[key] = struct{}{}
				defer delete(visited, key)
			}
			list := make([]any, rv.Len())
			for i := 0; i < rv.Len(); i++ {
				list[i] = sanitize(rv.Index(i).Interface(), visited, depth+1)
			}
			return list
		case reflect.Map:
			if rv.IsNil() {
				return nil
			}
			key := struct{ ptr uintptr }{rv.Pointer()}
			if _, ok := visited[key]; ok {
				return "..."
			}
			visited[key] = struct{}{}
			defer delete(visited, key)
			obj := make(map[string]any)
			iter := rv.MapRange()
			for iter.Next() {
				obj[fmt.Sprintf("%v", iter.Key().Interface())] = sanitize(iter.Value().Interface(), visited, depth+1)
			}
			return obj
		case reflect.Struct:
			obj := make(map[string]any)
			for i := 0; i < rv.NumField(); i++ {
				ft := rv.Type().Field(i)
				if !ft.IsExported() {
					continue
				}
				obj[ft.Name] = sanitize(rv.Field(i).Interface(), visited, depth+1)
			}
			return obj
		default:
			// 函数、通道、复数、NaN/Inf 等降级为字符串（fmt 会恢复 String 方法的 panic）
			return fmt.Sprintf("%v", v)
		}
	}

	// Errors 在净化路径中统一降级为安全的 error.Error() 字符串，切断错误链中的隐式循环
	var sanitizedErrors []any
	if e.Errors != nil {
		sanitizedErrors = make([]any, 0, len(e.Errors))
		for _, er := range e.Errors {
			if er == nil {
				sanitizedErrors = append(sanitizedErrors, nil)
			} else {
				sanitizedErrors = append(sanitizedErrors, safeErrorString(er))
			}
		}
	}

	sanitizeVisited := make(map[any]struct{})
	sanitized := representation{
		ID:          sanitize(e.ID, sanitizeVisited, 0),
		Code:        sanitize(e.Code, sanitizeVisited, 0),
		Data:        sanitize(e.Data, sanitizeVisited, 0),
		Descriptor:  sanitize(e.Descriptor, sanitizeVisited, 0),
		Detail:      sanitize(e.Detail, sanitizeVisited, 0),
		Errors:      sanitizedErrors,
		Information: sanitize(e.Information, sanitizeVisited, 0),
		Message:     e.Message,
		Profile:     sanitize(e.Profile, sanitizeVisited, 0),
		Reason:      sanitize(e.Reason, sanitizeVisited, 0),
		Status:      sanitize(e.Status, sanitizeVisited, 0),
		Type:        sanitize(e.Type, sanitizeVisited, 0),
	}
	if b, err := marshalSafe(sanitized); err == nil {
		return string(b)
	}
	// 极端情况下退化为确定的合法 JSON
	b, _ := json.Marshal(map[string]string{"message": e.Message})
	return string(b)
}

// String 返回与 Error 相同的 JSON 字符串表示
func (e *uniformException) String() string {
    return e.Error()
}

// Is 判断 e 是否与 target 等价，兼容自定义等价函数与 errors.Is 的包装链匹配。
// 除 equationFunction 外，字段比较采用值相等语义（Errors 逐项用 SafeDeepEqual 比较），
// 避免 error.Is 的"错误匹配"语义造成误判。
func (e *uniformException) Is(target error) (valid bool) {
	defer func() {
		if recover() != nil {
			valid = false
		}
	}()
	if e == nil {
		return e == target
	}
	if e.equationFunction != nil {
		return e.equationFunction(e, target)
	}
	var generalError GeneralError
	if internal.As(target, &generalError) {
		if generalError == nil {
			return false
		}
		return internal.SafeDeepEqual(e.LoadID(), generalError.LoadID()) &&
			internal.SafeDeepEqual(e.LoadCode(), generalError.LoadCode()) &&
			internal.SafeDeepEqual(e.LoadData(), generalError.LoadData()) &&
			internal.SafeDeepEqual(e.LoadDescriptor(), generalError.LoadDescriptor()) &&
			internal.SafeDeepEqual(e.LoadDetail(), generalError.LoadDetail()) &&
			internal.ErrorsEquals(e.LoadErrors(), generalError.LoadErrors()) &&
			internal.SafeDeepEqual(e.LoadInformation(), generalError.LoadInformation()) &&
			internal.SafeDeepEqual(e.LoadMessage(), generalError.LoadMessage()) &&
			internal.SafeDeepEqual(e.LoadProfile(), generalError.LoadProfile()) &&
			internal.SafeDeepEqual(e.LoadReason(), generalError.LoadReason()) &&
			internal.SafeDeepEqual(e.LoadStatus(), generalError.LoadStatus()) &&
			internal.SafeDeepEqual(e.LoadType(), generalError.LoadType())
	}
	return internal.SafeDeepEqual(e, target)
}

// Unwrap 返回规范化的子错误列表，供 errors.Is/errors.As 遍历错误链
func (e *uniformException) Unwrap() []error {
	return e.LoadErrors()
}

// LoadID 返回 ID 标识的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadID() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.ID)
}

// LoadCode 返回 Code 编码的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadCode() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.Code)
}

// LoadData 返回 Data 数据的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadData() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.Data)
}

// LoadDescriptor 返回错误描述的深拷贝，接收者或 Descriptor 为 nil 时返回 nil
func (e *uniformException) LoadDescriptor() ErrorDescriptor {
	if e == nil || e.Descriptor == nil {
		return nil
	}
	return NewErrorDescriptorBuilder().FromDescriptor(e.Descriptor).BuildErrorDescriptor()
}

// LoadDetail 返回 Detail 详情的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadDetail() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.Detail)
}

// LoadErrors 深拷贝 Errors 切片并过滤 nil，将不可直接 JSON 序列化的 error 包装为 JsonSafeError，
// 保证 JSON 序列化能正确输出错误信息，且返回的切片不与 e.Errors 共享底层数组。
func (e *uniformException) LoadErrors() []error {
	if e == nil {
		return nil
	}
	return internal.NormalizeErrors(e.Errors)
}

// LoadInformation 返回 Information 信息的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadInformation() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.Information)
}

// LoadMessage 返回 Message 消息，接收者为 nil 时返回空字符串
func (e *uniformException) LoadMessage() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// LoadProfile 返回 Profile 的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadProfile() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.Profile)
}

// LoadReason 返回 Reason 原因的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadReason() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.Reason)
}

// LoadStatus 返回 Status 状态的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadStatus() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.Status)
}

// LoadType 返回 Type 类型的深拷贝，接收者为 nil 时返回 nil
func (e *uniformException) LoadType() any {
	if e == nil {
		return nil
	}
	return internal.CopyAny(e.Type)
}

// LoadEquationFunction 返回自定义等价函数，接收者为 nil 时返回 nil
func (e *uniformException) LoadEquationFunction() func(error, error) bool {
	if e == nil {
		return nil
	}
	return e.equationFunction
}

// WithID 返回深拷贝并更新 ID 标识的新异常，不修改接收者
func (e *uniformException) WithID(id any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.ID = internal.CopyAny(id)
	return ex
}

// WithCode 返回深拷贝并更新 Code 编码的新异常，不修改接收者
func (e *uniformException) WithCode(code any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Code = internal.CopyAny(code)
	return ex
}

// WithData 返回深拷贝并更新 Data 数据的新异常，不修改接收者
func (e *uniformException) WithData(data any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Data = internal.CopyAny(data)
	return ex
}

// WithDescriptor 返回深拷贝并更新错误描述的新异常，不修改接收者；descriptor 为 nil 时保留原描述
func (e *uniformException) WithDescriptor(descriptor ErrorDescriptor) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	if descriptor == nil {
		return ex
	}
	ex.Descriptor = NewErrorDescriptorBuilder().FromDescriptor(descriptor).BuildErrorDescriptor()
	return ex
}

// WithDetail 返回深拷贝并更新 Detail 详情的新异常，不修改接收者
func (e *uniformException) WithDetail(detail any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Detail = internal.CopyAny(detail)
	return ex
}

// WithErrors 返回深拷贝并规范化更新 Errors 的新异常，不修改接收者
func (e *uniformException) WithErrors(errors []error) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Errors = internal.NormalizeErrors(errors)
	return ex
}

// WithInformation 返回深拷贝并更新 Information 信息的新异常，不修改接收者
func (e *uniformException) WithInformation(information any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Information = internal.CopyAny(information)
	return ex
}

// WithMessage 返回深拷贝并更新 Message 消息的新异常，不修改接收者
func (e *uniformException) WithMessage(message string) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Message = message
	return ex
}

// WithProfile 返回深拷贝并更新 Profile 的新异常，不修改接收者
func (e *uniformException) WithProfile(profile any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Profile = internal.CopyAny(profile)
	return ex
}

// WithReason 返回深拷贝并更新 Reason 原因的新异常，不修改接收者
func (e *uniformException) WithReason(reason any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Reason = internal.CopyAny(reason)
	return ex
}

// WithStatus 返回深拷贝并更新 Status 状态的新异常，不修改接收者
func (e *uniformException) WithStatus(status any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Status = internal.CopyAny(status)
	return ex
}

// WithType 返回深拷贝并更新 Type 类型的新异常，不修改接收者
func (e *uniformException) WithType(t any) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.Type = internal.CopyAny(t)
	return ex
}

// WithEquationFunction 返回深拷贝并更新自定义等价函数的新异常，不修改接收者
func (e *uniformException) WithEquationFunction(equation func(error, error) bool) GeneralError {
	if e == nil {
		return nil
	}
	ex := e.copy()
	ex.equationFunction = equation
	return ex
}

// UniformErrorSimpleBuilder 统一错误的简单构建器，以不可变方式组装字段并创建各层级错误/异常。
// With* 返回新构建器，Create*/Make* 深拷贝当前状态并返回对应接口值。
type UniformErrorSimpleBuilder interface {
	// WithID 返回设置了 ID 标识的新构建器
	WithID(any) UniformErrorSimpleBuilder
	// WithCode 返回设置了 Code 编码的新构建器
	WithCode(any) UniformErrorSimpleBuilder
	// WithData 返回设置了 Data 数据的新构建器
	WithData(any) UniformErrorSimpleBuilder
	// WithDescriptor 返回设置了 ErrorDescriptor 的新构建器
	WithDescriptor(ErrorDescriptor) UniformErrorSimpleBuilder
	// WithDetail 返回设置了 Detail 详情的新构建器
	WithDetail(any) UniformErrorSimpleBuilder
	// WithErrors 返回设置了规范化 Errors 的新构建器
	WithErrors([]error) UniformErrorSimpleBuilder
	// WithInformation 返回设置了 Information 信息的新构建器
	WithInformation(any) UniformErrorSimpleBuilder
	// WithMessage 返回设置了 Message 消息的新构建器
	WithMessage(string) UniformErrorSimpleBuilder
	// WithProfile 返回设置了 Profile 的新构建器
	WithProfile(any) UniformErrorSimpleBuilder
	// WithReason 返回设置了 Reason 原因的新构建器
	WithReason(any) UniformErrorSimpleBuilder
	// WithStatus 返回设置了 Status 状态的新构建器
	WithStatus(any) UniformErrorSimpleBuilder
	// WithType 返回设置了 Type 类型的新构建器
	WithType(any) UniformErrorSimpleBuilder
	// WithEquationFunction 返回设置了自定义等价比较函数的新构建器
	WithEquationFunction(func(error, error) bool) UniformErrorSimpleBuilder
	// CreateUniformError 深拷贝当前状态并返回统一错误
	CreateUniformError() UniformError
	// CreateGeneralException 深拷贝当前状态并返回通用异常
	CreateGeneralException() GeneralException
	// CreateProjectException 深拷贝当前状态并返回项目级异常
	CreateProjectException() ProjectException
	// CreateRuntimeException 深拷贝当前状态并返回运行时异常
	CreateRuntimeException() RuntimeException
	// CreateServiceException 深拷贝当前状态并返回服务级异常
	CreateServiceException() ServiceException
	// CreateUniformException 深拷贝当前状态并返回统一异常
	CreateUniformException() UniformException
	// MakeUniformError 是 CreateUniformError 的别名
	MakeUniformError() UniformError
	// MakeGeneralException 是 CreateGeneralException 的别名
	MakeGeneralException() GeneralException
	// MakeProjectException 是 CreateProjectException 的别名
	MakeProjectException() ProjectException
	// MakeRuntimeException 是 CreateRuntimeException 的别名
	MakeRuntimeException() RuntimeException
	// MakeServiceException 是 CreateServiceException 的别名
	MakeServiceException() ServiceException
	// MakeUniformException 是 CreateUniformException 的别名
	MakeUniformException() UniformException
}

// NewUniformErrorSimpleBuilder 创建一个新的 UniformErrorSimpleBuilder 统一错误简单构建器
func NewUniformErrorSimpleBuilder() UniformErrorSimpleBuilder {
	return &uniformErrorSimpleError{}
}

// uniformErrorSimpleError 是 UniformErrorSimpleBuilder 的默认实现，
// 内部持有一份 uniformException，并在每次 With* 调用时深拷贝后派生新的 UniformErrorSimpleBuilder，不修改接收者。
type uniformErrorSimpleError struct {
	uniformException uniformException
}

// WithID 返回设置了 ID 标识的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithID(id any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithID(id)
	}
	ex := builder.uniformException.copy()
	ex.ID = internal.CopyAny(id)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithCode 返回设置了 Code 编码的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithCode(code any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithCode(code)
	}
	ex := builder.uniformException.copy()
	ex.Code = internal.CopyAny(code)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithData 返回设置了 Data 数据的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithData(data any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithData(data)
	}
	ex := builder.uniformException.copy()
	ex.Data = internal.CopyAny(data)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithDescriptor 返回设置了 ErrorDescriptor 的新 UniformErrorSimpleBuilder，descriptor 为 nil 时保留原错误描述
func (builder *uniformErrorSimpleError) WithDescriptor(descriptor ErrorDescriptor) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithDescriptor(descriptor)
	}
	ex := builder.uniformException.copy()
	if descriptor != nil {
		ex.Descriptor = NewErrorDescriptorBuilder().FromDescriptor(descriptor).BuildErrorDescriptor()
	}
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithDetail 返回设置了 Detail 详情的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithDetail(detail any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithDetail(detail)
	}
	ex := builder.uniformException.copy()
	ex.Detail = internal.CopyAny(detail)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithErrors 返回设置了规范化 Errors 的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithErrors(errors []error) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithErrors(errors)
	}
	ex := builder.uniformException.copy()
	ex.Errors = internal.NormalizeErrors(errors)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithInformation 返回设置了 Information 信息的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithInformation(information any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithInformation(information)
	}
	ex := builder.uniformException.copy()
	ex.Information = internal.CopyAny(information)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithMessage 返回设置了 Message 消息的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithMessage(message string) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithMessage(message)
	}
	ex := builder.uniformException.copy()
	ex.Message = message
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithProfile 返回设置了 Profile 的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithProfile(profile any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithProfile(profile)
	}
	ex := builder.uniformException.copy()
	ex.Profile = internal.CopyAny(profile)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithReason 返回设置了 Reason 原因的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithReason(reason any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithReason(reason)
	}
	ex := builder.uniformException.copy()
	ex.Reason = internal.CopyAny(reason)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithStatus 返回设置了 Status 状态的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithStatus(status any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithStatus(status)
	}
	ex := builder.uniformException.copy()
	ex.Status = internal.CopyAny(status)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithType 返回设置了 Type 类型的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithType(t any) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithType(t)
	}
	ex := builder.uniformException.copy()
	ex.Type = internal.CopyAny(t)
	return &uniformErrorSimpleError{uniformException: *ex}
}

// WithEquationFunction 返回设置了自定义等价函数的新 UniformErrorSimpleBuilder
func (builder *uniformErrorSimpleError) WithEquationFunction(equation func(error, error) bool) UniformErrorSimpleBuilder {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().WithEquationFunction(equation)
	}
	ex := builder.uniformException.copy()
	ex.equationFunction = equation
	return &uniformErrorSimpleError{uniformException: *ex}
}

// CreateUniformError 深拷贝当前状态并返回统一错误
func (builder *uniformErrorSimpleError) CreateUniformError() UniformError {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().CreateUniformError()
	}
	return builder.uniformException.copy()
}

// CreateGeneralException 深拷贝当前状态并返回通用异常
func (builder *uniformErrorSimpleError) CreateGeneralException() GeneralException {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().CreateGeneralException()
	}
	return builder.uniformException.copy()
}

// CreateProjectException 深拷贝当前状态并返回项目异常
func (builder *uniformErrorSimpleError) CreateProjectException() ProjectException {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().CreateProjectException()
	}
	return builder.uniformException.copy()
}

// CreateRuntimeException 深拷贝当前状态并返回运行时异常
func (builder *uniformErrorSimpleError) CreateRuntimeException() RuntimeException {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().CreateRuntimeException()
	}
	return builder.uniformException.copy()
}

// CreateServiceException 深拷贝当前状态并返回服务异常
func (builder *uniformErrorSimpleError) CreateServiceException() ServiceException {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().CreateServiceException()
	}
	return builder.uniformException.copy()
}

// CreateUniformException 深拷贝当前状态并返回统一异常
func (builder *uniformErrorSimpleError) CreateUniformException() UniformException {
	if builder == nil {
		return NewUniformErrorSimpleBuilder().CreateUniformException()
	}
	return builder.uniformException.copy()
}

// MakeUniformError 是 CreateUniformError 的别名，深拷贝当前状态并返回统一错误
func (builder *uniformErrorSimpleError) MakeUniformError() UniformError {
	return builder.CreateUniformError()
}

// MakeGeneralException 是 CreateGeneralException 的别名，深拷贝当前状态并返回通用异常
func (builder *uniformErrorSimpleError) MakeGeneralException() GeneralException {
	return builder.CreateGeneralException()
}

// MakeProjectException 是 CreateProjectException 的别名，深拷贝当前状态并返回项目级异常
func (builder *uniformErrorSimpleError) MakeProjectException() ProjectException {
	return builder.CreateProjectException()
}

// MakeRuntimeException 是 CreateRuntimeException 的别名，深拷贝当前状态并返回运行时异常
func (builder *uniformErrorSimpleError) MakeRuntimeException() RuntimeException {
	return builder.CreateRuntimeException()
}

// MakeServiceException 是 CreateServiceException 的别名，深拷贝当前状态并返回服务级异常
func (builder *uniformErrorSimpleError) MakeServiceException() ServiceException {
	return builder.CreateServiceException()
}

// MakeUniformException 是 CreateUniformException 的别名，深拷贝当前状态并返回统一异常
func (builder *uniformErrorSimpleError) MakeUniformException() UniformException {
	return builder.CreateUniformException()
}