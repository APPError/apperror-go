// Package internal 提供 apperror 包内部使用的工具实现，不暴露为公开 API。
package internal

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// As 在 err 的错误树中查找第一个匹配 target 的错误；找到时设置 target 并返回 true，否则返回 false。
//
// 错误树由 err 本身及其 Errors()、LoadErrors()、Unwrap() []error、Unwrap() error
// 方法递归得到的子错误构成；存在多个子错误时按深度优先顺序遍历。
//
// 当 err 的具体类型可赋值给 target 指向的类型，或 err 实现了 As(any) bool 且
// As(target) 返回 true 时视为匹配；后一种情况下由 As 方法负责设置 target。
func As(err error, target any) bool {
	if err == nil || target == nil {
		return false
	}
	val := reflect.ValueOf(target)
	typ := val.Type()
	if typ.Kind() != reflect.Pointer || val.IsNil() {
		return false
	}
	targetType := typ.Elem()
	if targetType.Kind() != reflect.Interface &&
		!targetType.Implements(reflect.TypeOf((*error)(nil)).Elem()) {
		return false
	}
	return as(err, target, val, targetType, make(map[any]bool))
}

// as 是 As 的内部递归实现，按 As(any) bool、Errors()、LoadErrors()、Unwrap() []error、Unwrap() error
// 的顺序查找子错误，并通过 visited 防止循环引用导致的无限递归。
func as(err error, target any, targetVal reflect.Value, targetType reflect.Type, visited map[any]bool) bool {
	if reflect.TypeOf(err).AssignableTo(targetType) {
		targetVal.Elem().Set(reflect.ValueOf(err))
		return true
	}
	// 循环检测：对引用类型（指针/map/slice）使用底层指针地址跟踪，
	// 对可比较值类型使用值自身跟踪；非可比较值类型无法形成循环，跳过。
	{
		rv := reflect.ValueOf(err)
		var key any
		if k := rv.Kind(); k == reflect.Pointer || k == reflect.Map || k == reflect.Slice {
			if !rv.IsNil() {
				key = rv.Pointer()
			}
		}
		if key == nil && rv.Type().Comparable() {
			key = err
		}
		if key != nil {
			if visited[key] {
				return false
			}
			visited[key] = true
		}
	}
	if x, ok := err.(interface{ As(any) bool }); ok && x.As(target) {
		return true
	}
	if x, ok := err.(interface{ Errors() []error }); ok {
		for _, child := range x.Errors() {
			if child != nil && as(child, target, targetVal, targetType, visited) {
				return true
			}
		}
	}
	if x, ok := err.(interface{ LoadErrors() []error }); ok {
		for _, child := range x.LoadErrors() {
			if child != nil && as(child, target, targetVal, targetType, visited) {
				return true
			}
		}
	}
	if x, ok := err.(interface{ Unwrap() []error }); ok {
		for _, child := range x.Unwrap() {
			if child != nil && as(child, target, targetVal, targetType, visited) {
				return true
			}
		}
	}
	if x, ok := err.(interface{ Unwrap() error }); ok {
		child := x.Unwrap()
		if child != nil {
			return as(child, target, targetVal, targetType, visited)
		}
	}
	return false
}

// CopyAny 尝试对 any 类型执行受控深拷贝。
// 依次检查 Clone() any、Copy() any、clone() any、copy() any 接口；
// 对于 slice、array、map、pointer 及 struct 的导出字段，递归深拷贝其可变引用类型。
// 对于指针类型使用 visited map 防止循环引用；对于基本类型直接返回原值。
//
// 注意：未导出的引用类型字段无法通过反射安全读写，仅保留浅拷贝结果。
// 若类型包含需要深拷贝的未导出字段，应实现 Clone() any 或 Copy() any 接口。
func CopyAny(v any) any {
	return copyAnyInternal(v, make(map[any]any))
}

// copyAnyInternal 是 CopyAny 的内部递归实现，通过 visited 映射防止指针循环引用。
func copyAnyInternal(v any, visited map[any]any) any {
	if v == nil {
		return nil
	}
	// typed-nil 指针直接返回 nil：既避免调用可能无法处理 nil 接收者的 clone/copy，
	// 也让调用方保留原 typed-nil 的类型信息。
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return nil
	}
	if cloner, ok := v.(interface{ Clone() any }); ok {
		return cloner.Clone()
	}
	if copier, ok := v.(interface{ Copy() any }); ok {
		return copier.Copy()
	}
	if cloner, ok := v.(interface{ clone() any }); ok {
		return cloner.clone()
	}
	if copier, ok := v.(interface{ copy() any }); ok {
		return copier.copy()
	}

	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice:
		if rv.IsNil() {
			return v
		}
		dst := reflect.MakeSlice(rv.Type(), rv.Len(), rv.Len())
		elemType := rv.Type().Elem()
		for i := 0; i < rv.Len(); i++ {
			if elem := copyAnyInternal(rv.Index(i).Interface(), visited); elem != nil {
				dst.Index(i).Set(reflect.ValueOf(elem))
			} else {
				dst.Index(i).Set(reflect.Zero(elemType))
			}
		}
		return dst.Interface()
	case reflect.Array:
		dst := reflect.New(rv.Type()).Elem()
		elemType := rv.Type().Elem()
		for i := 0; i < rv.Len(); i++ {
			if elem := copyAnyInternal(rv.Index(i).Interface(), visited); elem != nil {
				dst.Index(i).Set(reflect.ValueOf(elem))
			} else {
				dst.Index(i).Set(reflect.Zero(elemType))
			}
		}
		return dst.Interface()
	case reflect.Map:
		if rv.IsNil() {
			return v
		}
		keyType := rv.Type().Key()
		valType := rv.Type().Elem()
		dst := reflect.MakeMap(rv.Type())
		iter := rv.MapRange()
		for iter.Next() {
			newKey := copyAnyInternal(iter.Key().Interface(), visited)
			if newKey == nil {
				newKey = reflect.Zero(keyType).Interface()
			}
			newVal := copyAnyInternal(iter.Value().Interface(), visited)
			if newVal == nil {
				newVal = reflect.Zero(valType).Interface()
			}
			dst.SetMapIndex(reflect.ValueOf(newKey), reflect.ValueOf(newVal))
		}
		return dst.Interface()
	case reflect.Pointer:
		// 使用 v 自身作为 visited key：指针值始终可比较，且持有原对象引用防止 GC 回收。
		if existing, ok := visited[v]; ok {
			return existing
		}
		// 预注册占位副本，确保后续遇到同一指针时直接复用
		placeholder := reflect.New(rv.Type().Elem())
		visited[v] = placeholder.Interface()
		if elem := copyAnyInternal(rv.Elem().Interface(), visited); elem != nil {
			placeholder.Elem().Set(reflect.ValueOf(elem))
		}
		return placeholder.Interface()
	case reflect.Struct:
		dst := reflect.New(rv.Type()).Elem()
		dst.Set(rv) // 先整体浅拷贝，保留未导出字段与值类型字段
		for i := 0; i < rv.NumField(); i++ {
			ft := rv.Type().Field(i)
			if !ft.IsExported() {
				// 未导出字段无法通过反射安全读写，保留上面的浅拷贝结果；
				// 若类型需要保留并深拷贝未导出字段，应实现 clone() 或 copy() 接口。
				continue
			}
			fv := rv.Field(i)
			switch ft.Type.Kind() {
			case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface, reflect.Array, reflect.Struct:
				if copied := copyAnyInternal(fv.Interface(), visited); copied != nil {
					dst.Field(i).Set(reflect.ValueOf(copied))
				} else {
					dst.Field(i).Set(fv)
				}
			}
		}
		return dst.Interface()
	default:
		// 值类型（Bool、Int、String、Func 等）直接返回原值；函数值不可变，浅拷贝安全
		return v
	}
}

// SafeDeepEqual 安全地执行深比较，通过 recover 防护 reflect.DeepEqual 在
// 含函数/通道等不可比较类型或自定义比较逻辑下的 panic 风险。
func SafeDeepEqual(a, b any) (equal bool) {
	defer func() {
		if recover() != nil {
			equal = false
		}
	}()
	return reflect.DeepEqual(a, b)
}

// ErrorsEquals 使用 SafeDeepEqual 逐个比较两个 error 切片，
// 基于值相等语义，避免 Is 的"错误匹配"语义造成误判。
func ErrorsEquals(a, b []error) (equal bool) {
	defer func() {
		if recover() != nil {
			equal = false
		}
	}()
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] == nil && b[i] == nil {
			continue
		}
		if a[i] == nil || b[i] == nil || !SafeDeepEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

// SafeErrorString 安全地获取 error 的消息文本，通过 recover 防护自定义 Error 方法的 panic。
func SafeErrorString(err error) (msg string) {
	if err == nil {
		return ""
	}
	defer func() {
		if r := recover(); r != nil {
			msg = "<" + reflect.TypeOf(err).String() + " Error panic: " + SafeErrorStringValue(r) + ">"
		}
	}()
	return err.Error()
}

// SafeErrorStringValue 安全地将任意值转为字符串，防护 String/Error 方法 panic。
func SafeErrorStringValue(v any) (s string) {
	defer func() {
		if recover() != nil {
			s = "<panic>"
		}
	}()
	return fmt.Sprintf("%v", v)
}

// JSON 类型静态可序列化性判定的三态标记，供 jsonSerializableInternal 使用。
const (
	statusSerializable    = 1  // 明确可序列化
	statusNotSerializable = 0  // 明确不可序列化
	statusUncertain       = -1 // 存在类型循环，无法静态确定
)

// jsonSerializable 递归检查 reflect.Type 是否能被 encoding/json 安全序列化。
// 函数、通道、复数等类型无法被 json.Marshal 处理；实现 json.Marshaler 的类型视为安全。
// 对于存在自引用循环的类型，返回 statusUncertain，由运行时序列化结果进一步判定。
func jsonSerializable(t reflect.Type) bool {
	return jsonSerializableInternal(t, make(map[reflect.Type]bool)) == statusSerializable
}

// jsonSerializableInternal 是 jsonSerializable 的内部递归实现，
// 通过 visited 映射检测循环引用的类型，防止栈溢出。
func jsonSerializableInternal(t reflect.Type, visited map[reflect.Type]bool) int {
	marshalerType := reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	if t.Implements(marshalerType) || reflect.PointerTo(t).Implements(marshalerType) {
		return statusSerializable
	}
	switch t.Kind() {
	case reflect.Func, reflect.Chan, reflect.Complex64, reflect.Complex128:
		return statusNotSerializable
	case reflect.Pointer, reflect.Slice, reflect.Array:
		if visited[t] {
			return statusUncertain
		}
		visited[t] = true
		result := jsonSerializableInternal(t.Elem(), visited)
		delete(visited, t)
		return result
	case reflect.Map:
		if visited[t] {
			return statusUncertain
		}
		visited[t] = true
		result := jsonSerializableInternal(t.Key(), visited)
		if result == statusNotSerializable {
			delete(visited, t)
			return statusNotSerializable
		}
		result = jsonSerializableInternal(t.Elem(), visited)
		delete(visited, t)
		return result
	case reflect.Struct:
		if visited[t] {
			// 结构体自引用循环：所有导出字段已在首次遍历时检查完毕，
			// 此处返回 uncertain 表示无法判定循环路径上的类型是否可序列化。
			return statusUncertain
		}
		visited[t] = true
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			if jsonSerializableInternal(f.Type, visited) == statusNotSerializable {
				delete(visited, t)
				return statusNotSerializable
			}
		}
		delete(visited, t)
		return statusSerializable
	default:
		// 基本类型（Bool, Int*, Uint*, Float*, String, Interface 等）均可安全序列化
		return statusSerializable
	}
}

// NeedsWrap 判断 err 是否需要包装为 JsonSafeError。
// 当 err 的类型没有导出字段、含不可序列化字段或 json.Marshal 失败时，
// json.Marshal 无法序列化有效信息，需要包装为错误消息字符串。
func NeedsWrap(err error) bool {
	if err == nil {
		return false
	}
	// 已实现 json.Marshaler（含值接收者与指针接收者）时可自行控制序列化结果，无需包装
	if _, ok := err.(json.Marshaler); ok {
		return false
	}
	marshalerType := reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	t := reflect.TypeOf(err)
	if t.Implements(marshalerType) || reflect.PointerTo(t).Implements(marshalerType) {
		return false
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	// marshalSafe 通过 recover 防护自定义 MarshalJSON 可能产生的 panic
	marshalSafe := func(v any) (b []byte, err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("json.Marshal panic: %v", r)
			}
		}()
		return json.Marshal(v)
	}
	switch t.Kind() {
	case reflect.Struct:
		hasExported := false
		for i := 0; i < t.NumField(); i++ {
			if t.Field(i).IsExported() {
				hasExported = true
				if !jsonSerializable(t.Field(i).Type) {
					return true
				}
			}
		}
		if !hasExported {
			return true
		}
		// 静态检查通过，运行时验证：any/interface 字段可能包含不可序列化的值
		if _, marshalErr := marshalSafe(err); marshalErr != nil {
			return true
		}
		return false
	case reflect.Map, reflect.Slice, reflect.Array:
		if !jsonSerializable(t) {
			return true
		}
		if _, marshalErr := marshalSafe(err); marshalErr != nil {
			return true
		}
		return false
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return false
	default:
		return true
	}
}

// JsonSafeError 包装不可直接 JSON 序列化的 error，保留原始错误引用用于 Is/As/Unwrap 匹配，
// 同时提供安全的 JSON 序列化（输出为消息字符串而非 {}）。
type JsonSafeError struct {
	msg string // 错误消息，用于 Error() 和 JSON 序列化
	err error  // 原始错误，用于 Unwrap 委派
}

// NewJsonSafeError 基于原始 error 创建 JsonSafeError，安全地提取错误消息。
func NewJsonSafeError(err error) *JsonSafeError {
	return &JsonSafeError{msg: SafeErrorString(err), err: err}
}

// Error 返回包装后的错误消息文本
func (e *JsonSafeError) Error() string { return e.msg }

// Unwrap 返回原始错误，供 errors.Is/errors.As 沿错误链匹配
func (e *JsonSafeError) Unwrap() error { return e.err }

// MarshalJSON 序列化为消息字符串，避免 {} 空对象
func (e *JsonSafeError) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.msg)
}

// NormalizeErrors 深拷贝 src 切片并过滤 nil，再将其中需要包装的 error 转换为 JsonSafeError，
// 保证 JSON 序列化能正确输出错误信息，且返回的切片不与 src 共享底层数组。
func NormalizeErrors(src []error) []error {
	if src == nil {
		return nil
	}
	dst := make([]error, 0, len(src))
	for _, err := range src {
		if err == nil {
			continue
		}
		// 已经是 JsonSafeError 的不再重复包装（幂等保护）
		var jsonSafeError *JsonSafeError
		if As(err, &jsonSafeError) {
			dst = append(dst, err)
			continue
		}
		if NeedsWrap(err) {
			dst = append(dst, NewJsonSafeError(err))
			continue
		}
		if copied, ok := CopyAny(err).(error); ok && copied != nil {
			dst = append(dst, copied)
		} else {
			dst = append(dst, err)
		}
	}
	if len(dst) == 0 {
		return nil
	}
	return dst
}
