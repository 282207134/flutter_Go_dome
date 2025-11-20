package handler

import (
    "net/http"
    "gin-study-project/internal/utils"
    "github.com/gin-gonic/gin"
)

// Hello Hello World示例
// @Summary Hello World示例
// @Description 返回Hello World消息
// @Tags 示例
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response "成功"
// @Router /api/v1/hello [get]
func Hello(c *gin.Context) {
    data := gin.H{
        "message": "Hello, Gin Framework!",
        "tips":    "欢迎使用Gin框架学习项目",
    }
    utils.SuccessResponse(c, "Hello World", data)
}

// Ping 健康检查
// @Summary 健康检查
// @Description 检查服务器运行状态
// @Tags 示例
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response "服务器正常"
// @Router /api/v1/ping [get]
func Ping(c *gin.Context) {
    data := gin.H{
        "status":  "ok",
        "message": "服务器运行正常",
    }
    utils.SuccessResponse(c, "健康检查通过", data)
}

// Echo 回显请求
// @Summary 回显请求
// @Description 将请求的数据原样返回
// @Tags 示例
// @Accept json
// @Produce json
// @Param data body map[string]interface{} true "要回显的数据"
// @Success 200 {object} utils.Response "回显成功"
// @Router /api/v1/echo [post]
func Echo(c *gin.Context) {
    var data map[string]interface{}
    if err := c.ShouldBindJSON(&data); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "请求数据格式错误", err.Error())
        return
    }
    
    utils.SuccessResponse(c, "回显成功", data)
}

// UploadFile 单文件上传示例
// @Summary 单文件上传
// @Description 上传单个文件
// @Tags 文件上传
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "上传的文件"
// @Success 200 {object} utils.Response "上传成功"
// @Failure 400 {object} utils.Response "上传失败"
// @Router /api/v1/upload [post]
func UploadFile(c *gin.Context) {
    file, err := c.FormFile("file")
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "文件上传失败", err.Error())
        return
    }
    
    // 保存文件到指定目录
    filename := "uploads/" + file.Filename
    if err := c.SaveUploadedFile(file, filename); err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, "文件保存失败", err.Error())
        return
    }
    
    data := gin.H{
        "filename": file.Filename,
        "size":     file.Size,
        "path":     filename,
        "message":  "文件上传成功",
    }
    
    utils.SuccessResponse(c, "文件上传成功", data)
}

// UploadFiles 多文件上传示例
// @Summary 多文件上传
// @Description 上传多个文件
// @Tags 文件上传
// @Accept multipart/form-data
// @Produce json
// @Param files formData file true "上传的文件(可多个)"
// @Success 200 {object} utils.Response "上传成功"
// @Failure 400 {object} utils.Response "上传失败"
// @Router /api/v1/uploads [post]
func UploadFiles(c *gin.Context) {
    form, err := c.MultipartForm()
    if err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "获取文件失败", err.Error())
        return
    }
    
    files := form.File["files"]
    if len(files) == 0 {
        utils.ErrorResponse(c, http.StatusBadRequest, "没有找到上传的文件", "")
        return
    }
    
    var uploadedFiles []gin.H
    for _, file := range files {
        filename := "uploads/" + file.Filename
        if err := c.SaveUploadedFile(file, filename); err != nil {
            utils.ErrorResponse(c, http.StatusInternalServerError, "文件保存失败", err.Error())
            return
        }
        
        uploadedFiles = append(uploadedFiles, gin.H{
            "filename": file.Filename,
            "size":     file.Size,
            "path":     filename,
        })
    }
    
    data := gin.H{
        "count": len(uploadedFiles),
        "files": uploadedFiles,
    }
    
    utils.SuccessResponse(c, "文件上传成功", data)
}

// MiddlewareDemo 中间件演示
// @Summary 中间件演示
// @Description 演示自定义中间件的使用
// @Tags 中间件
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response "演示成功"
// @Router /api/v1/middleware/demo [get]
func MiddlewareDemo(c *gin.Context) {
    // 从中间件中获取数据
    if value, exists := c.Get("demo_data"); exists {
        data := gin.H{
            "message":   "中间件演示成功",
            "demo_data": value,
        }
        utils.SuccessResponse(c, "中间件演示", data)
        return
    }
    
    utils.SuccessResponse(c, "中间件演示", gin.H{
        "message": "中间件演示成功",
    })
}

// PathParams 路径参数示例
// @Summary 路径参数示例
// @Description 演示如何获取路径参数
// @Tags 参数处理
// @Accept json
// @Produce json
// @Param name path string true "名称参数"
// @Success 200 {object} utils.Response "获取成功"
// @Router /demo/params/{name} [get]
func PathParams(c *gin.Context) {
    name := c.Param("name")
    data := gin.H{
        "name":        name,
        "description": "这是一个路径参数示例",
        "tips":        "路径参数通过URL路径传递，如 /demo/params/zhangsan",
    }
    utils.SuccessResponse(c, "路径参数示例", data)
}

// QueryParams 查询参数示例
// @Summary 查询参数示例
// @Description 演示如何获取查询参数
// @Tags 参数处理
// @Accept json
// @Produce json
// @Param name query string false "姓名"
// @Param age query int false "年龄"
// @Param city query string false "城市"
// @Success 200 {object} utils.Response "获取成功"
// @Router /demo/query [get]
func QueryParams(c *gin.Context) {
    name := c.Query("name")
    age := c.Query("age")
    city := c.Query("city")
    
    data := gin.H{
        "name":        name,
        "age":         age,
        "city":        city,
        "description": "这是一个查询参数示例",
        "tips":        "查询参数通过URL的查询字符串传递，如 ?name=zhangsan&age=25&city=beijing",
    }
    utils.SuccessResponse(c, "查询参数示例", data)
}

// FormData 表单数据示例
// @Summary 表单数据示例
// @Description 演示如何处理表单数据
// @Tags 参数处理
// @Accept x-www-form-urlencoded
// @Produce json
// @Param username formData string true "用户名"
// @Param password formData string true "密码"
// @Param email formData string false "邮箱"
// @Success 200 {object} utils.Response "处理成功"
// @Router /demo/form [post]
func FormData(c *gin.Context) {
    username := c.PostForm("username")
    _ = c.PostForm("password") // 密码不存储，仅用于演示
    email := c.PostForm("email")
    
    data := gin.H{
        "username":    username,
        "password":    "******", // 密码不返回明文
        "email":       email,
        "description": "这是一个表单数据示例",
        "tips":        "表单数据通过POST请求的body传递，Content-Type为application/x-www-form-urlencoded",
    }
    utils.SuccessResponse(c, "表单数据示例", data)
}

// JSONData JSON数据示例
// @Summary JSON数据示例
// @Description 演示如何处理JSON数据
// @Tags 参数处理
// @Accept json
// @Produce json
// @Param user body map[string]interface{} true "用户信息"
// @Success 200 {object} utils.Response "处理成功"
// @Router /demo/json [post]
func JSONData(c *gin.Context) {
    var user map[string]interface{}
    if err := c.ShouldBindJSON(&user); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "JSON数据格式错误", err.Error())
        return
    }
    
    data := gin.H{
        "user":        user,
        "description": "这是一个JSON数据示例",
        "tips":        "JSON数据通过POST请求的body传递，Content-Type为application/json",
    }
    utils.SuccessResponse(c, "JSON数据示例", data)
}

// Headers 请求头示例
// @Summary 请求头示例
// @Description 演示如何获取请求头信息
// @Tags 请求处理
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response "获取成功"
// @Router /demo/header [get]
func Headers(c *gin.Context) {
    userAgent := c.GetHeader("User-Agent")
    accept := c.GetHeader("Accept")
    contentType := c.GetHeader("Content-Type")
    
    data := gin.H{
        "user_agent":   userAgent,
        "accept":       accept,
        "content_type": contentType,
        "all_headers":  c.Request.Header,
        "description":  "这是一个请求头示例",
        "tips":         "请求头包含了客户端和请求的元信息",
    }
    utils.SuccessResponse(c, "请求头示例", data)
}

// Cookies Cookie示例
// @Summary Cookie示例
// @Description 演示如何设置和获取Cookie
// @Tags 请求处理
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response "操作成功"
// @Router /demo/cookie [get]
func Cookies(c *gin.Context) {
    // 设置Cookie
    c.SetCookie("gin_demo", "demo_value", 3600, "/", "", false, true)
    
    // 获取Cookie
    cookieValue, err := c.Cookie("gin_demo")
    if err != nil {
        cookieValue = "未找到Cookie"
    }
    
    // 获取所有Cookie
    cookies := c.Request.Cookies()
    var cookieList []gin.H
    for _, cookie := range cookies {
        cookieList = append(cookieList, gin.H{
            "name":  cookie.Name,
            "value": cookie.Value,
        })
    }
    
    data := gin.H{
        "demo_cookie": cookieValue,
        "all_cookies": cookieList,
        "description": "这是一个Cookie示例",
        "tips":        "Cookie用于在客户端存储少量数据",
    }
    utils.SuccessResponse(c, "Cookie示例", data)
}

// ResponseTypes 响应类型示例
// @Summary 响应类型示例
// @Description 演示不同的响应类型
// @Tags 响应处理
// @Accept json
// @Produce json
// @Param type query string false "响应类型" Enums(json,xml,string,html)
// @Success 200 {object} utils.Response "响应成功"
// @Router /demo/response [get]
func ResponseTypes(c *gin.Context) {
    responseType := c.DefaultQuery("type", "json")
    
    switch responseType {
    case "json":
        utils.SuccessResponse(c, "JSON响应", gin.H{
            "type": "JSON",
            "data": "这是JSON格式的响应数据",
        })
    case "xml":
        c.XML(http.StatusOK, gin.H{
            "type": "XML",
            "data": "这是XML格式的响应数据",
        })
    case "string":
        c.String(http.StatusOK, "这是纯文本格式的响应数据")
    case "html":
        c.HTML(http.StatusOK, "index.html", gin.H{
            "title": "HTML响应示例",
            "content": "这是HTML格式的响应数据",
        })
    default:
        utils.ErrorResponse(c, http.StatusBadRequest, "不支持的响应类型", "")
    }
}

// TemplateRender 模板渲染示例
// @Summary 模板渲染示例
// @Description 演示HTML模板渲染
// @Tags 响应处理
// @Accept json
// @Produce html
// @Success 200 {string} string "HTML页面"
// @Router /demo/template [get]
func TemplateRender(c *gin.Context) {
    c.HTML(http.StatusOK, "index.html", gin.H{
        "title": "Gin框架模板渲染示例",
        "message": "欢迎使用Gin框架进行模板渲染",
        "features": []string{
            "路由管理",
            "中间件支持",
            "JSON解析",
            "模板渲染",
            "文件上传",
        },
    })
}

// Redirect 重定向示例
// @Summary 重定向示例
// @Description 演示页面重定向
// @Tags 响应处理
// @Accept json
// @Produce json
// @Success 307 {string} string "重定向"
// @Router /demo/redirect [get]
func Redirect(c *gin.Context) {
    // 重定向到首页
    c.Redirect(http.StatusTemporaryRedirect, "/")
}

// ErrorHandling 错误处理示例
// @Summary 错误处理示例
// @Description 演示错误处理机制
// @Tags 错误处理
// @Accept json
// @Produce json
// @Param type query string false "错误类型" Enums(404,400,500,panic)
// @Success 200 {object} utils.Response "正常响应"
// @Failure 400 {object} utils.Response "400错误"
// @Failure 404 {object} utils.Response "404错误"
// @Failure 500 {object} utils.Response "500错误"
// @Router /demo/error [get]
func ErrorHandling(c *gin.Context) {
    errorType := c.DefaultQuery("type", "normal")
    
    switch errorType {
    case "404":
        utils.ErrorResponse(c, http.StatusNotFound, "页面未找到", "这是一个404错误示例")
    case "400":
        utils.ErrorResponse(c, http.StatusBadRequest, "请求参数错误", "这是一个400错误示例")
    case "500":
        utils.ErrorResponse(c, http.StatusInternalServerError, "服务器内部错误", "这是一个500错误示例")
    case "panic":
        panic("这是一个panic示例，会被Recovery中间件捕获")
    default:
        utils.SuccessResponse(c, "正常响应", gin.H{
            "message": "这是正常的响应",
            "tips": "尝试使用?type=404, ?type=400, ?type=500, ?type=panic 来查看不同的错误处理",
        })
    }
}