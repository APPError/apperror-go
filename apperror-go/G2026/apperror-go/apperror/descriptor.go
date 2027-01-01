package apperror

import (
	"encoding/json"
	"fmt"
	"github.com/apperror/apperror-go/apperror-go/G2026/apperror-go/apperror/internal"
	"reflect"
)

// ErrorDescriptor 错误描述接口，提供只读访问与不可变（返回新副本）的字段设置能力。
// 所有 With* 方法均基于副本修改，不改动接收者，便于安全地派生新的错误描述。
type ErrorDescriptor interface {
	// LoadID 返回错误描述的 ID 标识
	LoadID() string
	// LoadCategory 返回错误描述的 Category 类别
	LoadCategory() string
	// LoadCode 返回错误描述的 Code 编码
	LoadCode() string
	// LoadData 返回错误描述的 Data 数据
	LoadData() any
	// LoadDescription 返回错误描述的 Description 描述
	LoadDescription() any
	// LoadDetail 返回错误描述的 Detail 详情
	LoadDetail() any
	// LoadInformation 返回错误描述的 Information 信息
	LoadInformation() any
	// LoadMessage 返回错误描述的 Message 消息
	LoadMessage() string
	// LoadName 返回错误描述的 Name 名称
	LoadName() string
	// LoadOrganization 返回错误描述的 Organization 所属组织
	LoadOrganization() string
	// LoadProject 返回错误描述所属的 Project 项目
	LoadProject() string
	// LoadService 返回错误描述所属的 Service 服务
	LoadService() string
	// LoadStatus 返回错误描述的 Status 状态
	LoadStatus() string
	// LoadType 返回错误描述的 Type 类型
	LoadType() string
	// WithID 设置错误描述的 ID 标识
	WithID(string) ErrorDescriptor
	// WithCategory 设置错误描述的 Category 类别
	WithCategory(string) ErrorDescriptor
	// WithCode 设置错误描述的 Code 编码
	WithCode(string) ErrorDescriptor
	// WithData 设置错误描述的 Data 数据
	WithData(any) ErrorDescriptor
	// WithDescription 设置错误描述的 Description 描述
	WithDescription(string) ErrorDescriptor
	// WithDetail 设置错误描述的 Detail 详情
	WithDetail(string) ErrorDescriptor
	// WithInformation 设置错误描述的 Information 信息
	WithInformation(string) ErrorDescriptor
	// WithMessage 设置错误描述的 Message 消息
	WithMessage(string) ErrorDescriptor
	// WithName 设置错误描述的 Name 名称
	WithName(string) ErrorDescriptor
	// WithOrganization 设置错误描述的 Organization 所属组织
	WithOrganization(string) ErrorDescriptor
	// WithProject 设置错误描述所属的 Project 项目
	WithProject(string) ErrorDescriptor
	// WithService 设置错误描述所属的 Service 服务
	WithService(string) ErrorDescriptor
	// WithStatus 设置错误描述的 Status 状态
	WithStatus(string) ErrorDescriptor
	// WithType 设置错误描述的 Type 类型
	WithType(string) ErrorDescriptor
}

// DescriptorRepresentation 错误描述的序列化表示，字段与 ErrorDescriptor 的 Load* 方法一一对应。
type DescriptorRepresentation struct {
	ID           string `json:"id"`           // ID 标识符
	Category     string `json:"category"`     // Category 类别
	Code         string `json:"code"`         // Code 编码
	Data         any    `json:"data"`         // Data 数据
	Description  any    `json:"description"`  // Description 描述
	Detail       any    `json:"detail"`       // Detail 详情
	Information  any    `json:"information"`  // Information 信息
	Message      string `json:"message"`      // Message 消息
	Name         string `json:"name"`         // Name 名称
	Organization string `json:"organization"` // Organization 所属组织
	Project      string `json:"project"`      // Project 所属项目
	Service      string `json:"service"`      // Service 所属服务
	Status       string `json:"status"`       // Status 状态
	Type         string `json:"type"`         // Type 类型
}

// simpleErrorDescriptor 是 ErrorDescriptor 的默认实现，实现 error 接口并支持
// JSON 序列化、深拷贝、错误等价比较（Is）以及不可变的 With* 派生。
type simpleErrorDescriptor struct {
	DescriptorRepresentation
}

// Clone 深拷贝 simpleErrorDescriptor，确保可变引用类型字段不与原对象共享底层数据。
// 先通过 *desc = *descriptor 浅拷贝全部字段（含未导出字段与值类型字段），
// 再通过反射统一处理导出字段中的可变引用类型，覆盖嵌入的 DescriptorRepresentation 中的：
//   - any（interface）类型：Data、Description、Detail、Information
//   - 指针、切片、数组、map 及嵌套结构体中的上述类型
//
// 结构体新增同类型导出字段时自动覆盖，具体深拷贝由 internal.CopyAny 完成。
// 未导出的 any/pointer/slice/map 字段无法通过反射安全读写，将保留浅拷贝结果；
// 若结构体包含需要深拷贝的未导出字段，应实现 Clone() any 或 Copy() any 接口。
func (descriptor *simpleErrorDescriptor) Clone() *simpleErrorDescriptor {
	return descriptor.Copy()
}

// Copy 深拷贝 simpleErrorDescriptor，确保可变引用类型字段不与原对象共享底层数据。
// 先通过 *desc = *descriptor 浅拷贝全部字段（含未导出字段与值类型字段），
// 再通过反射统一处理导出字段中的可变引用类型，覆盖嵌入的 DescriptorRepresentation 中的：
//   - any（interface）类型：Data、Description、Detail、Information
//   - 指针、切片、数组、map 及嵌套结构体中的上述类型
//
// 结构体新增同类型导出字段时自动覆盖，具体深拷贝由 internal.CopyAny 完成。
// 未导出的 any/pointer/slice/map 字段无法通过反射安全读写，将保留浅拷贝结果；
// 若结构体包含需要深拷贝的未导出字段，应实现 Clone() any 或 Copy() any 接口。
func (descriptor *simpleErrorDescriptor) Copy() *simpleErrorDescriptor {
	if descriptor == nil {
		return nil
	}
	desc := new(simpleErrorDescriptor)
	*desc = *descriptor
	{
		srcVal := reflect.ValueOf(descriptor).Elem()
		dstVal := reflect.ValueOf(desc).Elem()
		for i := 0; i < srcVal.NumField(); i++ {
			ft := srcVal.Type().Field(i)
			if !ft.IsExported() {
				continue
			}
			fv := srcVal.Field(i)
			switch ft.Type.Kind() {
			case reflect.Interface, reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map, reflect.Struct:
				// 当字段是 typed-nil（如 (*T)(nil)）时，CopyAny 会返回 untyped nil，
				// 而 reflect.ValueOf(nil) 得到的是无效 Value，直接 Set 会 panic。
				// 因此先用 copied != nil 过滤掉这种情况：
				//   - 非 nil：正常深拷贝并 Set；
				//   - nil：跳过 Set，保留上面 *desc = *descriptor 已复制的原始 typed-nil，
				//          这样类型信息不丢失，后续类型断言与比较依然正确。
				if copied := internal.CopyAny(fv.Interface()); copied != nil {
					dstVal.Field(i).Set(reflect.ValueOf(copied))
				}
			default:
				// 值类型（Bool、Int、String、Func 等）已由 *desc = *descriptor 正确复制，无需处理
				// 注：函数值不可变，浅拷贝安全
			}
		}
	}
	return desc
}

// Error 返回错误描述的字符串表示，任何情况下均返回合法 JSON 字符串。
// 优先直接序列化；若含函数、通道、NaN/Inf、非法 map 键或循环引用等不可序列化值，
// 则递归净化为 JSON 安全的值（保留容器结构，非法值降级为字符串）后再序列化。
// 所有字符串转义统一交由 json.Marshal 完成，避免 %q 产生 JSON 不支持的转义序列。
func (descriptor *simpleErrorDescriptor) Error() string {
	if descriptor == nil {
		return "null"
	}
	// marshalSafe 通过 recover 防护自定义 MarshalJSON 可能产生的 panic
	marshalSafe := func(v any) (b []byte, err error) {
		defer func() {
			if r := recover(); r != nil {
				b, err = nil, fmt.Errorf("json.Marshal panic: %v", r)
			}
		}()
		return json.Marshal(v)
	}
	if b, err := marshalSafe(descriptor); err == nil {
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

	visited := make(map[any]struct{})
	sanitized := DescriptorRepresentation{
		ID:           descriptor.ID,
		Category:     descriptor.Category,
		Code:         descriptor.Code,
		Data:         sanitize(descriptor.Data, visited, 0),
		Description:  sanitize(descriptor.Description, visited, 0),
		Detail:       sanitize(descriptor.Detail, visited, 0),
		Information:  sanitize(descriptor.Information, visited, 0),
		Message:      descriptor.Message,
		Name:         descriptor.Name,
		Organization: descriptor.Organization,
		Project:      descriptor.Project,
		Service:      descriptor.Service,
		Status:       descriptor.Status,
		Type:         descriptor.Type,
	}
	if b, err := marshalSafe(sanitized); err == nil {
		return string(b)
	}
	// 极端情况下退化为确定的合法 JSON
	b, _ := json.Marshal(
		map[string]string{
			"id": descriptor.LoadID(),
			"category": descriptor.LoadCategory(),
			"code": descriptor.LoadCode(),
			"message": descriptor.LoadMessage(),
			"name": descriptor.LoadName(),
			"organization": descriptor.LoadOrganization(),
			"project": descriptor.LoadProject(),
			"service": descriptor.LoadService(),
			"status": descriptor.LoadStatus(),
			"type": descriptor.LoadType(),
		},
	)
	return string(b)
}

// String 返回错误描述的字符串表示，任何情况下均返回合法 JSON 字符串。
// 优先直接序列化；若含函数、通道、NaN/Inf、非法 map 键或循环引用等不可序列化值，
// 则递归净化为 JSON 安全的值（保留容器结构，非法值降级为字符串）后再序列化。
// 所有字符串转义统一交由 json.Marshal 完成，避免 %q 产生 JSON 不支持的转义序列。
func (descriptor *simpleErrorDescriptor) String() string {
	return descriptor.Error()
}

// Is 判断 e 是否与当前错误描述等价，兼容 error 相等语义与 errors.Is 的包装链匹配。
// 若 As 能从 e 的错误树中提取出 ErrorDescriptor，则逐字段深比较所有 Load* 结果；
// 否则直接对描述与 e 执行安全的深比较。比较过程通过 recover 防护 panic。
func (descriptor *simpleErrorDescriptor) Is(e error) (valid bool) {
	defer func() {
		if recover() != nil {
			valid = false
		}
	}()
	if descriptor == nil || e == nil {
		return descriptor == e
	}
	var desc ErrorDescriptor
	if internal.As(e, &desc) {
		for _, get := range []func(ErrorDescriptor) any{
			func(d ErrorDescriptor) any { return d.LoadID() },
			func(d ErrorDescriptor) any { return d.LoadCategory() },
			func(d ErrorDescriptor) any { return d.LoadCode() },
			func(d ErrorDescriptor) any { return d.LoadData() },
			func(d ErrorDescriptor) any { return d.LoadDescription() },
			func(d ErrorDescriptor) any { return d.LoadDetail() },
			func(d ErrorDescriptor) any { return d.LoadInformation() },
			func(d ErrorDescriptor) any { return d.LoadMessage() },
			func(d ErrorDescriptor) any { return d.LoadName() },
			func(d ErrorDescriptor) any { return d.LoadOrganization() },
			func(d ErrorDescriptor) any { return d.LoadProject() },
			func(d ErrorDescriptor) any { return d.LoadService() },
			func(d ErrorDescriptor) any { return d.LoadStatus() },
			func(d ErrorDescriptor) any { return d.LoadType() },
		} {
			if !internal.SafeDeepEqual(get(descriptor), get(desc)) {
				valid = false
				return false
			}
		}
		return true
	}
	return internal.SafeDeepEqual(descriptor, e)
}

// LoadID 返回错误描述的 ID 标识，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadID() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.ID
}

// LoadCategory 返回错误描述的 Category 类别，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadCategory() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Category
}

// LoadCode 返回错误描述的 Code 编码，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadCode() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Code
}

// LoadData 返回错误描述的 Data 数据，接收者为 nil 时返回 nil
func (descriptor *simpleErrorDescriptor) LoadData() any {
	if descriptor == nil {
		return nil
	}
	return descriptor.Data
}

// LoadDescription 返回错误描述的 Description 描述，接收者为 nil 时返回 nil
func (descriptor *simpleErrorDescriptor) LoadDescription() any {
	if descriptor == nil {
		return nil
	}
	return descriptor.Description
}

// LoadDetail 返回错误描述的 Detail 详情，接收者为 nil 时返回 nil
func (descriptor *simpleErrorDescriptor) LoadDetail() any {
	if descriptor == nil {
		return nil
	}
	return descriptor.Detail
}

// LoadInformation 返回错误描述的 Information 信息，接收者为 nil 时返回 nil
func (descriptor *simpleErrorDescriptor) LoadInformation() any {
	if descriptor == nil {
		return nil
	}
	return descriptor.Information
}

// LoadMessage 返回错误描述的 Message 消息，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadMessage() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Message
}

// LoadName 返回错误描述的 Name 名称，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadName() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Name
}

// LoadOrganization 返回错误描述的 Organization 所属组织，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadOrganization() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Organization
}

// LoadProject 返回错误描述所属的 Project 项目，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadProject() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Project
}

// LoadService 返回错误描述所属的 Service 服务，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadService() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Service
}

// LoadStatus 返回错误描述的 Status 状态，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadStatus() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Status
}

// LoadType 返回错误描述的 Type 类型，接收者为 nil 时返回空字符串
func (descriptor *simpleErrorDescriptor) LoadType() string {
	if descriptor == nil {
		return ""
	}
	return descriptor.Type
}

// WithID 返回深拷贝并更新 ID 标识的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithID(id string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.ID = id
	return duplicate
}

// WithCategory 返回深拷贝并更新 Category 类别的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithCategory(category string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Category = category
	return duplicate
}

// WithCode 返回深拷贝并更新 Code 编码的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithCode(code string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Code = code
	return duplicate
}

// WithData 返回深拷贝并更新 Data 数据的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithData(data any) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Data = data
	return duplicate
}

// WithDescription 返回深拷贝并更新 Description 描述的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithDescription(description string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Description = description
	return duplicate
}

// WithDetail 返回深拷贝并更新 Detail 详情的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithDetail(detail string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Detail = detail
	return duplicate
}

// WithInformation 返回深拷贝并更新 Information 信息的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithInformation(information string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Information = information
	return duplicate
}

// WithMessage 返回深拷贝并更新 Message 消息的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithMessage(message string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Message = message
	return duplicate
}

// WithName 返回深拷贝并更新 Name 名称的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithName(name string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Name = name
	return duplicate
}

// WithOrganization 返回深拷贝并更新 Organization 所属组织的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithOrganization(organization string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Organization = organization
	return duplicate
}

// WithProject 返回深拷贝并更新 Project 所属项目的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithProject(project string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Project = project
	return duplicate
}

// WithService 返回深拷贝并更新 Service 所属服务的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithService(service string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Service = service
	return duplicate
}

// WithStatus 返回深拷贝并更新 Status 状态的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithStatus(status string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Status = status
	return duplicate
}

// WithType 返回深拷贝并更新 Type 类型的新错误描述，不修改接收者
func (descriptor *simpleErrorDescriptor) WithType(t string) ErrorDescriptor {
	duplicate := descriptor.Copy()
	if duplicate == nil {
		duplicate = new(simpleErrorDescriptor)
	}
	duplicate.Type = t
	return duplicate
}

// ErrorDescriptorBuilder 错误描述构建器，以不可变方式逐步组装错误描述。
type ErrorDescriptorBuilder interface {
	// FromDescriptorRepresentation 以给定的表示结构作为当前构建状态创建新构建器
	FromDescriptorRepresentation(DescriptorRepresentation) ErrorDescriptorBuilder
	// FromDescriptor 从已有 ErrorDescriptor 加载全部字段创建新构建器
	FromDescriptor(ErrorDescriptor) ErrorDescriptorBuilder
	// WithID 设置错误描述的 ID 标识
	WithID(string) ErrorDescriptorBuilder
	// WithCategory 设置错误描述的 Category 类别
	WithCategory(string) ErrorDescriptorBuilder
	// WithCode 设置错误描述的 Code 编码
	WithCode(string) ErrorDescriptorBuilder
	// WithData 设置错误描述的 Data 数据
	WithData(any) ErrorDescriptorBuilder
	// WithDescription 设置错误描述的 Description 描述
	WithDescription(string) ErrorDescriptorBuilder
	// WithDetail 设置错误描述的 Detail 详情
	WithDetail(any) ErrorDescriptorBuilder
	// WithInformation 设置错误描述的 Information 信息
	WithInformation(any) ErrorDescriptorBuilder
	// WithMessage 设置错误描述的 Message 消息
	WithMessage(string) ErrorDescriptorBuilder
	// WithName 设置错误描述的 Name 名称
	WithName(string) ErrorDescriptorBuilder
	// WithOrganization 设置错误描述的 Organization 所属组织
	WithOrganization(string) ErrorDescriptorBuilder
	// WithProject 设置错误描述所属的 Project 项目
	WithProject(string) ErrorDescriptorBuilder
	// WithService 设置错误描述所属的 Service 服务
	WithService(string) ErrorDescriptorBuilder
	// WithStatus 设置错误描述的 Status 状态
	WithStatus(string) ErrorDescriptorBuilder
	// WithType 设置错误描述的 Type 类型
	WithType(string) ErrorDescriptorBuilder
	// BuildErrorDescriptor 构建并返回错误描述
	BuildErrorDescriptor() ErrorDescriptor
}

// NewErrorDescriptorBuilder 创建一个新的错误描述构建器
func NewErrorDescriptorBuilder() ErrorDescriptorBuilder {
	return &errorDescriptorBuilder{}
}

// errorDescriptorBuilder 是 ErrorDescriptorBuilder 的默认实现，
// 内部持有一份 simpleErrorDescriptor，并在每次 With* 调用时深拷贝后派生新构建器。
type errorDescriptorBuilder struct {
	descriptor simpleErrorDescriptor
}

// duplicate 深拷贝当前构建器持有的错误描述并返回新的构建器值，
// 接收者为 nil 时返回零值构建器，确保 nil-safe 的链式调用。
func (builder *errorDescriptorBuilder) duplicate() errorDescriptorBuilder {
	var descriptor simpleErrorDescriptor
	if builder != nil {
		if desc := builder.descriptor.Copy(); desc != nil {
			descriptor = *desc
		}
	}
	return errorDescriptorBuilder{descriptor}
}

// FromDescriptorRepresentation 用给定的 DescriptorRepresentation 替换当前构建状态，
// 返回新构建器，不修改原构建器。
func (builder *errorDescriptorBuilder) FromDescriptorRepresentation(descriptor DescriptorRepresentation) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor = simpleErrorDescriptor{descriptor}
	return &duplicate
}

// FromDescriptor 从已有 ErrorDescriptor 加载全部字段并返回新构建器：
// 若其底层为 *simpleErrorDescriptor（含包装链中的该类型），直接深拷贝其内部表示；
// 否则逐字段通过 Load* 方法读取构造 DescriptorRepresentation。
// descriptor 为 nil 时仅返回当前状态的副本。
func (builder *errorDescriptorBuilder) FromDescriptor(descriptor ErrorDescriptor) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	if descriptor == nil {
		return &duplicate
	}
	if errorDescriptor, valid := descriptor.(error); valid && errorDescriptor != nil {
		if desc, ok := As[*simpleErrorDescriptor](errorDescriptor); ok && desc != nil {
			if d := desc.Copy(); d != nil {
				duplicate.descriptor = *d
				return &duplicate
			}
		}
	}
	return builder.FromDescriptorRepresentation(
		DescriptorRepresentation{
			ID:           descriptor.LoadID(),
			Category:     descriptor.LoadCategory(),
			Code:         descriptor.LoadCode(),
			Data:         descriptor.LoadData(),
			Description:  descriptor.LoadDescription(),
			Detail:       descriptor.LoadDetail(),
			Information:  descriptor.LoadInformation(),
			Message:      descriptor.LoadMessage(),
			Name:         descriptor.LoadName(),
			Organization: descriptor.LoadOrganization(),
			Project:      descriptor.LoadProject(),
			Service:      descriptor.LoadService(),
			Status:       descriptor.LoadStatus(),
			Type:         descriptor.LoadType(),
		},
	)
}

// WithID 返回设置了 ID 标识的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithID(id string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.ID = id
	return &duplicate
}

// WithCategory 返回设置了 Category 类别的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithCategory(category string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Category = category
	return &duplicate
}

// WithCode 返回设置了 Code 编码的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithCode(code string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Code = code
	return &duplicate
}

// WithData 返回设置了 Data 数据的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithData(data any) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Data = data
	return &duplicate
}

// WithDescription 返回设置了 Description 描述的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithDescription(description string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Description = description
	return &duplicate
}

// WithDetail 返回设置了 Detail 详情的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithDetail(detail any) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Detail = detail
	return &duplicate
}

// WithInformation 返回设置了 Information 信息的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithInformation(information any) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Information = information
	return &duplicate
}

// WithMessage 返回设置了 Message 消息的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithMessage(message string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Message = message
	return &duplicate
}

// WithName 返回设置了 Name 名称的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithName(name string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Name = name
	return &duplicate
}

// WithOrganization 返回设置了 Organization 所属组织的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithOrganization(organization string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Organization = organization
	return &duplicate
}

// WithProject 返回设置了 Project 所属项目的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithProject(project string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Project = project
	return &duplicate
}

// WithService 返回设置了 Service 所属服务的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithService(service string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Service = service
	return &duplicate
}

// WithStatus 返回设置了 Status 状态的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithStatus(status string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Status = status
	return &duplicate
}

// WithType 返回设置了 Type 类型的新构建器，不修改原构建器
func (builder *errorDescriptorBuilder) WithType(t string) ErrorDescriptorBuilder {
	duplicate := builder.duplicate()
	duplicate.descriptor.Type = t
	return &duplicate
}

// BuildErrorDescriptor 深拷贝当前构建状态并返回构建好的 ErrorDescriptor，
// 后续继续调用构建器的 With* 方法不会影响已构建的结果。
func (builder *errorDescriptorBuilder) BuildErrorDescriptor() ErrorDescriptor {
	duplicate := builder.duplicate()
	return &duplicate.descriptor
}
