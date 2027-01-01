# apperror（G2027）

Go 统一错误模型，模块路径：`github.com/apperror/apperror-go/apperror-go/G2027/apperror-go`（Go 1.20+），导入包：

```go
import "github.com/apperror/apperror-go/apperror-go/G2027/apperror-go/apperror"
```

## 特性

- **错误描述（ErrorDescriptor）**：14 个标准化字段、只读 `Load*` 与不可变 `With*` 派生，以及 `ErrorDescriptorBuilder` 构建器。
- **分层错误/异常接口**：从 `GeneralError` 到 `UniformException` 的 10 级接口，覆盖通用、项目、运行时、服务、统一层级。
- **深拷贝读取与不可变派生**：`Load*` 返回深拷贝，避免外部共享可变引用；`With*` 基于深拷贝派生新错误，不修改接收者。
- **始终合法 JSON 的错误输出**：`Error()` 优先直接序列化，遇到函数、通道、NaN/Inf、非法 map 键、循环引用或 `MarshalJSON`/`Error` panic 时递归净化为 JSON 安全值；字符串转义统一由 `encoding/json` 完成。
- **子错误规范化**：过滤 nil、将不可序列化错误包装为 JSON 安全的消息字符串，兼容 `errors.Is` / `errors.As` 与 `Unwrap() []error`。
- **简化构建器**：`UniformErrorSimpleBuilder` 支持链式 `With*` 与 `Create*` / `Make*` 创建各层级错误或异常。

## 快速开始

```go
desc := apperror.NewErrorDescriptorBuilder().
    WithCode("E0001").
    WithMessage("参数错误").
    BuildErrorDescriptor()

err := apperror.NewUniformErrorSimpleBuilder().
    WithID(1001).
    WithCode("BAD_REQUEST").
    WithMessage("请求参数不合法").
    WithDescriptor(desc).
    WithStatus(400).
    WithErrors([]error{errors.New("name is required")}).
    CreateUniformError()

fmt.Println(err.Error()) // 合法 JSON 字符串

if g, ok := apperror.As[apperror.GeneralError](err); ok {
    _ = g.LoadCode()
}
```

## 导出类型与方法

### 错误描述

#### `ErrorDescriptor` 接口

只读访问与不可变（返回新副本）的字段设置能力，所有 `With*` 不修改接收者。

| 方法                                                                       | 说明    |
|--------------------------------------------------------------------------|-------|
| `LoadID() string` / `WithID(string) ErrorDescriptor`                     | ID 标识 |
| `LoadCategory() string` / `WithCategory(string) ErrorDescriptor`         | 类别    |
| `LoadCode() string` / `WithCode(string) ErrorDescriptor`                 | 编码    |
| `LoadData() any` / `WithData(any) ErrorDescriptor`                       | 数据    |
| `LoadDescription() any` / `WithDescription(string) ErrorDescriptor`      | 描述    |
| `LoadDetail() any` / `WithDetail(string) ErrorDescriptor`                | 详情    |
| `LoadInformation() any` / `WithInformation(string) ErrorDescriptor`      | 信息    |
| `LoadMessage() string` / `WithMessage(string) ErrorDescriptor`           | 消息    |
| `LoadName() string` / `WithName(string) ErrorDescriptor`                 | 名称    |
| `LoadOrganization() string` / `WithOrganization(string) ErrorDescriptor` | 所属组织  |
| `LoadProject() string` / `WithProject(string) ErrorDescriptor`           | 所属项目  |
| `LoadService() string` / `WithService(string) ErrorDescriptor`           | 所属服务  |
| `LoadStatus() string` / `WithStatus(string) ErrorDescriptor`             | 状态    |
| `LoadType() string` / `WithType(string) ErrorDescriptor`                 | 类型    |

#### `DescriptorRepresentation` 结构体

错误描述的 JSON 序列化表示，字段与 `ErrorDescriptor` 的 `Load*` 一一对应：

`ID`、`Category`、`Code`、`Data`、`Description`、`Detail`、`Information`、`Message`、`Name`、`Organization`、`Project`、`Service`、`Status`、`Type`；对应 JSON 键为同名小写（如 `json:"id"`、`json:"organization"`）。

#### `ErrorDescriptorBuilder` 接口与 `NewErrorDescriptorBuilder()`

以不可变方式逐步组装错误描述。

| 方法                                                                                                                                                                                                                                                               | 说明                                           |
|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|----------------------------------------------|
| `FromDescriptorRepresentation(DescriptorRepresentation) ErrorDescriptorBuilder`                                                                                                                                                                                  | 以表示结构替换当前构建状态                                |
| `FromDescriptor(ErrorDescriptor) ErrorDescriptorBuilder`                                                                                                                                                                                                         | 从已有描述加载全部字段（含包装链中的 `*simpleErrorDescriptor`） |
| `WithID(string)` / `WithCategory(string)` / `WithCode(string)` / `WithDescription(string)` / `WithMessage(string)` / `WithName(string)` / `WithOrganization(string)` / `WithProject(string)` / `WithService(string)` / `WithStatus(string)` / `WithType(string)` | 设置对应字段并返回新构建器                                |
| `WithData(any)` / `WithDetail(any)` / `WithInformation(any)`                                                                                                                                                                                                     | 设置任意类型字段并返回新构建器                              |
| `BuildErrorDescriptor() ErrorDescriptor`                                                                                                                                                                                                                         | 深拷贝当前状态并返回构建好的错误描述                           |

`NewErrorDescriptorBuilder() ErrorDescriptorBuilder` 创建新的错误描述构建器。

### 分层错误与异常接口

#### `GeneralError` 接口

通用错误接口，嵌入 `error`，提供 `Load*` 深拷贝读取与 `With*` 不可变派生：

| 读取方法                                             | 派生方法                                                         |
|--------------------------------------------------|--------------------------------------------------------------|
| `LoadID() any`                                   | `WithID(any) GeneralError`                                   |
| `LoadCode() any`                                 | `WithCode(any) GeneralError`                                 |
| `LoadData() any`                                 | `WithData(any) GeneralError`                                 |
| `LoadDescriptor() ErrorDescriptor`               | `WithDescriptor(ErrorDescriptor) GeneralError`               |
| `LoadDetail() any`                               | `WithDetail(any) GeneralError`                               |
| `LoadErrors() []error`                           | `WithErrors([]error) GeneralError`                           |
| `LoadInformation() any`                          | `WithInformation(any) GeneralError`                          |
| `LoadMessage() string`                           | `WithMessage(string) GeneralError`                           |
| `LoadProfile() any`                              | `WithProfile(any) GeneralError`                              |
| `LoadReason() any`                               | `WithReason(any) GeneralError`                               |
| `LoadStatus() any`                               | `WithStatus(any) GeneralError`                               |
| `LoadType() any`                                 | `WithType(any) GeneralError`                                 |
| `LoadEquationFunction() func(error, error) bool` | `WithEquationFunction(func(error, error) bool) GeneralError` |

默认实现为非导出类型，除上述接口方法外还提供 `Error() string`、`String() string`、`Is(target error) bool`、`Unwrap() []error`，均通过接口使用。

#### 接口继承链

| 接口                 | 嵌入                 | 含义    |
|--------------------|--------------------|-------|
| `ProjectError`     | `GeneralError`     | 项目级错误 |
| `RuntimeError`     | `ProjectError`     | 运行时错误 |
| `ServiceError`     | `RuntimeError`     | 服务级错误 |
| `UniformError`     | `ServiceError`     | 统一错误  |
| `GeneralException` | `UniformError`     | 通用异常  |
| `ProjectException` | `GeneralException` | 项目级异常 |
| `RuntimeException` | `ProjectException` | 运行时异常 |
| `ServiceException` | `RuntimeException` | 服务级异常 |
| `UniformException` | `ServiceException` | 统一异常  |

### 简化构建器

#### `UniformErrorSimpleBuilder` 接口与 `NewUniformErrorSimpleBuilder()`

`NewUniformErrorSimpleBuilder() UniformErrorSimpleBuilder` 创建构建器。每次 `With*` 深拷贝派生新构建器；`Create*`/`Make*` 深拷贝当前状态，后续修改不影响已创建结果；nil 接收者安全。

- **13 个 `With*` 方法**（均返回 `UniformErrorSimpleBuilder`）：
  `WithID(any)`、`WithCode(any)`、`WithData(any)`、`WithDescriptor(ErrorDescriptor)`、`WithDetail(any)`、`WithErrors([]error)`、`WithInformation(any)`、`WithMessage(string)`、`WithProfile(any)`、`WithReason(any)`、`WithStatus(any)`、`WithType(any)`、`WithEquationFunction(func(error, error) bool)`。
- **`Create*` 方法**：
  `CreateUniformError() UniformError`、`CreateGeneralException() GeneralException`、`CreateProjectException() ProjectException`、`CreateRuntimeException() RuntimeException`、`CreateServiceException() ServiceException`、`CreateUniformException() UniformException`。
- **`Make*` 方法**（对应 `Create*` 的别名）：
  `MakeUniformError() UniformError`、`MakeGeneralException() GeneralException`、`MakeProjectException() ProjectException`、`MakeRuntimeException() RuntimeException`、`MakeServiceException() ServiceException`、`MakeUniformException() UniformException`。

### 工具函数

#### `As[E error](err error) (E, bool)`

在 `err` 的错误树中按深度优先顺序查找第一个匹配类型 `E` 的错误（支持 `Errors()`、`LoadErrors()`、`Unwrap() []error`、`Unwrap() error` 与自定义 `As(any) bool`），找到时返回该错误与 `true`。

## JSON 表示与相等语义

- 统一错误的 `Error()` 输出字段（均为 `omitempty`）：`id`、`code`、`data`、`descriptor`、`detail`、`errors`、`information`、`message`、`profile`、`reason`、`status`、`type`。
- 遇到不可序列化值时按容器结构递归净化，非法值降级为字符串；循环引用以 `"..."` 截断；任何情况下均返回合法 JSON。
- `Is` / `errors.Is` 比较除 `equationFunction` 外的全部 `Load*` 结果；`Errors` 逐项使用值相等语义（而非 `error.Is` 的匹配语义）。
