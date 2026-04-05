package utils

// 本文件展示如何在请求结束时自动打印请求参数

/*

========== 功能说明 ==========

通过 bind.go 中的 MustBindRequest 和 MustBindRequestWithFile 方法，
在成功绑定参数后，会将参数结构体自动存入 context。

然后在 request_id middleware 的请求结束日志中，会自动打印这些参数。

特点：
1. 自动捕获请求参数
2. 敏感字段自动脱敏（password, token, email 等）
3. 请求结束日志中包含完整参数信息
4. 便于问题排查和日志分析


========== 日志输出示例 ==========

正常请求：

2024-01-15 10:30:45.123 [INFO] request started
    request_id=abc123def456
    method=POST
    path=/users
    client_ip=192.168.1.100

2024-01-15 10:30:45.125 [DEBUG] user created in db
    request_id=abc123def456
    user_id=123
    username=zhangsan

2024-01-15 10:30:45.126 [INFO] user created
    request_id=abc123def456
    user_id=123
    username=zhangsan

2024-01-15 10:30:45.127 [INFO] request completed
    request_id=abc123def456
    method=POST
    path=/users
    status=200
    duration=4ms
    client_ip=192.168.1.100
    params={"username":"zhangsan","password":"***","email":"***","age":25}


错误请求：

2024-01-15 10:31:12.456 [INFO] request started
    request_id=def789abc012
    method=POST
    path=/users
    client_ip=192.168.1.101

2024-01-15 10:31:12.458 [ERROR] create user failed
    request_id=def789abc012
    error=username already exists

2024-01-15 10:31:12.459 [ERROR] request completed with errors
    request_id=def789abc012
    method=POST
    path=/users
    status=500
    duration=3ms
    client_ip=192.168.1.101
    params={"username":"zhangsan","password":"***","email":"***","age":25}
    error=username already exists


========== 敏感字段脱敏规则 ==========

以下字段名会被自动识别并脱敏为 ***：

- password, passwd, pwd
- secret
- token, auth, auth_token
- credit_card, card_no, cvv
- phone
- email
- id_card

支持大小写和部分匹配：
- Password -> ***
- user_password -> ***
- UserPassword -> ***


========== 使用方式 ==========

1. 在 Handler 中使用 MustBindRequest 绑定参数：

func (h *UserHandler) Create(c *gin.Context) {
    var req CreateUserRequest
    if !utils.MustBindRequest(c, &req) {
        return  // 参数绑定失败，错误响应已自动发送
    }
    
    // 参数已自动存入 context
    // 继续执行业务逻辑...
    user, err := h.service.Create(c.Request.Context(), &req)
    if err != nil {
        c.JSON(500, gin.H{"code": 500, "message": err.Error()})
        return
    }
    
    c.JSON(200, gin.H{"code": 0, "data": user})
}


2. 请求结束时，参数会自动出现在日志中，无需额外操作


========== 手动获取参数 ==========

如果需要在其他地方获取参数，可以使用：

func SomeHandler(c *gin.Context) {
    var req MyRequest
    if !utils.MustBindRequest(c, &req) {
        return
    }
    
    // 在 Handler 中获取参数
    params := utils.GetRequestParams(c.Request.Context())
    if params != nil {
        // 使用参数...
    }
}


========== 排除敏感字段 ==========

如果某些字段不想被记录到日志，可以：

1. 使用 json:"-" 标签

type CreateUserRequest struct {
    Username string `json:"username"`
    Password string `json:"-"`  // 不会被序列化到日志
}

2. 自定义敏感字段列表

在 middleware/request_id.go 中修改 sensitiveFields 变量：

var sensitiveFields = []string{
    "password",
    "token",
    // 添加自定义敏感字段...
    "my_secret_field",
}


========== 调试技巧 ==========

1. 通过 request_id 追踪完整请求链路：

grep "abc123def456" app.log

输出：
2024-01-15 10:30:45.123 [INFO] request started request_id=abc123def456 ...
2024-01-15 10:30:45.125 [DEBUG] user created in db request_id=abc123def456 ...
2024-01-15 10:30:45.127 [INFO] request completed request_id=abc123def456 params={...}


2. 查找特定用户的操作：

grep "username.*zhangsan" app.log


3. 分析错误请求：

grep "request completed with errors" app.log | jq '.params'


========== 注意事项 ==========

1. 只有使用 MustBindRequest 或 MustBindRequestWithFile 绑定的参数才会被记录
2. 敏感字段会自动脱敏，但建议在结构体定义中也使用 json:"-" 排除敏感字段
3. 请求参数会增加日志大小，生产环境注意日志切割和保留策略
4. 文件上传的 FileHeader 对象不会被序列化到日志中

*/
